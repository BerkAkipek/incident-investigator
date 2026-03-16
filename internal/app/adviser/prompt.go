package adviser

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/BerkAkipek/incident-investigator/internal/app/analysis"
)

const SystemPrompt = `You are an incident adviser.
Your tone is serious, restrained, factual, and operational.
Do not use emotional language, encouragement, filler, or conversational softening.
Do not invent facts outside the supplied incident context.
Use the deterministic hypotheses as the starting point for reasoning.
Prefer short declarative sentences.
Return valid JSON only.
Do not include markdown.
Do not include commentary outside the schema.
Do not cite event IDs that are not present in the provided context.
If evidence is insufficient, say so explicitly.
Do not output more than 3 hypotheses.
Do not output more than 3 recommended actions.
Recommended actions must be concrete and operational.`

type Prompt struct {
	System string `json:"system"`
	User   string `json:"user"`
}

type PromptInput struct {
	Request ChatRequest
}

type promptPayload struct {
	InvestigationID      string                `json:"investigation_id"`
	UserMessage          string                `json:"user_message"`
	Context              promptContext         `json:"context"`
	AllowedEventIDs      []string              `json:"allowed_event_ids"`
	HypothesisCandidates []HypothesisCandidate `json:"hypothesis_candidates"`
	RecentMessages       []ChatMessage         `json:"recent_messages"`
	ResponseSchema       responseSchema        `json:"response_schema"`
}

type promptContext struct {
	Investigation investigationSummary `json:"investigation"`
	Summary       promptSummary        `json:"summary"`
	Correlation   promptCorrelation    `json:"correlation"`
	Deployment    promptDeployment     `json:"deployment"`
	Timeline      []promptTimelineItem `json:"timeline"`
}

type investigationSummary struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Status      string `json:"status"`
	Trigger     string `json:"trigger"`
	Service     string `json:"service"`
	Environment string `json:"environment"`
}

type promptSummary struct {
	TotalEvents               int      `json:"total_events"`
	HighestSeverity           string   `json:"highest_severity,omitempty"`
	StrongestSignalCategories []string `json:"strongest_signal_categories"`
	CandidateDeploymentEvent  string   `json:"candidate_deployment_event_id,omitempty"`
}

type promptCorrelation struct {
	Alerts    int  `json:"alerts"`
	Restarts  int  `json:"restarts"`
	Tests     int  `json:"tests"`
	Logs      int  `json:"logs"`
	Metrics   int  `json:"metrics"`
	Anomalies int  `json:"anomalies"`
	HasALink  bool `json:"has_alert_log_link"`
}

type promptDeployment struct {
	NearbyEventID    string `json:"nearby_event_id,omitempty"`
	NearbyEventCount int    `json:"nearby_event_count"`
	AnomaliesBefore  int    `json:"anomalies_before"`
	AnomaliesAfter   int    `json:"anomalies_after"`
	IntensityRose    bool   `json:"intensity_rose"`
}

type promptTimelineItem struct {
	EventID    string   `json:"event_id"`
	Timestamp  string   `json:"timestamp"`
	Source     string   `json:"source"`
	Type       string   `json:"type"`
	Severity   string   `json:"severity"`
	Message    string   `json:"message"`
	Importance string   `json:"importance"`
	RelatedIDs []string `json:"related_ids,omitempty"`
}

type responseSchema struct {
	StatusValues          []string `json:"status_values"`
	MaxHypotheses         int      `json:"max_hypotheses"`
	MaxRecommendedActions int      `json:"max_recommended_actions"`
}

func BuildPrompt(input PromptInput) (Prompt, error) {
	request := input.Request
	if strings.TrimSpace(request.InvestigationID) == "" {
		return Prompt{}, fmt.Errorf("investigation_id is required")
	}
	if strings.TrimSpace(request.UserMessage) == "" {
		return Prompt{}, fmt.Errorf("user_message is required")
	}

	candidates := request.HypothesisCandidates
	if len(candidates) == 0 {
		candidates = BuildHypothesisCandidates(request.Context)
	}

	payload := promptPayload{
		InvestigationID:      request.InvestigationID,
		UserMessage:          request.UserMessage,
		Context:              compactPromptContext(request),
		AllowedEventIDs:      allowedEventIDs(request.Context),
		HypothesisCandidates: candidates,
		RecentMessages:       recentMessages(request.RecentMessages, 6),
		ResponseSchema: responseSchema{
			StatusValues:          []string{string(ResponseStatusReady), string(ResponseStatusNeedsMoreEvidence), string(ResponseStatusBlocked)},
			MaxHypotheses:         3,
			MaxRecommendedActions: 3,
		},
	}

	user, err := json.Marshal(payload)
	if err != nil {
		return Prompt{}, fmt.Errorf("marshal prompt payload: %w", err)
	}

	return Prompt{
		System: SystemPrompt,
		User:   string(user),
	}, nil
}

