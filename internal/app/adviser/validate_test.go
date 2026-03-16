package adviser

import (
	"testing"

	"github.com/BerkAkipek/incident-investigator/internal/app/analysis"
	"github.com/BerkAkipek/incident-investigator/internal/events"
	"github.com/BerkAkipek/incident-investigator/internal/investigations"
)

func TestValidateChatResponseAcceptsGroundedResponse(t *testing.T) {
	t.Parallel()

	request := ChatRequest{
		InvestigationID: "investigation-1",
		UserMessage:     "What should I inspect first?",
		Context: analysis.Context{
			Investigation: investigations.Investigation{ID: "investigation-1"},
			Events:        []events.Event{{ID: "event-1"}},
		},
	}
	response := ChatResponse{
		Status:     ResponseStatusReady,
		Summary:    "Leading hypothesis: Application errors spiked during the incident window.",
		Confidence: 0.9,
		Hypotheses: []Hypothesis{{
			ID:                 "error_spike",
			Title:              "Application errors spiked during the incident window",
			Confidence:         0.9,
			Category:           HypothesisCategoryErrors,
			Rationale:          "Error evidence is strongest.",
			SupportingEventIDs: []string{"event-1"},
		}},
		RecommendedActions: []RecommendedAction{{
			ID:         "inspect-primary-evidence",
			Priority:   ActionPriorityHigh,
			Action:     "Inspect the highest-confidence evidence linked to the leading hypothesis.",
			Reason:     "The leading hypothesis has the strongest deterministic support in the current context.",
			RelatedIDs: []string{"event-1"},
		}},
		EvidenceGaps:  []EvidenceGap{},
		CitedEventIDs: []string{"event-1"},
	}

	if err := ValidateChatResponse(response, request); err != nil {
		t.Fatalf("ValidateChatResponse() error = %v", err)
	}
}

func TestValidateChatResponseRejectsUnknownCitedEventID(t *testing.T) {
	t.Parallel()

	request := ChatRequest{
		InvestigationID: "investigation-1",
		UserMessage:     "What should I inspect first?",
		Context: analysis.Context{
			Events: []events.Event{{ID: "event-1"}},
		},
	}
	response := ChatResponse{
		Status:       ResponseStatusReady,
		Summary:      "Summary",
		Confidence:   0.9,
		Hypotheses:   []Hypothesis{},
		EvidenceGaps: []EvidenceGap{},
		CitedEventIDs: []string{
			"missing-event",
		},
	}

	if err := ValidateChatResponse(response, request); err == nil {
		t.Fatal("expected validation error for unknown cited event id")
	}
}

func TestValidateChatResponseRejectsTooManyHypotheses(t *testing.T) {
	t.Parallel()

	request := ChatRequest{
		InvestigationID: "investigation-1",
		UserMessage:     "What should I inspect first?",
		Context: analysis.Context{
			Events: []events.Event{{ID: "event-1"}},
		},
	}
	response := ChatResponse{
		Status:     ResponseStatusReady,
		Summary:    "Summary",
		Confidence: 0.9,
		Hypotheses: []Hypothesis{
			{ID: "1", Title: "1", Confidence: 0.5, Category: HypothesisCategoryErrors},
			{ID: "2", Title: "2", Confidence: 0.5, Category: HypothesisCategoryErrors},
			{ID: "3", Title: "3", Confidence: 0.5, Category: HypothesisCategoryErrors},
			{ID: "4", Title: "4", Confidence: 0.5, Category: HypothesisCategoryErrors},
		},
	}

	if err := ValidateChatResponse(response, request); err == nil {
		t.Fatal("expected validation error for too many hypotheses")
	}
}
