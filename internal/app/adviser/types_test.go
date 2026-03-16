package adviser

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/BerkAkipek/incident-investigator/internal/app/analysis"
	"github.com/BerkAkipek/incident-investigator/internal/events"
	"github.com/BerkAkipek/incident-investigator/internal/investigations"
)

func TestChatRequestJSONShape(t *testing.T) {
	t.Parallel()

	request := ChatRequest{
		InvestigationID: "investigation-1",
		UserMessage:     "What changed after the deployment?",
		Context: analysis.Context{
			Investigation: investigations.Investigation{
				ID:          "investigation-1",
				Title:       "Billing fatal incident",
				Status:      investigations.StatusOpen,
				Trigger:     investigations.TriggerAlert,
				Service:     "billing-api",
				Environment: events.EnvironmentProduction,
			},
			Summary: analysis.Summary{
				TotalEvents: 2,
			},
		},
		HypothesisCandidates: []HypothesisCandidate{
			{
				ID:                 "deploy-regression",
				Kind:               "deployment_regression",
				Title:              "Recent deployment introduced the failure",
				Confidence:         0.91,
				Category:           HypothesisCategoryDeployment,
				Why:                "Fatal evidence followed a nearby deployment",
				SupportingSignals:  []string{"nearby_deployment", "post_deployment_anomaly_rise"},
				SupportingEventIDs: []string{"event-1", "event-2"},
			},
		},
		RecentMessages: []ChatMessage{
			{ID: "msg-1", Role: MessageRoleUser, Content: "What is happening?"},
			{ID: "msg-2", Role: MessageRoleAssistant, Content: "Fatal evidence followed the deployment."},
		},
	}

	data, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if decoded["investigation_id"] != "investigation-1" {
		t.Fatalf("investigation_id = %#v, want %q", decoded["investigation_id"], "investigation-1")
	}
	if decoded["user_message"] != "What changed after the deployment?" {
		t.Fatalf("user_message = %#v", decoded["user_message"])
	}
	if _, ok := decoded["context"]; !ok {
		t.Fatal("context field missing")
	}
	if _, ok := decoded["hypothesis_candidates"]; !ok {
		t.Fatal("hypothesis_candidates field missing")
	}
	if _, ok := decoded["recent_messages"]; !ok {
		t.Fatal("recent_messages field missing")
	}
}

func TestChatResponseJSONShape(t *testing.T) {
	t.Parallel()

	response := ChatResponse{
		Status:     ResponseStatusReady,
		Summary:    "Fatal application and restart evidence followed a nearby deployment.",
		Confidence: 0.87,
		Hypotheses: []Hypothesis{
			{
				ID:                 "deploy-regression",
				Title:              "Deployment regression",
				Confidence:         0.92,
				Category:           HypothesisCategoryDeployment,
				Rationale:          "Fatal and anomaly evidence increased after the deployment.",
				SupportingSignals:  []string{"nearby_deployment", "post_deployment_anomaly_rise"},
				SupportingEventIDs: []string{"deploy-1", "event-4"},
			},
		},
		RecommendedActions: []RecommendedAction{
			{
				ID:         "inspect-rollout",
				Priority:   ActionPriorityCritical,
				Action:     "Inspect the rollout status for deploy-42",
				Reason:     "Fatal evidence followed the candidate deployment.",
				Target:     "deploy-42",
				RelatedIDs: []string{"deploy-42", "event-4"},
			},
		},
		EvidenceGaps: []EvidenceGap{
			{
				ID:       "missing-pod-logs",
				Title:    "Missing post-rollout pod logs",
				Why:      "Restart evidence exists but pod-level failure logs are absent.",
				Severity: GapSeverityMedium,
			},
		},
		CitedEventIDs: []string{"deploy-1", "event-4"},
	}

	data, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if decoded["status"] != string(ResponseStatusReady) {
		t.Fatalf("status = %#v, want %q", decoded["status"], ResponseStatusReady)
	}
	if decoded["summary"] != response.Summary {
		t.Fatalf("summary = %#v, want %q", decoded["summary"], response.Summary)
	}
	if decoded["confidence"] != response.Confidence {
		t.Fatalf("confidence = %#v, want %v", decoded["confidence"], response.Confidence)
	}
	if _, ok := decoded["hypotheses"]; !ok {
		t.Fatal("hypotheses field missing")
	}
	if _, ok := decoded["recommended_actions"]; !ok {
		t.Fatal("recommended_actions field missing")
	}
	if _, ok := decoded["evidence_gaps"]; !ok {
		t.Fatal("evidence_gaps field missing")
	}
	if _, ok := decoded["cited_event_ids"]; !ok {
		t.Fatal("cited_event_ids field missing")
	}
}

func TestRecommendedActionOmitsEmptyOptionalFields(t *testing.T) {
	t.Parallel()

	action := RecommendedAction{
		ID:       "inspect-alerts",
		Priority: ActionPriorityHigh,
		Action:   "Inspect recent alerts",
		Reason:   "Alert clustering was detected.",
	}

	data, err := json.Marshal(action)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if _, ok := decoded["target"]; ok {
		t.Fatal("target should be omitted when empty")
	}
	if _, ok := decoded["related_ids"]; ok {
		t.Fatal("related_ids should be omitted when empty")
	}
}

func TestChatMessageRoleSerializesAsString(t *testing.T) {
	t.Parallel()

	message := ChatMessage{
		ID:      time.Now().UTC().Format(time.RFC3339Nano),
		Role:    MessageRoleAssistant,
		Content: "Rollback likely reduced fatal evidence.",
	}

	data, err := json.Marshal(message)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if decoded["role"] != string(MessageRoleAssistant) {
		t.Fatalf("role = %#v, want %q", decoded["role"], MessageRoleAssistant)
	}
}
