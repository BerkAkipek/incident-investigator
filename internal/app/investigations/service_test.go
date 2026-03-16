package investigations

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/BerkAkipek/incident-investigator/internal/app/analysis"
	domainevents "github.com/BerkAkipek/incident-investigator/internal/events"
	domaininvestigations "github.com/BerkAkipek/incident-investigator/internal/investigations"
	"github.com/jackc/pgx/v5"
)

type stubInvestigationRepo struct {
	createFn  func(ctx context.Context, investigation domaininvestigations.Investigation) (domaininvestigations.Investigation, error)
	getByIDFn func(ctx context.Context, id string) (domaininvestigations.Investigation, error)
	listFn    func(ctx context.Context, filter domaininvestigations.Filter) ([]domaininvestigations.Investigation, error)
	updateFn  func(ctx context.Context, investigation domaininvestigations.Investigation) (domaininvestigations.Investigation, error)
}

func (s stubInvestigationRepo) Create(ctx context.Context, investigation domaininvestigations.Investigation) (domaininvestigations.Investigation, error) {
	return s.createFn(ctx, investigation)
}

func (s stubInvestigationRepo) GetByID(ctx context.Context, id string) (domaininvestigations.Investigation, error) {
	return s.getByIDFn(ctx, id)
}

func (s stubInvestigationRepo) List(ctx context.Context, filter domaininvestigations.Filter) ([]domaininvestigations.Investigation, error) {
	return s.listFn(ctx, filter)
}

func (s stubInvestigationRepo) Update(ctx context.Context, investigation domaininvestigations.Investigation) (domaininvestigations.Investigation, error) {
	return s.updateFn(ctx, investigation)
}

type stubEventRepo struct {
	getByIDFn func(ctx context.Context, id string) (domainevents.Event, error)
	listFn    func(ctx context.Context, filter domainevents.EventFilter) ([]domainevents.Event, error)
}

func (s stubEventRepo) GetByID(ctx context.Context, id string) (domainevents.Event, error) {
	return s.getByIDFn(ctx, id)
}

func (s stubEventRepo) List(ctx context.Context, filter domainevents.EventFilter) ([]domainevents.Event, error) {
	return s.listFn(ctx, filter)
}

func TestValidateInvestigationRejectsInvalidUUID(t *testing.T) {
	t.Parallel()

	_, err := ValidateInvestigation(domaininvestigations.Investigation{
		Title:          "Billing anomaly",
		Status:         domaininvestigations.StatusOpen,
		Trigger:        domaininvestigations.TriggerAnomaly,
		Service:        "billing-api",
		Environment:    domainevents.EnvironmentProduction,
		StartedAt:      time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC),
		TimeWindowFrom: time.Date(2026, time.March, 16, 9, 45, 0, 0, time.UTC),
		TimeWindowTo:   time.Date(2026, time.March, 16, 10, 30, 0, 0, time.UTC),
		CorrelationID:  stringPtr("not-a-uuid"),
	})
	if err == nil {
		t.Fatal("expected validation error")
	}
	if !IsValidationError(err) {
		t.Fatalf("expected ValidationError, got %T", err)
	}
}

