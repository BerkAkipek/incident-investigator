package investigations

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/BerkAkipek/incident-investigator/internal/database"
	"github.com/BerkAkipek/incident-investigator/internal/events"
	"github.com/BerkAkipek/incident-investigator/internal/testutil"
)

func TestBuildListQueryDefaults(t *testing.T) {
	t.Parallel()

	query, args := buildListQuery(Filter{})

	if !strings.Contains(query, "ORDER BY started_at DESC, id DESC") {
		t.Fatalf("query = %q, want deterministic ordering", query)
	}
	if strings.Contains(query, "WHERE ") {
		t.Fatalf("query = %q, did not expect WHERE clause", query)
	}

	wantArgs := []interface{}{100, 0}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Fatalf("args = %#v, want %#v", args, wantArgs)
	}
}

func TestBuildListQueryIncludesFilters(t *testing.T) {
	t.Parallel()

	service := "billing-api"
	environment := "production"
	status := StatusTriaging
	trigger := TriggerAnomaly
	from := time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC)
	to := time.Date(2026, time.March, 16, 11, 0, 0, 0, time.UTC)

	query, args := buildListQuery(Filter{
		Service:     &service,
		Environment: &environment,
		Status:      &status,
		Trigger:     &trigger,
		From:        &from,
		To:          &to,
		Limit:       25,
		Offset:      50,
	})

	for _, snippet := range []string{
		"WHERE service = $1 AND environment = $2 AND status = $3 AND trigger = $4 AND started_at >= $5 AND started_at <= $6",
		"ORDER BY started_at DESC, id DESC",
		"LIMIT $7 OFFSET $8",
	} {
		if !strings.Contains(query, snippet) {
			t.Fatalf("query = %q, want snippet %q", query, snippet)
		}
	}

	wantArgs := []interface{}{service, environment, status, trigger, from, to, 25, 50}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Fatalf("args = %#v, want %#v", args, wantArgs)
	}
}

func TestPostgresRepositorySmoke(t *testing.T) {
	testutil.RequireDatabaseSmokeTest(t)

	databaseURL := testutil.TestDatabaseURL(t)

	pool, err := database.NewPostgresPool(databaseURL)
	if err != nil {
		t.Fatalf("NewPostgresPool() error = %v", err)
	}
	t.Cleanup(pool.Close)

	eventRepo := events.NewPostgresRepository(pool)
	repo := NewPostgresRepository(pool)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	serviceName := "billing-api"
	correlationID := "2eb0c8d2-4f1a-4f2b-aeb7-4210f3f1b3bd"
	deploymentID := "deploy-42"
	severity := events.SeverityError

	triggerEvent, err := eventRepo.Create(ctx, events.Event{
		Timestamp:     time.Now().UTC().Add(-2 * time.Minute),
		Source:        "smoke-test",
		Service:       serviceName,
		Environment:   events.EnvironmentProduction,
		Severity:      severity,
		Type:          events.EventTypeAlert,
		Message:       "trigger event",
		CorrelationID: &correlationID,
		DeploymentID:  &deploymentID,
		Metadata:      map[string]interface{}{"step": "investigation_repository_smoke"},
	})
	if err != nil {
		t.Fatalf("eventRepo.Create() error = %v", err)
	}

	investigation, err := repo.Create(ctx, Investigation{
		Title:          "Billing API anomaly in production",
		Status:         StatusOpen,
		Trigger:        TriggerAnomaly,
		Service:        serviceName,
		Environment:    events.EnvironmentProduction,
		StartedAt:      time.Now().UTC().Add(-time.Minute),
		TimeWindowFrom: time.Now().UTC().Add(-5 * time.Minute),
		TimeWindowTo:   time.Now().UTC().Add(5 * time.Minute),
		TriggerEventID: &triggerEvent.ID,
		CorrelationID:  &correlationID,
		DeploymentID:   &deploymentID,
		Severity:       &severity,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if investigation.ID == "" {
		t.Fatal("Create() returned empty ID")
	}

	got, err := repo.GetByID(ctx, investigation.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if got.ID != investigation.ID {
		t.Fatalf("GetByID() ID = %q, want %q", got.ID, investigation.ID)
	}
	if got.TriggerEventID == nil || *got.TriggerEventID != triggerEvent.ID {
		t.Fatalf("GetByID() TriggerEventID = %#v, want %q", got.TriggerEventID, triggerEvent.ID)
	}

	list, err := repo.List(ctx, Filter{
		Service:     &serviceName,
		Environment: stringPtr(events.EnvironmentProduction),
		Status:      statusPtr(StatusOpen),
		Limit:       20,
	})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(list) == 0 {
		t.Fatal("List() returned no investigations")
	}

	summary := "Triaging deployment-related anomaly"
	investigation.Status = StatusTriaging
	investigation.Summary = &summary

	updated, err := repo.Update(ctx, investigation)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.Status != StatusTriaging {
		t.Fatalf("Update() Status = %q, want %q", updated.Status, StatusTriaging)
	}
	if updated.Summary == nil || *updated.Summary != summary {
		t.Fatalf("Update() Summary = %#v, want %q", updated.Summary, summary)
	}
}

func statusPtr(value Status) *Status {
	return &value
}

func stringPtr(value string) *string {
	return &value
}
