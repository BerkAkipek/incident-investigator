package events

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BerkAkipek/incident-investigator/internal/database"
	"github.com/joho/godotenv"
)

func TestPostgresRepositorySmoke(t *testing.T) {
	if os.Getenv("DATABASE_SMOKE_TEST") != "1" {
		t.Skip("set DATABASE_SMOKE_TEST=1 to run live repository smoke test")
	}

	databaseURL := testDatabaseURL(t)

	pool, err := database.NewPostgresPool(databaseURL)
	if err != nil {
		t.Fatalf("NewPostgresPool() error = %v", err)
	}
	t.Cleanup(pool.Close)

	repo := NewPostgresRepository(pool)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	serviceName := fmt.Sprintf("checkout-service-%d", time.Now().UnixNano())
	message := fmt.Sprintf("repository smoke test %d", time.Now().UnixNano())

	created, err := repo.Create(ctx, Event{
		Timestamp:   time.Now().UTC(),
		Source:      "test",
		Service:     serviceName,
		Environment: "development",
		Severity:    SeverityInfo,
		Type:        EventTypeAppLog,
		Message:     message,
		Metadata: map[string]interface{}{
			"step": "repository_smoke_test",
		},
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if created.ID == "" {
		t.Fatal("Create() returned empty ID")
	}
	if created.CreatedAt.IsZero() {
		t.Fatal("Create() returned zero CreatedAt")
	}

	got, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}

	if got.ID != created.ID {
		t.Fatalf("GetByID() ID = %q, want %q", got.ID, created.ID)
	}
	if got.Service != serviceName {
		t.Fatalf("GetByID() Service = %q, want %q", got.Service, serviceName)
	}
	if got.Message != message {
		t.Fatalf("GetByID() Message = %q, want %q", got.Message, message)
	}
	if got.Metadata["step"] != "repository_smoke_test" {
		t.Fatalf("GetByID() metadata step = %#v, want %q", got.Metadata["step"], "repository_smoke_test")
	}

	list, err := repo.List(ctx, EventFilter{Limit: 20})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(list) == 0 {
		t.Fatal("List() returned no events")
	}

	found := false
	for _, event := range list {
		if event.ID == created.ID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("List() did not include created event %q", created.ID)
	}
}

func testDatabaseURL(t *testing.T) string {
	t.Helper()

	if databaseURL := os.Getenv("DATABASE_URL"); databaseURL != "" {
		return databaseURL
	}

	envPath := filepath.Join("..", "..", ".env")
	values, err := godotenv.Read(envPath)
	if err != nil {
		t.Fatalf("failed to read %s: %v", envPath, err)
	}

	databaseURL := values["DATABASE_URL"]
	if databaseURL == "" {
		t.Fatalf("DATABASE_URL is missing from %s", envPath)
	}

	return databaseURL
}