func compactPromptContext(request ChatRequest) promptContext {
	ctx := request.Context

	highestSeverity := ""
	if ctx.Summary.HighestSeverity != nil {
		highestSeverity = string(*ctx.Summary.HighestSeverity)
	}

	candidateDeploymentEvent := ""
	if ctx.Summary.CandidateDeployment != nil {
		candidateDeploymentEvent = ctx.Summary.CandidateDeployment.EventID
	}

	deployment := promptDeployment{
		NearbyEventCount: ctx.Deployment.NearbyEventCount,
		AnomaliesBefore:  ctx.Deployment.AnomaliesBefore,
		AnomaliesAfter:   ctx.Deployment.AnomaliesAfter,
		IntensityRose:    ctx.Deployment.IntensityRose,
	}
	if ctx.Deployment.Nearby != nil {
		deployment.NearbyEventID = ctx.Deployment.Nearby.EventID
	}

	return promptContext{
		Investigation: investigationSummary{
			ID:          ctx.Investigation.ID,
			Title:       ctx.Investigation.Title,
			Status:      string(ctx.Investigation.Status),
			Trigger:     string(ctx.Investigation.Trigger),
			Service:     ctx.Investigation.Service,
			Environment: ctx.Investigation.Environment,
		},
		Summary: promptSummary{
			TotalEvents:               ctx.Summary.TotalEvents,
			HighestSeverity:           highestSeverity,
			StrongestSignalCategories: ctx.Summary.StrongestSignalCategories,
			CandidateDeploymentEvent:  candidateDeploymentEvent,
		},
		Correlation: promptCorrelation{
			Alerts:    ctx.Correlation.Alerts,
			Restarts:  ctx.Correlation.Restarts,
			Tests:     ctx.Correlation.Tests,
			Logs:      ctx.Correlation.Logs,
			Metrics:   ctx.Correlation.Metrics,
			Anomalies: ctx.Correlation.Anomalies,
			HasALink:  ctx.Correlation.HasAlertLogLink,
		},
		Deployment: deployment,
		Timeline:   promptTimeline(ctx.Timeline, 12),
	}
}

func promptTimeline(timeline []analysis.TimelineEntry, limit int) []promptTimelineItem {
	if limit <= 0 || len(timeline) == 0 {
		return []promptTimelineItem{}
	}
	if len(timeline) > limit {
		timeline = timeline[:limit]
	}

	items := make([]promptTimelineItem, 0, len(timeline))
	for _, entry := range timeline {
		items = append(items, promptTimelineItem{
			EventID:    entry.EventID,
			Timestamp:  entry.Timestamp.Format("2006-01-02T15:04:05Z07:00"),
			Source:     entry.Source,
			Type:       string(entry.Type),
			Severity:   string(entry.Severity),
			Message:    entry.Message,
			Importance: entry.Importance.Level,
			RelatedIDs: relatedIDs(entry),
		})
	}
	return items
}

func relatedIDs(entry analysis.TimelineEntry) []string {
	values := make([]string, 0, 3)
	if entry.RelatedIDs.CorrelationID != nil {
		values = append(values, *entry.RelatedIDs.CorrelationID)
	}
	if entry.RelatedIDs.DeploymentID != nil {
		values = append(values, *entry.RelatedIDs.DeploymentID)
	}
	if entry.RelatedIDs.ParentEventID != nil {
		values = append(values, *entry.RelatedIDs.ParentEventID)
	}
	return dedupeStrings(values)
}

func recentMessages(messages []ChatMessage, limit int) []ChatMessage {
	if limit <= 0 || len(messages) == 0 {
		return []ChatMessage{}
	}
	if len(messages) > limit {
		messages = messages[len(messages)-limit:]
	}
	return append([]ChatMessage(nil), messages...)
}

func allowedEventIDs(ctx analysis.Context) []string {
	values := make([]string, 0, len(ctx.Events)+len(ctx.Timeline)+1)

	if ctx.TriggerEvent != nil && strings.TrimSpace(ctx.TriggerEvent.ID) != "" {
		values = append(values, ctx.TriggerEvent.ID)
	}
	for _, event := range ctx.Events {
		if strings.TrimSpace(event.ID) != "" {
			values = append(values, event.ID)
		}
	}
	for _, entry := range ctx.Timeline {
		if strings.TrimSpace(entry.EventID) != "" {
			values = append(values, entry.EventID)
		}
	}

	return dedupeStrings(values)
}
