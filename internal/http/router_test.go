package http

import (
	"bytes"
	"context"
	stdhttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	appadviser "github.com/BerkAkipek/incident-investigator/internal/app/adviser"
	"github.com/BerkAkipek/incident-investigator/internal/app/analysis"
	appinvestigations "github.com/BerkAkipek/incident-investigator/internal/app/investigations"
	"github.com/BerkAkipek/incident-investigator/internal/events"
	"github.com/BerkAkipek/incident-investigator/internal/investigations"
	"github.com/jackc/pgx/v5"
)

type stubEventService struct {
	createFn func(context.Context, events.Event) (events.Event, error)
	getFn    func(context.Context, string) (events.Event, error)
	listFn   func(context.Context, events.EventFilter) ([]events.Event, error)
}

func (s stubEventService) Create(ctx context.Context, event events.Event) (events.Event, error) {
	return s.createFn(ctx, event)
}

func (s stubEventService) GetByID(ctx context.Context, id string) (events.Event, error) {
	return s.getFn(ctx, id)
}

func (s stubEventService) List(ctx context.Context, filter events.EventFilter) ([]events.Event, error) {
	return s.listFn(ctx, filter)
}

type stubInvestigationService struct {
	createFn     func(context.Context, appinvestigations.CreateInput) (investigations.Investigation, error)
	getFn        func(context.Context, string) (investigations.Investigation, error)
	listFn       func(context.Context, investigations.Filter) ([]investigations.Investigation, error)
	updateFn     func(context.Context, string, appinvestigations.UpdateInput) (investigations.Investigation, error)
	buildCtxFn   func(context.Context, string) (analysis.Context, error)
	listEventsFn func(context.Context, string, events.EventFilter) ([]events.Event, investigations.Investigation, error)
}

func (s stubInvestigationService) Create(ctx context.Context, input appinvestigations.CreateInput) (investigations.Investigation, error) {
	return s.createFn(ctx, input)
}

func (s stubInvestigationService) Get(ctx context.Context, id string) (investigations.Investigation, error) {
	return s.getFn(ctx, id)
}

func (s stubInvestigationService) List(ctx context.Context, filter investigations.Filter) ([]investigations.Investigation, error) {
	return s.listFn(ctx, filter)
}

func (s stubInvestigationService) Update(ctx context.Context, id string, input appinvestigations.UpdateInput) (investigations.Investigation, error) {
	return s.updateFn(ctx, id, input)
}

func (s stubInvestigationService) BuildContext(ctx context.Context, id string) (analysis.Context, error) {
	return s.buildCtxFn(ctx, id)
}

func (s stubInvestigationService) ListEvents(ctx context.Context, id string, filter events.EventFilter) ([]events.Event, investigations.Investigation, error) {
	return s.listEventsFn(ctx, id, filter)
}

type stubAdviserService struct {
	respondFn func(context.Context, appadviser.ChatRequest) (appadviser.ChatResponse, error)
}

func (s stubAdviserService) Respond(ctx context.Context, request appadviser.ChatRequest) (appadviser.ChatResponse, error) {
	return s.respondFn(ctx, request)
}

func defaultEventService() stubEventService {
	return stubEventService{
		createFn: func(context.Context, events.Event) (events.Event, error) { return events.Event{}, nil },
		getFn:    func(context.Context, string) (events.Event, error) { return events.Event{}, nil },
		listFn:   func(context.Context, events.EventFilter) ([]events.Event, error) { return nil, nil },
	}
}

func defaultInvestigationService() stubInvestigationService {
	return stubInvestigationService{
		createFn: func(context.Context, appinvestigations.CreateInput) (investigations.Investigation, error) {
			return investigations.Investigation{}, nil
		},
		getFn: func(context.Context, string) (investigations.Investigation, error) {
			return investigations.Investigation{}, nil
		},
		listFn: func(context.Context, investigations.Filter) ([]investigations.Investigation, error) {
			return nil, nil
		},
		updateFn: func(context.Context, string, appinvestigations.UpdateInput) (investigations.Investigation, error) {
			return investigations.Investigation{}, nil
		},
		buildCtxFn: func(context.Context, string) (analysis.Context, error) {
			return analysis.Context{}, nil
		},
		listEventsFn: func(context.Context, string, events.EventFilter) ([]events.Event, investigations.Investigation, error) {
			return nil, investigations.Investigation{}, nil
		},
	}
}

