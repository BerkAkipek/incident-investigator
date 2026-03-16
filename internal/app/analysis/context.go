package analysis

import (
	"sort"
	"time"

	"github.com/BerkAkipek/incident-investigator/internal/events"
	"github.com/BerkAkipek/incident-investigator/internal/investigations"
)

type Context struct {
	Investigation investigations.Investigation `json:"investigation"`
	TriggerEvent  *events.Event                `json:"trigger_event,omitempty"`
	Events        []events.Event               `json:"events"`
	FirstEvent    *TimelineEntry               `json:"first_event,omitempty"`
	Summary       Summary                      `json:"summary"`
	Correlation   CorrelationSummary           `json:"correlation"`
	Deployment    DeploymentInsight            `json:"deployment"`
	Timeline      []TimelineEntry              `json:"timeline"`
	Signals       []Signal                     `json:"signals"`
}

type Summary struct {
	TotalEvents               int                      `json:"total_events"`
	CountsBySeverity          map[events.Severity]int  `json:"counts_by_severity"`
	CountsByType              map[events.EventType]int `json:"counts_by_type"`
	HighestSeverity           *events.Severity         `json:"highest_severity,omitempty"`
	FirstEventAt              *time.Time               `json:"first_event_at,omitempty"`
	LastEventAt               *time.Time               `json:"last_event_at,omitempty"`
	CandidateDeployment       *TimelineEntry           `json:"candidate_deployment,omitempty"`
	StrongestSignalCategories []string                 `json:"strongest_signal_categories"`
}

type TimelineEntry struct {
	EventID     string           `json:"event_id"`
	Timestamp   time.Time        `json:"timestamp"`
	Source      string           `json:"source"`
	Type        events.EventType `json:"type"`
	Severity    events.Severity  `json:"severity"`
	Message     string           `json:"message"`
	Importance  Importance       `json:"importance"`
	RelatedIDs  RelatedIDs       `json:"related_ids"`
	Service     string           `json:"service"`
	Environment string           `json:"environment"`
}

type Importance struct {
	Score int    `json:"score"`
	Level string `json:"level"`
}

type RelatedIDs struct {
	CorrelationID *string `json:"correlation_id,omitempty"`
	DeploymentID  *string `json:"deployment_id,omitempty"`
	ParentEventID *string `json:"parent_event_id,omitempty"`
}

type CorrelationSummary struct {
	Alerts          int  `json:"alerts"`
	Restarts        int  `json:"restarts"`
	Tests           int  `json:"tests"`
	Logs            int  `json:"logs"`
	Metrics         int  `json:"metrics"`
	Anomalies       int  `json:"anomalies"`
	HasAlertLogLink bool `json:"has_alert_log_link"`
	HasRestartLink  bool `json:"has_restart_link"`
	HasTestLink     bool `json:"has_test_link"`
}

type DeploymentInsight struct {
	Nearby           *TimelineEntry `json:"nearby,omitempty"`
	NearbyEventCount int            `json:"nearby_event_count"`
	AnomaliesBefore  int            `json:"anomalies_before"`
	AnomaliesAfter   int            `json:"anomalies_after"`
	IntensityRose    bool           `json:"intensity_rose"`
}

func BuildContext(investigation investigations.Investigation, triggerEvent *events.Event, proof []events.Event) Context {
	timeline := BuildTimeline(proof)
	firstEvent := firstTimelineEntry(timeline)
	correlation := BuildCorrelationSummary(proof)
	deployment := AnalyzeDeployment(proof, triggerEvent)
	signals := BuildSignals(investigation, triggerEvent, proof, correlation, deployment)
	summary := BuildSummary(proof)
	summary.CandidateDeployment = deployment.Nearby
	summary.StrongestSignalCategories = strongestSignalCategories(signals, 3)

	return Context{
		Investigation: investigation,
		TriggerEvent:  triggerEvent,
		Events:        proof,
		FirstEvent:    firstEvent,
		Summary:       summary,
		Correlation:   correlation,
		Deployment:    deployment,
		Timeline:      timeline,
		Signals:       signals,
	}
}