func TestServiceUpdateAppliesInputAndValidates(t *testing.T) {
	t.Parallel()

	summary := "Investigating deployment timing"
	service := NewService(
		stubInvestigationRepo{
			createFn: func(context.Context, domaininvestigations.Investigation) (domaininvestigations.Investigation, error) {
				return domaininvestigations.Investigation{}, nil
			},
			getByIDFn: func(_ context.Context, id string) (domaininvestigations.Investigation, error) {
				return domaininvestigations.Investigation{
					ID:             id,
					Title:          "Billing anomaly",
					Status:         domaininvestigations.StatusOpen,
					Trigger:        domaininvestigations.TriggerAnomaly,
					Service:        "billing-api",
					Environment:    domainevents.EnvironmentProduction,
					StartedAt:      time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC),
					TimeWindowFrom: time.Date(2026, time.March, 16, 9, 45, 0, 0, time.UTC),
					TimeWindowTo:   time.Date(2026, time.March, 16, 10, 30, 0, 0, time.UTC),
				}, nil
			},
			listFn: func(context.Context, domaininvestigations.Filter) ([]domaininvestigations.Investigation, error) {
				return nil, nil
			},
			updateFn: func(_ context.Context, investigation domaininvestigations.Investigation) (domaininvestigations.Investigation, error) {
				return investigation, nil
			},
		},
		stubEventRepo{
			getByIDFn: func(context.Context, string) (domainevents.Event, error) { return domainevents.Event{}, nil },
			listFn:    func(context.Context, domainevents.EventFilter) ([]domainevents.Event, error) { return nil, nil },
		},
	)

	updated, err := service.Update(context.Background(), "investigation-1", UpdateInput{
		Status:     statusPtr(domaininvestigations.StatusTriaging),
		Summary:    &summary,
		SummarySet: true,
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.Status != domaininvestigations.StatusTriaging {
		t.Fatalf("Status = %q, want %q", updated.Status, domaininvestigations.StatusTriaging)
	}
	if updated.Summary == nil || *updated.Summary != summary {
		t.Fatalf("Summary = %#v, want %q", updated.Summary, summary)
	}
}

func TestServiceUpdateCanClearNullableFields(t *testing.T) {
	t.Parallel()

	summary := "Investigating deployment timing"
	resolution := "temporary rollback"
	endedAt := time.Date(2026, time.March, 16, 10, 15, 0, 0, time.UTC)
	service := NewService(
		stubInvestigationRepo{
			createFn: func(context.Context, domaininvestigations.Investigation) (domaininvestigations.Investigation, error) {
				return domaininvestigations.Investigation{}, nil
			},
			getByIDFn: func(_ context.Context, id string) (domaininvestigations.Investigation, error) {
				return domaininvestigations.Investigation{
					ID:               id,
					Title:            "Billing anomaly",
					Status:           domaininvestigations.StatusOpen,
					Trigger:          domaininvestigations.TriggerAnomaly,
					Service:          "billing-api",
					Environment:      domainevents.EnvironmentProduction,
					StartedAt:        time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC),
					TimeWindowFrom:   time.Date(2026, time.March, 16, 9, 45, 0, 0, time.UTC),
					TimeWindowTo:     time.Date(2026, time.March, 16, 10, 30, 0, 0, time.UTC),
					Summary:          &summary,
					ResolutionReason: &resolution,
					EndedAt:          &endedAt,
				}, nil
			},
			listFn: func(context.Context, domaininvestigations.Filter) ([]domaininvestigations.Investigation, error) {
				return nil, nil
			},
			updateFn: func(_ context.Context, investigation domaininvestigations.Investigation) (domaininvestigations.Investigation, error) {
				return investigation, nil
			},
		},
		stubEventRepo{
			getByIDFn: func(context.Context, string) (domainevents.Event, error) { return domainevents.Event{}, nil },
			listFn:    func(context.Context, domainevents.EventFilter) ([]domainevents.Event, error) { return nil, nil },
		},
	)

	updated, err := service.Update(context.Background(), "investigation-1", UpdateInput{
		Summary:             nil,
		SummarySet:          true,
		ResolutionReason:    nil,
		ResolutionReasonSet: true,
		EndedAt:             nil,
		EndedAtSet:          true,
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.Summary != nil {
		t.Fatalf("Summary = %#v, want nil", updated.Summary)
	}
	if updated.ResolutionReason != nil {
		t.Fatalf("ResolutionReason = %#v, want nil", updated.ResolutionReason)
	}
	if updated.EndedAt != nil {
		t.Fatalf("EndedAt = %#v, want nil", updated.EndedAt)
	}
}

func TestServiceListEventsScopesFilterFromInvestigation(t *testing.T) {
	t.Parallel()

	var captured domainevents.EventFilter
	correlationID := "2eb0c8d2-4f1a-4f2b-aeb7-4210f3f1b3bd"
	deploymentID := "deploy-42"
	severity := domainevents.SeverityError

	service := NewService(
		stubInvestigationRepo{
			createFn: func(context.Context, domaininvestigations.Investigation) (domaininvestigations.Investigation, error) {
				return domaininvestigations.Investigation{}, nil
			},
			getByIDFn: func(context.Context, string) (domaininvestigations.Investigation, error) {
				return domaininvestigations.Investigation{
					ID:             "investigation-1",
					Title:          "Billing anomaly",
					Status:         domaininvestigations.StatusOpen,
					Trigger:        domaininvestigations.TriggerAnomaly,
					Service:        "billing-api",
					Environment:    domainevents.EnvironmentProduction,
					StartedAt:      time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC),
					TimeWindowFrom: time.Date(2026, time.March, 16, 9, 45, 0, 0, time.UTC),
					TimeWindowTo:   time.Date(2026, time.March, 16, 10, 30, 0, 0, time.UTC),
					CorrelationID:  &correlationID,
					DeploymentID:   &deploymentID,
					Severity:       &severity,
				}, nil
			},
			listFn: func(context.Context, domaininvestigations.Filter) ([]domaininvestigations.Investigation, error) {
				return nil, nil
			},
			updateFn: func(context.Context, domaininvestigations.Investigation) (domaininvestigations.Investigation, error) {
				return domaininvestigations.Investigation{}, nil
			},
		},
		stubEventRepo{
			getByIDFn: func(context.Context, string) (domainevents.Event, error) { return domainevents.Event{}, nil },
			listFn: func(_ context.Context, filter domainevents.EventFilter) ([]domainevents.Event, error) {
				captured = filter
				return []domainevents.Event{{ID: "event-1"}}, nil
			},
		},
	)

	_, _, err := service.ListEvents(context.Background(), "investigation-1", domainevents.EventFilter{Limit: 10})
	if err != nil {
		t.Fatalf("ListEvents() error = %v", err)
	}
	if captured.Service == nil || *captured.Service != "billing-api" {
		t.Fatalf("Service = %#v, want billing-api", captured.Service)
	}
	if captured.CorrelationID == nil || *captured.CorrelationID != correlationID {
		t.Fatalf("CorrelationID = %#v, want %q", captured.CorrelationID, correlationID)
	}
}

func TestBuildContextIncludesTriggerEventWhenAvailable(t *testing.T) {
	t.Parallel()

	triggerID := "2eb0c8d2-4f1a-4f2b-aeb7-4210f3f1b3bd"
	service := NewService(
		stubInvestigationRepo{
			createFn: func(context.Context, domaininvestigations.Investigation) (domaininvestigations.Investigation, error) {
				return domaininvestigations.Investigation{}, nil
			},
			getByIDFn: func(context.Context, string) (domaininvestigations.Investigation, error) {
				return domaininvestigations.Investigation{
					ID:             "investigation-1",
					Title:          "Billing anomaly",
					Status:         domaininvestigations.StatusOpen,
					Trigger:        domaininvestigations.TriggerAnomaly,
					Service:        "billing-api",
					Environment:    domainevents.EnvironmentProduction,
					StartedAt:      time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC),
					TimeWindowFrom: time.Date(2026, time.March, 16, 9, 45, 0, 0, time.UTC),
					TimeWindowTo:   time.Date(2026, time.March, 16, 10, 30, 0, 0, time.UTC),
					TriggerEventID: &triggerID,
				}, nil
			},
			listFn: func(context.Context, domaininvestigations.Filter) ([]domaininvestigations.Investigation, error) {
				return nil, nil
			},
			updateFn: func(context.Context, domaininvestigations.Investigation) (domaininvestigations.Investigation, error) {
				return domaininvestigations.Investigation{}, nil
			},
		},
		stubEventRepo{
			getByIDFn: func(_ context.Context, id string) (domainevents.Event, error) {
				return domainevents.Event{ID: id, Severity: domainevents.SeverityError, Type: domainevents.EventTypeAlert}, nil
			},
			listFn: func(context.Context, domainevents.EventFilter) ([]domainevents.Event, error) {
				return []domainevents.Event{{ID: "event-1", Severity: domainevents.SeverityError, Type: domainevents.EventTypeAlert}}, nil
			},
		},
	)

	ctx, err := service.BuildContext(context.Background(), "investigation-1")
	if err != nil {
		t.Fatalf("BuildContext() error = %v", err)
	}
	if ctx.TriggerEvent == nil || ctx.TriggerEvent.ID != triggerID {
		t.Fatalf("TriggerEvent = %#v, want ID %q", ctx.TriggerEvent, triggerID)
	}
}