func TestCreateEventRejectsInvalidPayload(t *testing.T) {
	t.Parallel()

	handler := NewRouter(defaultEventService(), defaultInvestigationService())
	req := httptest.NewRequest(stdhttp.MethodPost, "/events", bytes.NewBufferString(`{"timestamp":"2026-03-16T10:00:00Z","source":"grafana","service":"billing-api","environment":"production","severity":"critical","type":"error","message":"database connection timeout","correlation_id":"abc-123"}`))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != stdhttp.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, stdhttp.StatusBadRequest)
	}
}

func TestGetEventByIDNotFound(t *testing.T) {
	t.Parallel()

	handler := NewRouter(stubEventService{
		createFn: defaultEventService().createFn,
		getFn: func(context.Context, string) (events.Event, error) {
			return events.Event{}, pgx.ErrNoRows
		},
		listFn: defaultEventService().listFn,
	}, defaultInvestigationService())

	req := httptest.NewRequest(stdhttp.MethodGet, "/events/2eb0c8d2-4f1a-4f2b-aeb7-4210f3f1b3bd", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != stdhttp.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, stdhttp.StatusNotFound)
	}
}

func TestCreateInvestigationUsesCreateInput(t *testing.T) {
	t.Parallel()

	var captured appinvestigations.CreateInput
	handler := NewRouter(defaultEventService(), stubInvestigationService{
		createFn: func(_ context.Context, input appinvestigations.CreateInput) (investigations.Investigation, error) {
			captured = input
			return investigations.Investigation{ID: "investigation-1"}, nil
		},
		getFn:        defaultInvestigationService().getFn,
		listFn:       defaultInvestigationService().listFn,
		updateFn:     defaultInvestigationService().updateFn,
		listEventsFn: defaultInvestigationService().listEventsFn,
	})

	req := httptest.NewRequest(stdhttp.MethodPost, "/investigations", bytes.NewBufferString(`{
		"title":"Billing anomaly",
		"status":"open",
		"trigger":"anomaly",
		"service":"billing-api",
		"environment":"production",
		"started_at":"2026-03-16T10:00:00Z",
		"time_window_from":"2026-03-16T09:45:00Z",
		"time_window_to":"2026-03-16T10:30:00Z"
	}`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != stdhttp.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Code, stdhttp.StatusCreated)
	}
	if captured.Title != "Billing anomaly" {
		t.Fatalf("captured.Title = %q, want %q", captured.Title, "Billing anomaly")
	}
}

func TestPatchInvestigationValidationErrorReturnsBadRequest(t *testing.T) {
	t.Parallel()

	handler := NewRouter(defaultEventService(), stubInvestigationService{
		createFn: defaultInvestigationService().createFn,
		getFn:    defaultInvestigationService().getFn,
		listFn:   defaultInvestigationService().listFn,
		updateFn: func(context.Context, string, appinvestigations.UpdateInput) (investigations.Investigation, error) {
			return investigations.Investigation{}, appinvestigations.ValidationError{Message: "summary must be less than or equal to 2000 characters"}
		},
		listEventsFn: defaultInvestigationService().listEventsFn,
	})

	req := httptest.NewRequest(stdhttp.MethodPatch, "/investigations/5d8a1e4d-3086-4618-94a0-5c66eb56f945", bytes.NewBufferString(`{"summary":"`+strings.Repeat("x", maxInvestigationSummaryLen+1)+`"}`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != stdhttp.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, stdhttp.StatusBadRequest)
	}
}

