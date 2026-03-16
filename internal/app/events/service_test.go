package events

import (
	"context"
	"strings"
	"testing"
	"time"

	domainevents "github.com/BerkAkipek/incident-investigator/internal/events"
)

type stubRepository struct {
	createFn  func(ctx context.Context, event domainevents.Event) (domainevents.Event, error)
	getByIDFn func(ctx context.Context, id string) (domainevents.Event, error)
	listFn    func(ctx context.Context, filter domainevents.EventFilter) ([]domainevents.Event, error)
}

func (s stubRepository) Create(ctx context.Context, event domainevents.Event) (domainevents.Event, error) {
	return s.createFn(ctx, event)
}

func (s stubRepository) GetByID(ctx context.Context, id string) (domainevents.Event, error) {
	return s.getByIDFn(ctx, id)
}

func (s stubRepository) List(ctx context.Context, filter domainevents.EventFilter) ([]domainevents.Event, error) {
	return s.listFn(ctx, filter)
}

func TestValidateEventNormalizesFields(t *testing.T) {
	t.Parallel()

	event, err := ValidateEvent(domainevents.Event{
		Timestamp:   time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC),
		Source:      " grafana ",
		Service:     " billing-api ",
		Environment: " production ",
		Severity:    domainevents.SeverityError,
		Type:        domainevents.EventTypeAlert,
		Message:     " timeout detected ",
	})
	if err != nil {
		t.Fatalf("ValidateEvent() error = %v", err)
	}
	if event.Source != "grafana" {
		t.Fatalf("Source = %q, want %q", event.Source, "grafana")
	}
	if event.Service != "billing-api" {
		t.Fatalf("Service = %q, want %q", event.Service, "billing-api")
	}
	if event.Environment != "production" {
		t.Fatalf("Environment = %q, want %q", event.Environment, "production")
	}
	if event.Message != "timeout detected" {
		t.Fatalf("Message = %q, want %q", event.Message, "timeout detected")
	}
	if event.Metadata == nil {
		t.Fatal("Metadata = nil, want initialized map")
	}
}

func TestValidateEventRejectsOversizedMetadata(t *testing.T) {
	t.Parallel()

	_, err := ValidateEvent(domainevents.Event{
		Timestamp:   time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC),
		Source:      "grafana",
		Service:     "billing-api",
		Environment: "production",
		Severity:    domainevents.SeverityError,
		Type:        domainevents.EventTypeAlert,
		Message:     "timeout detected",
		Metadata: map[string]interface{}{
			"blob": strings.Repeat("x", maxMetadataBytes),
		},
	})
	if err == nil {
		t.Fatal("expected validation error for oversized metadata")
	}
}

func TestServiceCreateValidatesBeforeRepository(t *testing.T) {
	t.Parallel()

	called := false
	service := NewService(stubRepository{
		createFn: func(_ context.Context, event domainevents.Event) (domainevents.Event, error) {
			called = true
			event.ID = "event-1"
			return event, nil
		},
		getByIDFn: func(context.Context, string) (domainevents.Event, error) { return domainevents.Event{}, nil },
		listFn:    func(context.Context, domainevents.EventFilter) ([]domainevents.Event, error) { return nil, nil },
	})

	_, err := service.Create(context.Background(), domainevents.Event{
		Timestamp:   time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC),
		Source:      "grafana",
		Service:     "billing-api",
		Environment: "production",
		Severity:    domainevents.SeverityError,
		Type:        domainevents.EventTypeAlert,
		Message:     "timeout detected",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if !called {
		t.Fatal("repository Create() was not called")
	}
}

func TestServiceCreateRejectsInvalidEvent(t *testing.T) {
	t.Parallel()

	service := NewService(stubRepository{
		createFn: func(context.Context, domainevents.Event) (domainevents.Event, error) {
			t.Fatal("repository Create() should not be called")
			return domainevents.Event{}, nil
		},
		getByIDFn: func(context.Context, string) (domainevents.Event, error) { return domainevents.Event{}, nil },
		listFn:    func(context.Context, domainevents.EventFilter) ([]domainevents.Event, error) { return nil, nil },
	})

	_, err := service.Create(context.Background(), domainevents.Event{})
	if err == nil {
		t.Fatal("expected validation error")
	}
}