func TestBuildContextReturnsErrorWhenTriggerEventLookupFails(t *testing.T) {
	t.Parallel()

	triggerID := "2eb0c8d2-4f1a-4f2b-aeb7-4210f3f1b3bd"
	service := NewService(
		stubInvestigationRepo{
			createFn: func(context.Context, domaininvestigations.Investigation) (domaininvestigations.Investigation, error) {
				return domaininvestigations.Investigation{}, nil
			},
			getByIDFn: func(context.Context, string) (domaininvestigations.Investigation, error) {
				return domaininvestigations.Investigation{
					ID:             "investigation-1",
					Title:          "Billing anomaly",
					Status:         domaininvestigations.StatusOpen,
					Trigger:        domaininvestigations.TriggerAnomaly,
					Service:        "billing-api",
					Environment:    domainevents.EnvironmentProduction,
					StartedAt:      time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC),
					TimeWindowFrom: time.Date(2026, time.March, 16, 9, 45, 0, 0, time.UTC),
					TimeWindowTo:   time.Date(2026, time.March, 16, 10, 30, 0, 0, time.UTC),
					TriggerEventID: &triggerID,
				}, nil
			},
			listFn: func(context.Context, domaininvestigations.Filter) ([]domaininvestigations.Investigation, error) {
				return nil, nil
			},
			updateFn: func(context.Context, domaininvestigations.Investigation) (domaininvestigations.Investigation, error) {
				return domaininvestigations.Investigation{}, nil
			},
		},
		stubEventRepo{
			getByIDFn: func(_ context.Context, _ string) (domainevents.Event, error) {
				return domainevents.Event{}, pgx.ErrNoRows
			},
			listFn: func(context.Context, domainevents.EventFilter) ([]domainevents.Event, error) {
				return []domainevents.Event{{ID: "event-1", Severity: domainevents.SeverityError, Type: domainevents.EventTypeAlert}}, nil
			},
		},
	)

	_, err := service.BuildContext(context.Background(), "investigation-1")
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("BuildContext() error = %v, want pgx.ErrNoRows", err)
	}
}