func TestPatchInvestigationCanClearNullableFields(t *testing.T) {
	t.Parallel()

	handler := NewRouter(defaultEventService(), stubInvestigationService{
		createFn: defaultInvestigationService().createFn,
		getFn:    defaultInvestigationService().getFn,
		listFn:   defaultInvestigationService().listFn,
		updateFn: func(_ context.Context, _ string, input appinvestigations.UpdateInput) (investigations.Investigation, error) {
			if !input.SummarySet || input.Summary != nil {
				t.Fatalf("Summary update = %#v, want explicit clear", input.Summary)
			}
			if !input.EndedAtSet || input.EndedAt != nil {
				t.Fatalf("EndedAt update = %#v, want explicit clear", input.EndedAt)
			}
			return investigations.Investigation{ID: "investigation-1"}, nil
		},
		listEventsFn: defaultInvestigationService().listEventsFn,
	})

	req := httptest.NewRequest(stdhttp.MethodPatch, "/investigations/5d8a1e4d-3086-4618-94a0-5c66eb56f945", bytes.NewBufferString(`{"summary":null,"ended_at":null}`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != stdhttp.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, stdhttp.StatusOK)
	}
}

func TestListInvestigationEventsDelegatesToService(t *testing.T) {
	t.Parallel()

	var captured events.EventFilter
	handler := NewRouter(defaultEventService(), stubInvestigationService{
		createFn: defaultInvestigationService().createFn,
		getFn:    defaultInvestigationService().getFn,
		listFn:   defaultInvestigationService().listFn,
		updateFn: defaultInvestigationService().updateFn,
		listEventsFn: func(_ context.Context, _ string, filter events.EventFilter) ([]events.Event, investigations.Investigation, error) {
			captured = filter
			return []events.Event{{ID: "event-1", Timestamp: time.Now().UTC()}}, investigations.Investigation{ID: "investigation-1"}, nil
		},
	})

	req := httptest.NewRequest(stdhttp.MethodGet, "/investigations/5d8a1e4d-3086-4618-94a0-5c66eb56f945/events?limit=10&type=alert", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != stdhttp.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, stdhttp.StatusOK)
	}
	if captured.Type == nil || *captured.Type != events.EventTypeAlert {
		t.Fatalf("Type = %#v, want alert", captured.Type)
	}
}

func TestInvestigationAdviceBuildsContextAndDelegatesToAdviser(t *testing.T) {
	t.Parallel()

	var captured appadviser.ChatRequest
	handler := NewRouter(
		defaultEventService(),
		stubInvestigationService{
			createFn: defaultInvestigationService().createFn,
			getFn:    defaultInvestigationService().getFn,
			listFn:   defaultInvestigationService().listFn,
			updateFn: defaultInvestigationService().updateFn,
			buildCtxFn: func(_ context.Context, id string) (analysis.Context, error) {
				return analysis.Context{
					Investigation: investigations.Investigation{ID: id, Service: "billing-api"},
				}, nil
			},
			listEventsFn: defaultInvestigationService().listEventsFn,
		},
		stubAdviserService{
			respondFn: func(_ context.Context, request appadviser.ChatRequest) (appadviser.ChatResponse, error) {
				captured = request
				return appadviser.ChatResponse{
					Status:  appadviser.ResponseStatusReady,
					Summary: "Leading hypothesis: deployment regression.",
				}, nil
			},
		},
	)

	req := httptest.NewRequest(stdhttp.MethodPost, "/investigations/5d8a1e4d-3086-4618-94a0-5c66eb56f945/advice", bytes.NewBufferString(`{"user_message":"What should I inspect first?"}`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != stdhttp.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, stdhttp.StatusOK)
	}
	if captured.InvestigationID != "5d8a1e4d-3086-4618-94a0-5c66eb56f945" {
		t.Fatalf("InvestigationID = %q", captured.InvestigationID)
	}
	if captured.UserMessage != "What should I inspect first?" {
		t.Fatalf("UserMessage = %q", captured.UserMessage)
	}
	if captured.Context.Investigation.Service != "billing-api" {
		t.Fatalf("Context.Investigation.Service = %q", captured.Context.Investigation.Service)
	}
}
