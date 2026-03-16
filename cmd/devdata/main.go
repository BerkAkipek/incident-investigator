package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/BerkAkipek/incident-investigator/internal/database"
	"github.com/BerkAkipek/incident-investigator/internal/events"
	"github.com/BerkAkipek/incident-investigator/internal/investigations"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

const (
	seedTag       = "dev-seed"
	seedService   = "billing-api"
	seedEnv       = events.EnvironmentProduction
	seedDeployID  = "deploy-seed-42"
	seedTitle     = "Seeded billing latency investigation"
	seedSignal    = "latency_spike"
	seedSummary   = "Seeded investigation for advice endpoint testing"
	seedSource    = "dev-seed"
	seedCorrID    = "11111111-2222-4333-8444-555555555555"
	seedAlertMsg  = "p95 latency breached threshold"
	seedDeployMsg = "rolled out billing-api build 2026.03.17.1"
	seedLogMsg    = "database connection pool exhausted"
	seedTestMsg   = "checkout integration test started failing"
)

func main() {
	_ = godotenv.Load()

	if len(os.Args) < 2 {
		log.Fatalf("usage: go run ./cmd/devdata [seed|drop]")
	}

	pool, err := database.NewPostgresPoolFromEnv()
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer pool.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	switch os.Args[1] {
	case "seed":
		investigationID, err := seed(ctx, pool)
		if err != nil {
			log.Fatalf("seed data: %v", err)
		}
		log.Printf("seed complete: investigation_id=%s correlation_id=%s deployment_id=%s", investigationID, seedCorrID, seedDeployID)
	case "drop":
		if err := drop(ctx, pool); err != nil {
			log.Fatalf("drop data: %v", err)
		}
		log.Printf("drop complete: removed tagged seed data")
	default:
		log.Fatalf("unknown command %q, expected seed or drop", os.Args[1])
	}
}

func seed(ctx context.Context, pool *pgxpool.Pool) (string, error) {
	if err := drop(ctx, pool); err != nil {
		return "", err
	}

	eventRepo := events.NewPostgresRepository(pool)
	investigationRepo := investigations.NewPostgresRepository(pool)

	now := time.Now().UTC().Truncate(time.Second)
	severityInfo := events.SeverityInfo
	severityWarn := events.SeverityWarn
	severityError := events.SeverityError
	severityFatal := events.SeverityFatal

	deploymentEvent, err := eventRepo.Create(ctx, events.Event{
		Timestamp:     now.Add(-3 * time.Minute),
		Source:        seedSource,
		Service:       seedService,
		Environment:   seedEnv,
		Severity:      severityInfo,
		Type:          events.EventTypeDeployment,
		Message:       seedDeployMsg,
		CorrelationID: stringPtr(seedCorrID),
		DeploymentID:  stringPtr(seedDeployID),
		Metadata: map[string]any{
			"seed_tag": seedTag,
			"kind":     "deployment",
		},
	})
	if err != nil {
		return "", fmt.Errorf("create deployment event: %w", err)
	}

	alertEvent, err := eventRepo.Create(ctx, events.Event{
		Timestamp:     now.Add(-2 * time.Minute),
		Source:        "grafana",
		Service:       seedService,
		Environment:   seedEnv,
		Severity:      severityError,
		Type:          events.EventTypeAlert,
		Message:       seedAlertMsg,
		CorrelationID: stringPtr(seedCorrID),
		DeploymentID:  stringPtr(seedDeployID),
		Metadata: map[string]any{
			"seed_tag": seedTag,
			"kind":     "alert",
		},
	})
	if err != nil {
		return "", fmt.Errorf("create alert event: %w", err)
	}

	if _, err := eventRepo.Create(ctx, events.Event{
		Timestamp:     now.Add(-90 * time.Second),
		Source:        "app",
		Service:       seedService,
		Environment:   seedEnv,
		Severity:      severityFatal,
		Type:          events.EventTypeAppLog,
		Message:       seedLogMsg,
		CorrelationID: stringPtr(seedCorrID),
		DeploymentID:  stringPtr(seedDeployID),
		ParentEventID: &alertEvent.ID,
		Metadata: map[string]any{
			"seed_tag": seedTag,
			"kind":     "app_log",
		},
	}); err != nil {
		return "", fmt.Errorf("create app log event: %w", err)
	}

	if _, err := eventRepo.Create(ctx, events.Event{
		Timestamp:     now.Add(-75 * time.Second),
		Source:        "ci",
		Service:       seedService,
		Environment:   seedEnv,
		Severity:      severityWarn,
		Type:          events.EventTypeTest,
		Message:       seedTestMsg,
		CorrelationID: stringPtr(seedCorrID),
		DeploymentID:  stringPtr(seedDeployID),
		Metadata: map[string]any{
			"seed_tag": seedTag,
			"kind":     "test",
		},
	}); err != nil {
		return "", fmt.Errorf("create test event: %w", err)
	}

	investigation, err := investigationRepo.Create(ctx, investigations.Investigation{
		Title:          seedTitle,
		Status:         investigations.StatusOpen,
		Trigger:        investigations.TriggerAlert,
		Service:        seedService,
		Environment:    seedEnv,
		StartedAt:      now.Add(-2 * time.Minute),
		TimeWindowFrom: now.Add(-10 * time.Minute),
		TimeWindowTo:   now.Add(5 * time.Minute),
		TriggerEventID: &alertEvent.ID,
		CorrelationID:  stringPtr(seedCorrID),
		DeploymentID:   stringPtr(seedDeployID),
		Severity:       &severityError,
		Summary:        stringPtr(seedSummary),
		PrimarySignal:  stringPtr(seedSignal),
	})
	if err != nil {
		return "", fmt.Errorf("create investigation: %w", err)
	}

	log.Printf("seeded event ids: deployment=%s alert=%s", deploymentEvent.ID, alertEvent.ID)
	return investigation.ID, nil
}

func drop(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, `DELETE FROM investigations WHERE correlation_id = $1 OR deployment_id = $2 OR title = $3`, seedCorrID, seedDeployID, seedTitle); err != nil {
		return fmt.Errorf("delete investigations: %w", err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM events WHERE correlation_id = $1 OR deployment_id = $2 OR metadata->>'seed_tag' = $3`, seedCorrID, seedDeployID, seedTag); err != nil {
		return fmt.Errorf("delete events: %w", err)
	}
	return nil
}

func stringPtr(value string) *string {
	return &value
}