func TestServiceCreateUsesCreateInput(t *testing.T) {
	t.Parallel()

	service := NewService(
		stubInvestigationRepo{
			createFn: func(_ context.Context, investigation domaininvestigations.Investigation) (domaininvestigations.Investigation, error) {
				investigation.ID = "investigation-1"
				return investigation, nil
			},
			getByIDFn: func(context.Context, string) (domaininvestigations.Investigation, error) {
				return domaininvestigations.Investigation{}, nil
			},
			listFn: func(context.Context, domaininvestigations.Filter) ([]domaininvestigations.Investigation, error) {
				return nil, nil
			},
			updateFn: func(context.Context, domaininvestigations.Investigation) (domaininvestigations.Investigation, error) {
				return domaininvestigations.Investigation{}, nil
			},
		},
		stubEventRepo{
			getByIDFn: func(context.Context, string) (domainevents.Event, error) { return domainevents.Event{}, nil },
			listFn:    func(context.Context, domainevents.EventFilter) ([]domainevents.Event, error) { return nil, nil },
		},
	)

	created, err := service.Create(context.Background(), CreateInput{
		Title:          "Billing anomaly",
		Status:         domaininvestigations.StatusOpen,
		Trigger:        domaininvestigations.TriggerAnomaly,
		Service:        "billing-api",
		Environment:    domainevents.EnvironmentProduction,
		StartedAt:      time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC),
		TimeWindowFrom: time.Date(2026, time.March, 16, 9, 45, 0, 0, time.UTC),
		TimeWindowTo:   time.Date(2026, time.March, 16, 10, 30, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if created.ID != "investigation-1" {
		t.Fatalf("ID = %q, want %q", created.ID, "investigation-1")
	}
}

func TestIsValidationError(t *testing.T) {
	t.Parallel()

	if !IsValidationError(ValidationError{Message: "boom"}) {
		t.Fatal("expected ValidationError to be recognized")
	}
	if IsValidationError(pgx.ErrNoRows) {
		t.Fatal("did not expect pgx.ErrNoRows to be treated as ValidationError")
	}
}

func statusPtr(value domaininvestigations.Status) *domaininvestigations.Status {
	return &value
}

func stringPtr(value string) *string {
	return &value
}

var _ = analysis.Context{}
var _ = errors.New