func BuildSummary(proof []events.Event) Summary {
	summary := Summary{
		TotalEvents:      len(proof),
		CountsBySeverity: make(map[events.Severity]int),
		CountsByType:     make(map[events.EventType]int),
	}

	var highestSeverity *events.Severity
	for i := range proof {
		event := proof[i]
		summary.CountsBySeverity[event.Severity]++
		summary.CountsByType[event.Type]++

		if highestSeverity == nil || severityWeight(event.Severity) > severityWeight(*highestSeverity) {
			severity := event.Severity
			highestSeverity = &severity
		}

		if summary.FirstEventAt == nil || event.Timestamp.Before(*summary.FirstEventAt) {
			ts := event.Timestamp
			summary.FirstEventAt = &ts
		}
		if summary.LastEventAt == nil || event.Timestamp.After(*summary.LastEventAt) {
			ts := event.Timestamp
			summary.LastEventAt = &ts
		}
	}

	summary.HighestSeverity = highestSeverity
	summary.StrongestSignalCategories = []string{}

	return summary
}

func BuildTimeline(proof []events.Event) []TimelineEntry {
	result := make([]TimelineEntry, 0, len(proof))
	for _, event := range proof {
		result = append(result, TimelineEntry{
			EventID:    event.ID,
			Timestamp:  event.Timestamp,
			Source:     event.Source,
			Type:       event.Type,
			Severity:   event.Severity,
			Message:    event.Message,
			Importance: buildImportance(event),
			RelatedIDs: RelatedIDs{
				CorrelationID: event.CorrelationID,
				DeploymentID:  event.DeploymentID,
				ParentEventID: event.ParentEventID,
			},
			Service:     event.Service,
			Environment: event.Environment,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Timestamp.Equal(result[j].Timestamp) {
			return result[i].EventID < result[j].EventID
		}
		return result[i].Timestamp.Before(result[j].Timestamp)
	})

	return result
}

func BuildCorrelationSummary(proof []events.Event) CorrelationSummary {
	summary := CorrelationSummary{}
	countsByType := make(map[events.EventType]int)
	for _, event := range proof {
		countsByType[event.Type]++
	}

	summary.Alerts = countsByType[events.EventTypeAlert]
	summary.Restarts = countsByType[events.EventTypePodRestart]
	summary.Tests = countsByType[events.EventTypeTest]
	summary.Logs = countsByType[events.EventTypeAppLog]
	summary.Metrics = countsByType[events.EventTypeMetric]
	summary.Anomalies = countsByType[events.EventTypeAnomaly]

	summary.HasAlertLogLink = summary.Alerts > 0 && summary.Logs > 0
	summary.HasRestartLink = summary.Restarts > 0 && (summary.Alerts > 0 || summary.Anomalies > 0 || summary.Logs > 0)
	summary.HasTestLink = summary.Tests > 0 && (summary.Anomalies > 0 || summary.Alerts > 0 || summary.Metrics > 0)

	return summary
}

func AnalyzeDeployment(proof []events.Event, triggerEvent *events.Event) DeploymentInsight {
	deployment := nearestDeploymentEvent(proof, triggerEvent)
	if deployment == nil {
		return DeploymentInsight{}
	}

	timelineEntry := TimelineEntry{
		EventID:    deployment.ID,
		Timestamp:  deployment.Timestamp,
		Source:     deployment.Source,
		Type:       deployment.Type,
		Severity:   deployment.Severity,
		Message:    deployment.Message,
		Importance: buildImportance(*deployment),
		RelatedIDs: RelatedIDs{
			CorrelationID: deployment.CorrelationID,
			DeploymentID:  deployment.DeploymentID,
			ParentEventID: deployment.ParentEventID,
		},
		Service:     deployment.Service,
		Environment: deployment.Environment,
	}

	nearbyEventCount := 0
	anomaliesBefore := 0
	anomaliesAfter := 0
	for _, event := range proof {
		if absDuration(event.Timestamp.Sub(deployment.Timestamp)) <= 15*time.Minute {
			nearbyEventCount++
		}
		if event.Type != events.EventTypeAnomaly {
			continue
		}
		if event.Timestamp.Before(deployment.Timestamp) {
			anomaliesBefore++
			continue
		}
		anomaliesAfter++
	}

	return DeploymentInsight{
		Nearby:           &timelineEntry,
		NearbyEventCount: nearbyEventCount,
		AnomaliesBefore:  anomaliesBefore,
		AnomaliesAfter:   anomaliesAfter,
		IntensityRose:    anomaliesAfter > anomaliesBefore,
	}
}

func firstTimelineEntry(timeline []TimelineEntry) *TimelineEntry {
	if len(timeline) == 0 {
		return nil
	}
	entry := timeline[0]
	return &entry
}

func nearestDeploymentEvent(proof []events.Event, triggerEvent *events.Event) *events.Event {
	var anchor *time.Time
	if triggerEvent != nil {
		anchor = &triggerEvent.Timestamp
	} else {
		for i := range proof {
			if proof[i].Type != events.EventTypeDeployment {
				anchor = &proof[i].Timestamp
				break
			}
		}
		if anchor == nil && len(proof) > 0 {
			anchor = &proof[0].Timestamp
		}
	}
	if anchor == nil {
		return nil
	}

	var chosenBefore *events.Event
	var chosenBeforeDistance time.Duration
	var chosenAfter *events.Event
	var chosenAfterDistance time.Duration
	for i := range proof {
		event := proof[i]
		if event.Type != events.EventTypeDeployment {
			continue
		}
		distance := absDuration(event.Timestamp.Sub(*anchor))
		if !event.Timestamp.After(*anchor) {
			if chosenBefore == nil || distance < chosenBeforeDistance || (distance == chosenBeforeDistance && event.Timestamp.After(chosenBefore.Timestamp)) {
				candidate := event
				chosenBefore = &candidate
				chosenBeforeDistance = distance
			}
			continue
		}
		if chosenAfter == nil || distance < chosenAfterDistance || (distance == chosenAfterDistance && event.Timestamp.Before(chosenAfter.Timestamp)) {
			candidate := event
			chosenAfter = &candidate
			chosenAfterDistance = distance
		}
	}

	if chosenBefore != nil {
		return chosenBefore
	}
	return chosenAfter
}

func absDuration(value time.Duration) time.Duration {
	if value < 0 {
		return -value
	}
	return value
}

func buildImportance(event events.Event) Importance {
	score := severityWeight(event.Severity)
	switch event.Type {
	case events.EventTypeDeployment:
		score += 10
	case events.EventTypeAlert, events.EventTypeMetric, events.EventTypeAnomaly:
		score += 15
	case events.EventTypePodRestart, events.EventTypeInfra, events.EventTypeTest:
		score += 20
	}
	if score > 100 {
		score = 100
	}

	level := "low"
	switch {
	case score >= 85:
		level = "critical"
	case score >= 60:
		level = "high"
	case score >= 30:
		level = "medium"
	}

	return Importance{
		Score: score,
		Level: level,
	}
}

func strongestSignalCategories(signals []Signal, limit int) []string {
	if limit <= 0 || len(signals) == 0 {
		return []string{}
	}

	scores := make(map[string]float64)
	for _, signal := range signals {
		scores[signalCategory(signal)] += signal.Confidence
	}

	modules := make([]string, 0, len(scores))
	for module := range scores {
		modules = append(modules, module)
	}
	sort.Slice(modules, func(i, j int) bool {
		if scores[modules[i]] == scores[modules[j]] {
			return modules[i] < modules[j]
		}
		return scores[modules[i]] > scores[modules[j]]
	})
	if len(modules) > limit {
		modules = modules[:limit]
	}
	return modules
}

func signalCategory(signal Signal) string {
	switch signal.Module {
	case "deployment_correlation":
		return "deployment"
	case "alert_cluster":
		return "alerts"
	case "error_spike":
		return "errors"
	case "restart_burst":
		return "restarts"
	case "failed_test_proximity":
		return "tests"
	case "correlation_id_grouping":
		return "correlation"
	default:
		return "context"
	}
}

func boundedConfidence(count, saturation int) float64 {
	if saturation <= 0 {
		return 1.0
	}
	confidence := float64(count) / float64(saturation)
	if confidence > 1.0 {
		return 1.0
	}
	if confidence < 0.2 {
		return 0.2
	}
	return confidence
}

func severityWeight(value events.Severity) int {
	switch value {
	case events.SeverityDebug:
		return 10
	case events.SeverityInfo:
		return 20
	case events.SeverityWarn:
		return 50
	case events.SeverityError:
		return 80
	case events.SeverityFatal:
		return 100
	default:
		return 0
	}
}
