package adviser

import (
	"fmt"

	"github.com/BerkAkipek/incident-investigator/internal/app/analysis"
)

func ValidateChatResponse(response ChatResponse, request ChatRequest) error {
	if !validResponseStatus(response.Status) {
		return fmt.Errorf("status must be one of: %s, %s, %s", ResponseStatusReady, ResponseStatusNeedsMoreEvidence, ResponseStatusBlocked)
	}
	if response.Summary == "" {
		return fmt.Errorf("summary is required")
	}
	if response.Confidence < 0 || response.Confidence > 1 {
		return fmt.Errorf("confidence must be between 0 and 1")
	}
	if len(response.Hypotheses) > maxHypotheses {
		return fmt.Errorf("hypotheses must contain at most %d items", maxHypotheses)
	}
	if len(response.RecommendedActions) > 3 {
		return fmt.Errorf("recommended_actions must contain at most 3 items")
	}

	validEventIDs := validEventIDsFromContext(request.Context)
	for _, hypothesis := range response.Hypotheses {
		if hypothesis.ID == "" {
			return fmt.Errorf("hypothesis id is required")
		}
		if hypothesis.Title == "" {
			return fmt.Errorf("hypothesis title is required")
		}
		if hypothesis.Confidence < 0 || hypothesis.Confidence > 1 {
			return fmt.Errorf("hypothesis confidence must be between 0 and 1")
		}
		if !validHypothesisCategory(hypothesis.Category) {
			return fmt.Errorf("hypothesis category is invalid")
		}
		for _, id := range hypothesis.SupportingEventIDs {
			if _, ok := validEventIDs[id]; !ok {
				return fmt.Errorf("hypothesis cites unknown event id %q", id)
			}
		}
	}

	for _, action := range response.RecommendedActions {
		if action.ID == "" {
			return fmt.Errorf("recommended action id is required")
		}
		if action.Action == "" {
			return fmt.Errorf("recommended action action is required")
		}
		if !validActionPriority(action.Priority) {
			return fmt.Errorf("recommended action priority is invalid")
		}
		for _, id := range action.RelatedIDs {
			if _, ok := validEventIDs[id]; !ok {
				return fmt.Errorf("recommended action cites unknown event id %q", id)
			}
		}
	}

	for _, gap := range response.EvidenceGaps {
		if gap.ID == "" {
			return fmt.Errorf("evidence gap id is required")
		}
		if gap.Title == "" {
			return fmt.Errorf("evidence gap title is required")
		}
		if !validGapSeverity(gap.Severity) {
			return fmt.Errorf("evidence gap severity is invalid")
		}
	}

	for _, id := range response.CitedEventIDs {
		if _, ok := validEventIDs[id]; !ok {
			return fmt.Errorf("response cites unknown event id %q", id)
		}
	}

	return nil
}

func validEventIDsFromContext(ctx analysis.Context) map[string]struct{} {
	values := make(map[string]struct{}, len(ctx.Events)+2)
	for _, event := range ctx.Events {
		if event.ID == "" {
			continue
		}
		values[event.ID] = struct{}{}
	}
	if ctx.TriggerEvent != nil && ctx.TriggerEvent.ID != "" {
		values[ctx.TriggerEvent.ID] = struct{}{}
	}
	return values
}

func validResponseStatus(value ResponseStatus) bool {
	switch value {
	case ResponseStatusReady, ResponseStatusNeedsMoreEvidence, ResponseStatusBlocked:
		return true
	default:
		return false
	}
}

func validHypothesisCategory(value HypothesisCategory) bool {
	switch value {
	case HypothesisCategoryDeployment, HypothesisCategoryInfra, HypothesisCategoryRestart, HypothesisCategoryErrors, HypothesisCategoryTests, HypothesisCategoryAlerting, HypothesisCategoryAnomaly, HypothesisCategoryUnknown:
		return true
	default:
		return false
	}
}

func validActionPriority(value ActionPriority) bool {
	switch value {
	case ActionPriorityCritical, ActionPriorityHigh, ActionPriorityMedium, ActionPriorityLow:
		return true
	default:
		return false
	}
}

func validGapSeverity(value GapSeverity) bool {
	switch value {
	case GapSeverityHigh, GapSeverityMedium, GapSeverityLow:
		return true
	default:
		return false
	}
}
