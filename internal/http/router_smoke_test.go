package http

import (
	"bytes"
	"context"
	"encoding/json"
	stdhttp "net/http"
	"net/http/httptest"
	"testing"
	"time"

	appevents "github.com/BerkAkipek/incident-investigator/internal/app/events"
	appinvestigations "github.com/BerkAkipek/incident-investigator/internal/app/investigations"
	"github.com/BerkAkipek/incident-investigator/internal/database"
	"github.com/BerkAkipek/incident-investigator/internal/events"
	"github.com/BerkAkipek/incident-investigator/internal/investigations"
	"github.com/BerkAkipek/incident-investigator/internal/testutil"
)

func TestRouterSmoke(t *testing.T) {
	testutil.RequireDatabaseSmokeTest(t)

	databaseURL := testutil.TestDatabaseURL(t)

	pool, err := database.NewPostgresPool(databaseURL)
	if err != nil {
		t.Fatalf("NewPostgresPool() error = %v", err)
	}
	t.Cleanup(pool.Close)

	handler := NewRouter(
		appevents.NewService(events.NewPostgresRepository(pool)),
		appinvestigations.NewService(investigations.NewPostgresRepository(pool), events.NewPostgresRepository(pool)),
	)
	server := httptest.NewServer(handler)
	defer server.Close()

	client := server.Client()
	now := time.Now().UTC()

	eventPayload := map[string]interface{}{
		"timestamp":      now.Format(time.RFC3339),
		"source":         "smoke-test",
		"service":        "billing-api",
		"environment":    "production",
		"severity":       "error",
		"type":           "alert",
		"message":        "database timeout",
		"correlation_id": "2eb0c8d2-4f1a-4f2b-aeb7-4210f3f1b3bd",
		"deployment_id":  "deploy-42",
		"metadata": map[string]interface{}{
			"step": "router_smoke",
		},
	}

	createdEvent := createEventViaAPI(t, client, server.URL+"/events", eventPayload)
	if createdEvent.ID == "" {
		t.Fatal("POST /events returned empty ID")
	}

	gotEvent := getEventViaAPI(t, client, server.URL+"/events/"+createdEvent.ID)
	if gotEvent.ID != createdEvent.ID {
		t.Fatalf("GET /events/{id} ID = %q, want %q", gotEvent.ID, createdEvent.ID)
	}

	investigationPayload := map[string]interface{}{
		"title":            "Billing API anomaly in production",
		"status":           "open",
		"trigger":          "anomaly",
		"service":          "billing-api",
		"environment":      "production",
		"started_at":       now.Format(time.RFC3339),
		"time_window_from": now.Add(-2 * time.Minute).Format(time.RFC3339),
		"time_window_to":   now.Add(2 * time.Minute).Format(time.RFC3339),
		"trigger_event_id": createdEvent.ID,
		"correlation_id":   "2eb0c8d2-4f1a-4f2b-aeb7-4210f3f1b3bd",
		"deployment_id":    "deploy-42",
		"severity":         "error",
		"summary":          "Router smoke investigation",
		"primary_signal":   "error_rate_spike",
	}

	createdInvestigation := createInvestigationViaAPI(t, client, server.URL+"/investigations", investigationPayload)
	if createdInvestigation.ID == "" {
		t.Fatal("POST /investigations returned empty ID")
	}

	gotInvestigation := getInvestigationViaAPI(t, client, server.URL+"/investigations/"+createdInvestigation.ID)
	if gotInvestigation.ID != createdInvestigation.ID {
		t.Fatalf("GET /investigations/{id} ID = %q, want %q", gotInvestigation.ID, createdInvestigation.ID)
	}

	listInvestigationsResponse := getInvestigationsViaAPI(t, client, server.URL+"/investigations?service=billing-api&environment=production&status=open&limit=10")
	if listInvestigationsResponse.Pagination.Count == 0 {
		t.Fatal("GET /investigations returned no investigations")
	}

	patchBody := []byte(`{"status":"triaging","summary":"Deployment path under review"}`)
	req, err := stdhttp.NewRequestWithContext(context.Background(), stdhttp.MethodPatch, server.URL+"/investigations/"+createdInvestigation.ID, bytes.NewReader(patchBody))
	if err != nil {
		t.Fatalf("NewRequestWithContext() error = %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("PATCH /investigations/{id} error = %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != stdhttp.StatusOK {
		t.Fatalf("PATCH /investigations/{id} status = %d, want %d", resp.StatusCode, stdhttp.StatusOK)
	}

	var patched investigationResponse
	if err := json.NewDecoder(resp.Body).Decode(&patched); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if patched.Data.Status != investigations.StatusTriaging {
		t.Fatalf("PATCH /investigations/{id} status = %q, want %q", patched.Data.Status, investigations.StatusTriaging)
	}

	eventsResponse := getEventsViaAPI(t, client, server.URL+"/investigations/"+createdInvestigation.ID+"/events?limit=10")
	if len(eventsResponse.Data) == 0 {
		t.Fatal("GET /investigations/{id}/events returned no events")
	}
}

func createEventViaAPI(t *testing.T, client *stdhttp.Client, url string, payload map[string]interface{}) events.Event {
	t.Helper()

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	resp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST /events error = %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != stdhttp.StatusCreated {
		t.Fatalf("POST /events status = %d, want %d", resp.StatusCode, stdhttp.StatusCreated)
	}

	var result eventResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	return result.Data
}

func getEventViaAPI(t *testing.T, client *stdhttp.Client, url string) events.Event {
	t.Helper()

	resp, err := client.Get(url)
	if err != nil {
		t.Fatalf("GET event error = %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != stdhttp.StatusOK {
		t.Fatalf("GET event status = %d, want %d", resp.StatusCode, stdhttp.StatusOK)
	}

	var result eventResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	return result.Data
}

func createInvestigationViaAPI(t *testing.T, client *stdhttp.Client, url string, payload map[string]interface{}) investigations.Investigation {
	t.Helper()

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	resp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST /investigations error = %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != stdhttp.StatusCreated {
		t.Fatalf("POST /investigations status = %d, want %d", resp.StatusCode, stdhttp.StatusCreated)
	}

	var result investigationResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	return result.Data
}

func getInvestigationViaAPI(t *testing.T, client *stdhttp.Client, url string) investigations.Investigation {
	t.Helper()

	resp, err := client.Get(url)
	if err != nil {
		t.Fatalf("GET investigation error = %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != stdhttp.StatusOK {
		t.Fatalf("GET investigation status = %d, want %d", resp.StatusCode, stdhttp.StatusOK)
	}

	var result investigationResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	return result.Data
}

func getInvestigationsViaAPI(t *testing.T, client *stdhttp.Client, url string) investigationsResponse {
	t.Helper()

	resp, err := client.Get(url)
	if err != nil {
		t.Fatalf("GET investigations error = %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != stdhttp.StatusOK {
		t.Fatalf("GET investigations status = %d, want %d", resp.StatusCode, stdhttp.StatusOK)
	}

	var result investigationsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	return result
}

func getEventsViaAPI(t *testing.T, client *stdhttp.Client, url string) eventsResponse {
	t.Helper()

	resp, err := client.Get(url)
	if err != nil {
		t.Fatalf("GET investigation events error = %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != stdhttp.StatusOK {
		t.Fatalf("GET investigation events status = %d, want %d", resp.StatusCode, stdhttp.StatusOK)
	}

	var result eventsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	return result
}
