package adviser

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/BerkAkipek/incident-investigator/internal/app/analysis"
)

const maxHypotheses = 3

type Service interface {
	Respond(ctx context.Context, request ChatRequest) (ChatResponse, error)
}

type StubService struct{}

func NewStubService() *StubService {
	return &StubService{}
}

func (s *StubService) Respond(_ context.Context, request ChatRequest) (ChatResponse, error) {
	if strings.TrimSpace(request.InvestigationID) == "" {
		return ChatResponse{}, fmt.Errorf("investigation_id is required")
	}
	if strings.TrimSpace(request.UserMessage) == "" {
		return ChatResponse{}, fmt.Errorf("user_message is required")
	}

	candidates := request.HypothesisCandidates
	if len(candidates) == 0 {
		candidates = BuildHypothesisCandidates(request.Context)
	}

	hypotheses := buildHypotheses(candidates)
	compact := compactContext(request.Context)
	actions := buildRecommendedActions(compact, candidates)
	sortActions(actions)
	gaps := buildEvidenceGaps(compact, hypotheses)
	citedEventIDs := collectCitedEventIDs(hypotheses, actions)

	status := ResponseStatusReady
	if len(hypotheses) == 0 {
		status = ResponseStatusNeedsMoreEvidence
	}
	if len(hypotheses) == 0 && len(gaps) > 0 {
		status = ResponseStatusBlocked
	}

	return ChatResponse{
		Status:             status,
		Summary:            buildSummary(compact, hypotheses, actions),
		Confidence:         responseConfidence(hypotheses),
		Hypotheses:         hypotheses,
		RecommendedActions: actions,
		EvidenceGaps:       gaps,
		CitedEventIDs:      citedEventIDs,
	}, nil
}

type analysisContext struct {
	CandidateDeploymentTarget string
	Correlation               correlationSnapshot
	HighestSeverity           string
}

type correlationSnapshot struct {
	HasAlertLogLink bool
	Tests           int
	Restarts        int
}

func compactContext(ctx analysis.Context) analysisContext {
	target := ""
	if ctx.Summary.CandidateDeployment != nil {
		if ctx.Summary.CandidateDeployment.RelatedIDs.DeploymentID != nil {
			target = *ctx.Summary.CandidateDeployment.RelatedIDs.DeploymentID
		} else {
			target = ctx.Summary.CandidateDeployment.EventID
		}
	}

	highestSeverity := ""
	if ctx.Summary.HighestSeverity != nil {
		highestSeverity = string(*ctx.Summary.HighestSeverity)
	}

	return analysisContext{
		CandidateDeploymentTarget: target,
		Correlation: correlationSnapshot{
			HasAlertLogLink: ctx.Correlation.HasAlertLogLink,
			Tests:           ctx.Correlation.Tests,
			Restarts:        ctx.Correlation.Restarts,
		},
		HighestSeverity: highestSeverity,
	}
}

func buildHypotheses(candidates []HypothesisCandidate) []Hypothesis {
	if len(candidates) == 0 {
		return []Hypothesis{}
	}
	if len(candidates) > maxHypotheses {
		candidates = candidates[:maxHypotheses]
	}

	hypotheses := make([]Hypothesis, 0, len(candidates))
	for _, candidate := range candidates {
		hypotheses = append(hypotheses, Hypothesis{
			ID:                 candidate.ID,
			Title:              candidate.Title,
			Confidence:         candidate.Confidence,
			Category:           candidate.Category,
			Rationale:          candidate.Why,
			SupportingSignals:  candidate.SupportingSignals,
			SupportingEventIDs: candidate.SupportingEventIDs,
		})
	}
	return hypotheses
}

