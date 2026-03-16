package adviser

import (
	"context"
	"testing"
)

func TestStubServiceRespondBuildsStructuredDeterministicResponse(t *testing.T) {
	t.Parallel()

	service := NewStubService()
	response, err := service.Respond(context.Background(), adviserFixtureRequest())
	if err != nil {
		t.Fatalf("Respond() error = %v", err)
	}

	if response.Status != ResponseStatusReady {
		t.Fatalf("Status = %q, want %q", response.Status, ResponseStatusReady)
	}
	if response.Confidence != 0.94 {
		t.Fatalf("Confidence = %f, want %f", response.Confidence, 0.94)
	}
	if len(response.Hypotheses) != 2 {
		t.Fatalf("len(Hypotheses) = %d, want %d", len(response.Hypotheses), 2)
	}
	if response.Hypotheses[0].ID != "deployment_regression" {
		t.Fatalf("Hypotheses[0].ID = %q, want %q", response.Hypotheses[0].ID, "deployment_regression")
	}
	if len(response.RecommendedActions) == 0 {
		t.Fatal("RecommendedActions is empty")
	}
	if response.RecommendedActions[0].ID != "inspect-candidate-deployment" {
		t.Fatalf("RecommendedActions[0].ID = %q, want %q", response.RecommendedActions[0].ID, "inspect-candidate-deployment")
	}
	if response.RecommendedActions[0].Target != "deploy-42" {
		t.Fatalf("RecommendedActions[0].Target = %q, want %q", response.RecommendedActions[0].Target, "deploy-42")
	}
	if len(response.CitedEventIDs) == 0 {
		t.Fatal("CitedEventIDs is empty")
	}
	if response.Summary == "" {
		t.Fatal("Summary is empty")
	}
}

func TestStubServiceRespondFallsBackToNeedsMoreEvidence(t *testing.T) {
	t.Parallel()

	service := NewStubService()

	response, err := service.Respond(context.Background(), ChatRequest{
		InvestigationID: "investigation-1",
		UserMessage:     "What is happening?",
	})
	if err != nil {
		t.Fatalf("Respond() error = %v", err)
	}

	if response.Status != ResponseStatusBlocked {
		t.Fatalf("Status = %q, want %q", response.Status, ResponseStatusBlocked)
	}
	if len(response.Hypotheses) != 0 {
		t.Fatalf("len(Hypotheses) = %d, want %d", len(response.Hypotheses), 0)
	}
	if len(response.RecommendedActions) != 1 || response.RecommendedActions[0].ID != "collect-more-evidence" {
		t.Fatalf("RecommendedActions = %#v, want collect-more-evidence", response.RecommendedActions)
	}
	if len(response.EvidenceGaps) == 0 {
		t.Fatal("EvidenceGaps is empty")
	}
}

func TestStubServiceRespondValidatesRequiredFields(t *testing.T) {
	t.Parallel()

	service := NewStubService()

	_, err := service.Respond(context.Background(), ChatRequest{
		UserMessage: "What is happening?",
	})
	if err == nil {
		t.Fatal("expected investigation_id validation error")
	}

	_, err = service.Respond(context.Background(), ChatRequest{
		InvestigationID: "investigation-1",
	})
	if err == nil {
		t.Fatal("expected user_message validation error")
	}
}
