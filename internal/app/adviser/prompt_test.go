package adviser

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/BerkAkipek/incident-investigator/internal/app/analysis"
)

func TestBuildPromptUsesFixedSystemPrompt(t *testing.T) {
	t.Parallel()

	prompt, err := BuildPrompt(PromptInput{
		Request: ChatRequest{
			InvestigationID: "investigation-1",
			UserMessage:     "What changed after the deployment?",
		},
	})
	if err != nil {
		t.Fatalf("BuildPrompt() error = %v", err)
	}

	if prompt.System != SystemPrompt {
		t.Fatalf("System prompt mismatch")
	}
	if !strings.Contains(prompt.System, "Return valid JSON only.") {
		t.Fatal("system prompt missing JSON-only rule")
	}
}

func TestBuildPromptBuildsIncidentScopedPayload(t *testing.T) {
	t.Parallel()

	prompt, err := BuildPrompt(PromptInput{
		Request: adviserFixtureRequest(),
	})
	if err != nil {
		t.Fatalf("BuildPrompt() error = %v", err)
	}

	var payload map[string]any
	if err := json.Unmarshal([]byte(prompt.User), &payload); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if payload["investigation_id"] != "investigation-1" {
		t.Fatalf("investigation_id = %#v, want %q", payload["investigation_id"], "investigation-1")
	}
	if payload["user_message"] != "What should I inspect first?" {
		t.Fatalf("user_message = %#v", payload["user_message"])
	}
	if _, ok := payload["context"]; !ok {
		t.Fatal("context missing")
	}
	allowedEventIDs, ok := payload["allowed_event_ids"].([]any)
	if !ok {
		t.Fatal("allowed_event_ids missing")
	}
	foundEventID := false
	for _, value := range allowedEventIDs {
		if id, ok := value.(string); ok && id == "event-1" {
			foundEventID = true
			break
		}
	}
	if !foundEventID {
		t.Fatalf("allowed_event_ids = %#v, want event-1", allowedEventIDs)
	}
	if _, ok := payload["hypothesis_candidates"]; !ok {
		t.Fatal("hypothesis_candidates missing")
	}
	if _, ok := payload["recent_messages"]; !ok {
		t.Fatal("recent_messages missing")
	}
	if _, ok := payload["response_schema"]; !ok {
		t.Fatal("response_schema missing")
	}
}

func TestBuildPromptAutoBuildsHypothesesWhenMissing(t *testing.T) {
	t.Parallel()

	prompt, err := BuildPrompt(PromptInput{
		Request: ChatRequest{
			InvestigationID: "investigation-1",
			UserMessage:     "What is happening?",
			Context: analysis.Context{
				Summary: analysis.Summary{
					CandidateDeployment: &analysis.TimelineEntry{EventID: "deploy-event"},
				},
				Signals: []analysis.Signal{
					{Module: "deployment_correlation", Kind: "nearby_deployment", Confidence: 0.9, RelatedEventIDs: []string{"deploy-event"}},
					{Module: "deployment_correlation", Kind: "deployment_linked", Confidence: 0.8, RelatedEventIDs: []string{"deploy-event"}},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("BuildPrompt() error = %v", err)
	}

	var payload struct {
		HypothesisCandidates []HypothesisCandidate `json:"hypothesis_candidates"`
	}
	if err := json.Unmarshal([]byte(prompt.User), &payload); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if len(payload.HypothesisCandidates) == 0 {
		t.Fatal("hypothesis_candidates should be auto-populated")
	}
}

func TestBuildPromptValidatesRequiredFields(t *testing.T) {
	t.Parallel()

	_, err := BuildPrompt(PromptInput{
		Request: ChatRequest{UserMessage: "What is happening?"},
	})
	if err == nil {
		t.Fatal("expected investigation_id validation error")
	}

	_, err = BuildPrompt(PromptInput{
		Request: ChatRequest{InvestigationID: "investigation-1"},
	})
	if err == nil {
		t.Fatal("expected user_message validation error")
	}
}