func buildRecommendedActions(ctx analysisContext, candidates []HypothesisCandidate) []RecommendedAction {
	if len(candidates) == 0 {
		return []RecommendedAction{{
			ID:       "collect-more-evidence",
			Priority: ActionPriorityHigh,
			Action:   "Collect additional incident evidence before drawing conclusions.",
			Reason:   "No deterministic hypothesis has sufficient support in the current investigation context.",
		}}
	}

	actions := make([]RecommendedAction, 0, 4)
	top := candidates[0]

	switch top.Category {
	case HypothesisCategoryDeployment:
		actions = append(actions, RecommendedAction{
			ID:         "inspect-candidate-deployment",
			Priority:   ActionPriorityCritical,
			Action:     "Inspect the candidate deployment and confirm rollout state.",
			Reason:     "Deployment-correlated evidence is the strongest current hypothesis.",
			Target:     ctx.CandidateDeploymentTarget,
			RelatedIDs: dedupeStrings(append([]string{}, top.SupportingEventIDs...)),
		})
	case HypothesisCategoryInfra, HypothesisCategoryRestart:
		actions = append(actions, RecommendedAction{
			ID:         "inspect-runtime-health",
			Priority:   ActionPriorityCritical,
			Action:     "Inspect pod, node, and restart health for the affected service.",
			Reason:     "Restart and fatal evidence indicate runtime instability.",
			RelatedIDs: dedupeStrings(append([]string{}, top.SupportingEventIDs...)),
		})
	case HypothesisCategoryTests:
		actions = append(actions, RecommendedAction{
			ID:         "inspect-failed-tests",
			Priority:   ActionPriorityHigh,
			Action:     "Inspect recent failed tests and compare them with the incident trigger window.",
			Reason:     "Test evidence preceded the incident and may indicate the failing change path.",
			RelatedIDs: dedupeStrings(append([]string{}, top.SupportingEventIDs...)),
		})
	default:
		actions = append(actions, RecommendedAction{
			ID:         "inspect-primary-evidence",
			Priority:   ActionPriorityHigh,
			Action:     "Inspect the highest-confidence evidence linked to the leading hypothesis.",
			Reason:     "The leading hypothesis has the strongest deterministic support in the current context.",
			RelatedIDs: dedupeStrings(append([]string{}, top.SupportingEventIDs...)),
		})
	}

	if ctx.Correlation.HasAlertLogLink {
		actions = append(actions, RecommendedAction{
			ID:       "compare-alerts-and-logs",
			Priority: ActionPriorityHigh,
			Action:   "Compare clustered alerts with application logs in the same time window.",
			Reason:   "Alert and application-log activity overlap in the current investigation.",
		})
	}
	if ctx.Correlation.Tests > 0 && len(actions) < 3 {
		actions = append(actions, RecommendedAction{
			ID:       "review-preincident-tests",
			Priority: ActionPriorityMedium,
			Action:   "Review test outcomes immediately before the incident trigger.",
			Reason:   "Pre-incident test evidence exists and may narrow the failing change path.",
		})
	}

	return actions
}

func buildEvidenceGaps(ctx analysisContext, hypotheses []Hypothesis) []EvidenceGap {
	gaps := make([]EvidenceGap, 0, 3)

	if len(hypotheses) == 0 {
		gaps = append(gaps, EvidenceGap{
			ID:       "missing-supported-hypothesis",
			Title:    "No supported deterministic hypothesis",
			Why:      "Current evidence is insufficient to produce a supported incident explanation.",
			Severity: GapSeverityHigh,
		})
	}
	if ctx.CandidateDeploymentTarget == "" {
		gaps = append(gaps, EvidenceGap{
			ID:       "missing-deployment-anchor",
			Title:    "Missing candidate deployment identifier",
			Why:      "Deployment-focused analysis is limited because no candidate deployment is linked in the current context.",
			Severity: GapSeverityMedium,
		})
	}
	if !ctx.Correlation.HasAlertLogLink {
		gaps = append(gaps, EvidenceGap{
			ID:       "missing-alert-log-link",
			Title:    "Limited alert-to-log correlation",
			Why:      "Current evidence does not strongly link clustered alerts with application log activity.",
			Severity: GapSeverityLow,
		})
	}

	return gaps
}

func buildSummary(ctx analysisContext, hypotheses []Hypothesis, actions []RecommendedAction) string {
	if len(hypotheses) == 0 {
		return "Deterministic analysis cannot produce a supported incident hypothesis from the current evidence."
	}

	summary := "Leading hypothesis: " + hypotheses[0].Title + "."
	if ctx.HighestSeverity != "" {
		summary += " Highest severity observed: " + ctx.HighestSeverity + "."
	}
	if len(actions) > 0 {
		summary += " Primary action: " + actions[0].Action
	}
	return summary
}

func responseConfidence(hypotheses []Hypothesis) float64 {
	if len(hypotheses) == 0 {
		return 0
	}
	return hypotheses[0].Confidence
}

func collectCitedEventIDs(hypotheses []Hypothesis, actions []RecommendedAction) []string {
	values := make([]string, 0, 8)
	for _, hypothesis := range hypotheses {
		values = append(values, hypothesis.SupportingEventIDs...)
	}
	for _, action := range actions {
		values = append(values, action.RelatedIDs...)
	}
	return dedupeStrings(values)
}

func sortActions(actions []RecommendedAction) {
	sort.Slice(actions, func(i, j int) bool {
		if actions[i].Priority == actions[j].Priority {
			return actions[i].ID < actions[j].ID
		}
		return actionPriorityWeight(actions[i].Priority) > actionPriorityWeight(actions[j].Priority)
	})
}

func actionPriorityWeight(priority ActionPriority) int {
	switch priority {
	case ActionPriorityCritical:
		return 4
	case ActionPriorityHigh:
		return 3
	case ActionPriorityMedium:
		return 2
	case ActionPriorityLow:
		return 1
	default:
		return 0
	}
}
