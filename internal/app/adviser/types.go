package adviser

import "github.com/BerkAkipek/incident-investigator/internal/app/analysis"

type MessageRole string

const (
	MessageRoleSystem    MessageRole = "system"
	MessageRoleUser      MessageRole = "user"
	MessageRoleAssistant MessageRole = "assistant"
)

type ResponseStatus string

const (
	ResponseStatusReady             ResponseStatus = "ready"
	ResponseStatusNeedsMoreEvidence ResponseStatus = "needs_more_evidence"
	ResponseStatusBlocked           ResponseStatus = "blocked"
)

type HypothesisCategory string

const (
	HypothesisCategoryDeployment HypothesisCategory = "deployment"
	HypothesisCategoryInfra      HypothesisCategory = "infra"
	HypothesisCategoryRestart    HypothesisCategory = "restart"
	HypothesisCategoryErrors     HypothesisCategory = "errors"
	HypothesisCategoryTests      HypothesisCategory = "tests"
	HypothesisCategoryAlerting   HypothesisCategory = "alerting"
	HypothesisCategoryAnomaly    HypothesisCategory = "anomaly"
	HypothesisCategoryUnknown    HypothesisCategory = "unknown"
)

type ActionPriority string

const (
	ActionPriorityCritical ActionPriority = "critical"
	ActionPriorityHigh     ActionPriority = "high"
	ActionPriorityMedium   ActionPriority = "medium"
	ActionPriorityLow      ActionPriority = "low"
)

type GapSeverity string

const (
	GapSeverityHigh   GapSeverity = "high"
	GapSeverityMedium GapSeverity = "medium"
	GapSeverityLow    GapSeverity = "low"
)

type ChatRequest struct {
	InvestigationID      string                `json:"investigation_id"`
	UserMessage          string                `json:"user_message"`
	Context              analysis.Context      `json:"context"`
	HypothesisCandidates []HypothesisCandidate `json:"hypothesis_candidates"`
	RecentMessages       []ChatMessage         `json:"recent_messages"`
}

type ChatMessage struct {
	ID      string      `json:"id"`
	Role    MessageRole `json:"role"`
	Content string      `json:"content"`
}

type ChatResponse struct {
	Status             ResponseStatus      `json:"status"`
	Summary            string              `json:"summary"`
	Confidence         float64             `json:"confidence"`
	Hypotheses         []Hypothesis        `json:"hypotheses"`
	RecommendedActions []RecommendedAction `json:"recommended_actions"`
	EvidenceGaps       []EvidenceGap       `json:"evidence_gaps"`
	CitedEventIDs      []string            `json:"cited_event_ids"`
}

type HypothesisCandidate struct {
	ID                 string             `json:"id"`
	Kind               string             `json:"kind"`
	Title              string             `json:"title"`
	Confidence         float64            `json:"confidence"`
	Category           HypothesisCategory `json:"category"`
	Why                string             `json:"why"`
	SupportingSignals  []string           `json:"supporting_signals"`
	SupportingEventIDs []string           `json:"supporting_event_ids"`
}

type Hypothesis struct {
	ID                 string             `json:"id"`
	Title              string             `json:"title"`
	Confidence         float64            `json:"confidence"`
	Category           HypothesisCategory `json:"category"`
	Rationale          string             `json:"rationale"`
	SupportingSignals  []string           `json:"supporting_signals"`
	SupportingEventIDs []string           `json:"supporting_event_ids"`
}

type RecommendedAction struct {
	ID         string         `json:"id"`
	Priority   ActionPriority `json:"priority"`
	Action     string         `json:"action"`
	Reason     string         `json:"reason"`
	Target     string         `json:"target,omitempty"`
	RelatedIDs []string       `json:"related_ids,omitempty"`
}

type EvidenceGap struct {
	ID       string      `json:"id"`
	Title    string      `json:"title"`
	Why      string      `json:"why"`
	Severity GapSeverity `json:"severity"`
}
