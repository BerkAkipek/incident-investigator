package adviser

import (
	"context"
	"testing"
	"time"
)

type stubProvider struct {
	generateFn func(context.Context, Prompt) (string, error)
}

func (s stubProvider) Generate(ctx context.Context, prompt Prompt) (string, error) {
	return s.generateFn(ctx, prompt)
}

type recordingHooks struct {
	promptBuilt     bool
	successCalls    int
	errorCalls      int
	validationCalls int
	fallbackReasons []string
}

func (h *recordingHooks) OnPromptBuilt(Prompt) {
	h.promptBuilt = true
}

func (h *recordingHooks) OnProviderSuccess(time.Duration) {
	h.successCalls++
}

func (h *recordingHooks) OnProviderError(time.Duration, error) {
	h.errorCalls++
}

func (h *recordingHooks) OnValidationError(error) {
	h.validationCalls++
}

func (h *recordingHooks) OnFallback(reason string) {
	h.fallbackReasons = append(h.fallbackReasons, reason)
}

func TestModelServiceRespondUsesValidatedProviderOutput(t *testing.T) {
	t.Parallel()

	hooks := &recordingHooks{}
	service := NewModelService(stubProvider{
		generateFn: func(context.Context, Prompt) (string, error) {
			return `{
				"status":"ready",
				"summary":"Leading hypothesis: Recent deployment introduced the incident.",
				"confidence":0.91,
				"hypotheses":[{"id":"deployment_regression","title":"Recent deployment introduced the incident","confidence":0.91,"category":"deployment","rationale":"Deployment evidence is strongest.","supporting_signals":["nearby_deployment"],"supporting_event_ids":["event-1"]}],
				"recommended_actions":[{"id":"inspect-candidate-deployment","priority":"critical","action":"Inspect the candidate deployment and confirm rollout state.","reason":"Deployment evidence is strongest.","related_ids":["event-1"]}],
				"evidence_gaps":[],
				"cited_event_ids":["event-1"]
			}`, nil
		},
	}, NewStubService(), hooks)

	response, err := service.Respond(context.Background(), adviserFixtureRequest())
	if err != nil {
		t.Fatalf("Respond() error = %v", err)
	}
	if response.Status != ResponseStatusReady {
		t.Fatalf("Status = %q, want %q", response.Status, ResponseStatusReady)
	}
	if response.Summary != "Leading hypothesis: Recent deployment introduced the incident." {
		t.Fatalf("Summary = %q", response.Summary)
	}
	if !hooks.promptBuilt {
		t.Fatal("expected prompt hook to fire")
	}
	if hooks.successCalls != 1 {
		t.Fatalf("successCalls = %d, want %d", hooks.successCalls, 1)
	}
	if len(hooks.fallbackReasons) != 0 {
		t.Fatalf("fallbackReasons = %#v, want no fallback", hooks.fallbackReasons)
	}
}

func TestModelServiceRespondFallsBackOnProviderFailure(t *testing.T) {
	t.Parallel()

	hooks := &recordingHooks{}
	service := NewModelService(stubProvider{
		generateFn: func(context.Context, Prompt) (string, error) {
			return "", context.DeadlineExceeded
		},
	}, NewStubService(), hooks)

	response, err := service.Respond(context.Background(), adviserFixtureRequest())
	if err != nil {
		t.Fatalf("Respond() error = %v", err)
	}
	if response.Status != ResponseStatusReady {
		t.Fatalf("Status = %q, want deterministic fallback ready", response.Status)
	}
	if len(response.Hypotheses) == 0 {
		t.Fatal("fallback hypotheses are empty")
	}
	if hooks.errorCalls != 1 {
		t.Fatalf("errorCalls = %d, want %d", hooks.errorCalls, 1)
	}
	if len(hooks.fallbackReasons) != 1 || hooks.fallbackReasons[0] != "provider_error" {
		t.Fatalf("fallbackReasons = %#v, want provider_error", hooks.fallbackReasons)
	}
}

func TestModelServiceRespondFallsBackOnInvalidProviderPayload(t *testing.T) {
	t.Parallel()

	hooks := &recordingHooks{}
	service := NewModelService(stubProvider{
		generateFn: func(context.Context, Prompt) (string, error) {
			return `{"status":"ready","summary":"x","confidence":0.9,"hypotheses":[],"recommended_actions":[],"evidence_gaps":[],"cited_event_ids":["missing-event"]}`, nil
		},
	}, NewStubService(), hooks)

	response, err := service.Respond(context.Background(), adviserFixtureRequest())
	if err != nil {
		t.Fatalf("Respond() error = %v", err)
	}
	if response.Status != ResponseStatusReady {
		t.Fatalf("Status = %q, want deterministic fallback ready", response.Status)
	}
	if len(response.CitedEventIDs) == 0 {
		t.Fatal("fallback cited_event_ids are empty")
	}
	if hooks.validationCalls != 1 {
		t.Fatalf("validationCalls = %d, want %d", hooks.validationCalls, 1)
	}
	if len(hooks.fallbackReasons) != 1 || hooks.fallbackReasons[0] != "validation_error" {
		t.Fatalf("fallbackReasons = %#v, want validation_error", hooks.fallbackReasons)
	}
}
