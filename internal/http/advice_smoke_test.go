package http

import (
	"bytes"
	"context"
	"encoding/json"
	stdhttp "net/http"
	"net/http/httptest"
	"testing"
	"time"

	appadviser "github.com/BerkAkipek/incident-investigator/internal/app/adviser"
	appevents "github.com/BerkAkipek/incident-investigator/internal/app/events"
	appinvestigations "github.com/BerkAkipek/incident-investigator/internal/app/investigations"
	"github.com/BerkAkipek/incident-investigator/internal/database"
	"github.com/BerkAkipek/incident-investigator/internal/events"
	"github.com/BerkAkipek/incident-investigator/internal/investigations"
	"github.com/BerkAkipek/incident-investigator/internal/testutil"
)

func TestAdviceSmoke(t *testing.T) {
	testutil.RequireDatabaseSmokeTest(t)
	testutil.RequireGeminiSmokeTest(t)

	databaseURL := testutil.TestDatabaseURL(t)
	gemini := testutil.TestGeminiConfig(t)

	pool, err := database.NewPostgresPool(databaseURL)
	if err != nil {
		t.Fatalf("NewPostgresPool() error = %v", err)
	}
	t.Cleanup(pool.Close)

	eventRepo := events.NewPostgresRepository(pool)
	investigationRepo := investigations.NewPostgresRepository(pool)
	eventService := appevents.NewService(eventRepo)
	investigationService := appinvestigations.NewService(investigationRepo, eventRepo)

	provider, err := appadviser.NewGeminiProvider(
		gemini.APIKey,
		appadviser.WithGeminiModel(gemini.Model),
		appadviser.WithGeminiBaseURL(gemini.BaseURL),
	)
	if err != nil {
		t.Fatalf("NewGeminiProvider() error = %v", err)
	}
	adviserService := appadviser.NewModelService(provider, appadviser.NewStubService())

	handler := NewRouter(eventService, investigationService, adviserService)
	server := httptest.NewServer(handler)
	defer server.Close()

	client := server.Client()
	now := time.Now().UTC()
	correlationID := "2eb0c8d2-4f1a-4f2b-aeb7-4210f3f1b3bd"
	deploymentID := "deploy-smoke-42"

	deploymentEvent := createEventViaAPI(t, client, server.URL+"/events", map[string]interface{}{
		"timestamp":      now.Add(-3 * time.Minute).Format(time.RFC3339),
		"source":         "deploy-controller",
		"service":        "billing-api",
		"environment":    "production",
		"severity":       "info",
		"type":           "deployment",
		"message":        "rolled out billing-api build 2026.03.16.1",
		"correlation_id": correlationID,
		"deployment_id":  deploymentID,
		"metadata": map[string]interface{}{
			"step": "advice_smoke",
		},
	})

	alertEvent := createEventViaAPI(t, client, server.URL+"/events", map[string]interface{}{
		"timestamp":      now.Add(-90 * time.Second).Format(time.RFC3339),
		"source":         "grafana",
		"service":        "billing-api",
		"environment":    "production",
		"severity":       "error",
		"type":           "alert",
		"message":        "p95 latency breached critical threshold",
		"correlation_id": correlationID,
		"deployment_id":  deploymentID,
		"metadata": map[string]interface{}{
			"step": "advice_smoke",
		},
	})

	_ = createEventViaAPI(t, client, server.URL+"/events", map[string]interface{}{
		"timestamp":      now.Add(-60 * time.Second).Format(time.RFC3339),
		"source":         "app",
		"service":        "billing-api",
		"environment":    "production",
		"severity":       "fatal",
		"type":           "app_log",
		"message":        "database connection pool exhausted",
		"correlation_id": correlationID,
		"deployment_id":  deploymentID,
		"metadata": map[string]interface{}{
			"step": "advice_smoke",
		},
	})

	investigation := createInvestigationViaAPI(t, client, server.URL+"/investigations", map[string]interface{}{
		"title":            "Billing API latency incident",
		"status":           "open",
		"trigger":          "alert",
		"service":          "billing-api",
		"environment":      "production",
		"started_at":       now.Add(-2 * time.Minute).Format(time.RFC3339),
		"time_window_from": now.Add(-5 * time.Minute).Format(time.RFC3339),
		"time_window_to":   now.Add(2 * time.Minute).Format(time.RFC3339),
		"trigger_event_id": alertEvent.ID,
		"correlation_id":   correlationID,
		"deployment_id":    deploymentID,
		"severity":         "error",
		"summary":          "Smoke test investigation for Gemini advice",
		"primary_signal":   "latency_spike",
	})

	reqBody := []byte(`{
		"user_message":"What should I inspect first and why?",
		"recent_messages":[
			{"id":"msg-1","role":"user","content":"The incident started right after deploy."},
			{"id":"msg-2","role":"assistant","content":"Deployment correlation is present in the current evidence."}
		]
	}`)
	req, err := stdhttp.NewRequestWithContext(context.Background(), stdhttp.MethodPost, server.URL+"/investigations/"+investigation.ID+"/advice", bytes.NewReader(reqBody))
	if err != nil {
		t.Fatalf("NewRequestWithContext() error = %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("POST /investigations/{id}/advice error = %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != stdhttp.StatusOK {
		t.Fatalf("POST /investigations/{id}/advice status = %d, want %d", resp.StatusCode, stdhttp.StatusOK)
	}

	var result adviceResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	if result.Data.Status == "" {
		t.Fatal("advice status is empty")
	}
	if result.Data.Summary == "" {
		t.Fatal("advice summary is empty")
	}
	if len(result.Data.Hypotheses) == 0 {
		t.Fatal("advice hypotheses are empty")
	}
	if len(result.Data.RecommendedActions) == 0 {
		t.Fatal("advice recommended_actions are empty")
	}
	if result.Data.Confidence <= 0 {
		t.Fatalf("advice confidence = %v, want > 0", result.Data.Confidence)
	}

	cited := make(map[string]bool, len(result.Data.CitedEventIDs))
	for _, id := range result.Data.CitedEventIDs {
		cited[id] = true
	}
	if !cited[deploymentEvent.ID] && !cited[alertEvent.ID] {
		t.Fatalf("cited_event_ids = %#v, want deployment or alert event", result.Data.CitedEventIDs)
	}
}
