package analysis

import (
	"testing"
	"time"

	"github.com/BerkAkipek/incident-investigator/internal/events"
	"github.com/BerkAkipek/incident-investigator/internal/investigations"
)

func TestBuildSummaryAggregatesCountsAndBounds(t *testing.T) {
	t.Parallel()

	proof := []events.Event{
		{
			ID:        "b",
			Timestamp: time.Date(2026, time.March, 16, 10, 2, 0, 0, time.UTC),
			Severity:  events.SeverityWarn,
			Type:      events.EventTypeMetric,
		},
		{
			ID:        "a",
			Timestamp: time.Date(2026, time.March, 16, 10, 1, 0, 0, time.UTC),
			Severity:  events.SeverityError,
			Type:      events.EventTypeAlert,
		},
	}

	summary := BuildSummary(proof)

	if summary.TotalEvents != 2 {
		t.Fatalf("TotalEvents = %d, want %d", summary.TotalEvents, 2)
	}
	if summary.CountsBySeverity[events.SeverityWarn] != 1 {
		t.Fatalf("warn count = %d, want %d", summary.CountsBySeverity[events.SeverityWarn], 1)
	}
	if summary.CountsByType[events.EventTypeAlert] != 1 {
		t.Fatalf("alert count = %d, want %d", summary.CountsByType[events.EventTypeAlert], 1)
	}
	if summary.HighestSeverity == nil || *summary.HighestSeverity != events.SeverityError {
		t.Fatalf("HighestSeverity = %#v, want error", summary.HighestSeverity)
	}
	if summary.FirstEventAt == nil || !summary.FirstEventAt.Equal(time.Date(2026, time.March, 16, 10, 1, 0, 0, time.UTC)) {
		t.Fatalf("FirstEventAt = %#v, want earliest event", summary.FirstEventAt)
	}
	if summary.LastEventAt == nil || !summary.LastEventAt.Equal(time.Date(2026, time.March, 16, 10, 2, 0, 0, time.UTC)) {
		t.Fatalf("LastEventAt = %#v, want latest event", summary.LastEventAt)
	}
	if summary.CandidateDeployment != nil {
		t.Fatalf("CandidateDeployment = %#v, want nil in base summary builder", summary.CandidateDeployment)
	}
	if len(summary.StrongestSignalCategories) != 0 {
		t.Fatalf("StrongestSignalCategories = %#v, want empty", summary.StrongestSignalCategories)
	}
}

func TestBuildTimelineOrdersByTimestampThenID(t *testing.T) {
	t.Parallel()

	correlationID := "corr-1"
	deploymentID := "deploy-1"
	parentEventID := "parent-1"
	proof := []events.Event{
		{
			ID:            "b",
			Timestamp:     time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC),
			Source:        "grafana",
			Type:          events.EventTypeAlert,
			Severity:      events.SeverityError,
			Message:       "later lexicographically",
			CorrelationID: &correlationID,
			DeploymentID:  &deploymentID,
			ParentEventID: &parentEventID,
			Service:       "billing-api",
			Environment:   "production",
		},
		{
			ID:          "a",
			Timestamp:   time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC),
			Source:      "grafana",
			Type:        events.EventTypeMetric,
			Severity:    events.SeverityWarn,
			Message:     "earlier lexicographically",
			Service:     "billing-api",
			Environment: "production",
		},
	}

	timeline := BuildTimeline(proof)

	if len(timeline) != 2 {
		t.Fatalf("len(Timeline) = %d, want %d", len(timeline), 2)
	}
	if timeline[0].EventID != "a" {
		t.Fatalf("Timeline[0].EventID = %q, want %q", timeline[0].EventID, "a")
	}
	if timeline[1].EventID != "b" {
		t.Fatalf("Timeline[1].EventID = %q, want %q", timeline[1].EventID, "b")
	}
	if timeline[1].Importance.Score <= timeline[0].Importance.Score {
		t.Fatalf("Timeline[1].Importance.Score = %d, want greater than %d", timeline[1].Importance.Score, timeline[0].Importance.Score)
	}
	if timeline[1].Importance.Level != "critical" {
		t.Fatalf("Timeline[1].Importance.Level = %q, want %q", timeline[1].Importance.Level, "critical")
	}
	if timeline[1].RelatedIDs.CorrelationID == nil || *timeline[1].RelatedIDs.CorrelationID != correlationID {
		t.Fatalf("Timeline[1].RelatedIDs.CorrelationID = %#v, want %q", timeline[1].RelatedIDs.CorrelationID, correlationID)
	}
	if timeline[1].RelatedIDs.DeploymentID == nil || *timeline[1].RelatedIDs.DeploymentID != deploymentID {
		t.Fatalf("Timeline[1].RelatedIDs.DeploymentID = %#v, want %q", timeline[1].RelatedIDs.DeploymentID, deploymentID)
	}
	if timeline[1].RelatedIDs.ParentEventID == nil || *timeline[1].RelatedIDs.ParentEventID != parentEventID {
		t.Fatalf("Timeline[1].RelatedIDs.ParentEventID = %#v, want %q", timeline[1].RelatedIDs.ParentEventID, parentEventID)
	}
}

func TestBuildContextWrapsSummaryAndTimeline(t *testing.T) {
	t.Parallel()

	investigation := investigations.Investigation{
		ID:          "investigation-1",
		Title:       "Billing anomaly",
		Status:      investigations.StatusOpen,
		Trigger:     investigations.TriggerAnomaly,
		Service:     "billing-api",
		Environment: "production",
	}
	trigger := &events.Event{
		ID:        "trigger-1",
		Timestamp: time.Date(2026, time.March, 16, 10, 3, 0, 0, time.UTC),
	}
	proof := []events.Event{
		{
			ID:          "event-1",
			Timestamp:   time.Date(2026, time.March, 16, 10, 1, 0, 0, time.UTC),
			Source:      "grafana",
			Severity:    events.SeverityError,
			Type:        events.EventTypeAlert,
			Message:     "latency alert",
			Service:     "billing-api",
			Environment: "production",
		},
		{
			ID:          "event-2",
			Timestamp:   time.Date(2026, time.March, 16, 10, 2, 0, 0, time.UTC),
			Source:      "argo",
			Severity:    events.SeverityInfo,
			Type:        events.EventTypeDeployment,
			Message:     "deployed version 42",
			Service:     "billing-api",
			Environment: "production",
		},
	}

	ctx := BuildContext(investigation, trigger, proof)

	if ctx.Investigation.ID != "investigation-1" {
		t.Fatalf("Investigation.ID = %q, want %q", ctx.Investigation.ID, "investigation-1")
	}
	if ctx.TriggerEvent == nil || ctx.TriggerEvent.ID != "trigger-1" {
		t.Fatalf("TriggerEvent = %#v, want ID %q", ctx.TriggerEvent, "trigger-1")
	}
	if ctx.Summary.TotalEvents != 2 {
		t.Fatalf("Summary.TotalEvents = %d, want %d", ctx.Summary.TotalEvents, 2)
	}
	if len(ctx.Timeline) != 2 {
		t.Fatalf("len(Timeline) = %d, want %d", len(ctx.Timeline), 2)
	}
	if len(ctx.Signals) == 0 {
		t.Fatal("len(Signals) = 0, want deterministic signals")
	}
	if ctx.FirstEvent == nil || ctx.FirstEvent.EventID != "event-1" {
		t.Fatalf("FirstEvent = %#v, want event-1", ctx.FirstEvent)
	}
	if ctx.FirstEvent.Importance.Level == "" {
		t.Fatal("FirstEvent.Importance.Level is empty")
	}
	if ctx.Deployment.Nearby == nil || ctx.Deployment.Nearby.EventID != "event-2" {
		t.Fatalf("Deployment.Nearby = %#v, want event-2", ctx.Deployment.Nearby)
	}
	if ctx.Summary.CandidateDeployment == nil || ctx.Summary.CandidateDeployment.EventID != "event-2" {
		t.Fatalf("Summary.CandidateDeployment = %#v, want event-2", ctx.Summary.CandidateDeployment)
	}
	if len(ctx.Summary.StrongestSignalCategories) == 0 {
		t.Fatal("Summary.StrongestSignalCategories is empty")
	}
}

func TestBuildImportanceRanksOperationalEvidence(t *testing.T) {
	t.Parallel()

	critical := buildImportance(events.Event{
		Severity: events.SeverityFatal,
		Type:     events.EventTypeInfra,
	})
	medium := buildImportance(events.Event{
		Severity: events.SeverityWarn,
		Type:     events.EventTypeAppLog,
	})

	if critical.Score != 100 {
		t.Fatalf("critical.Score = %d, want %d", critical.Score, 100)
	}
	if critical.Level != "critical" {
		t.Fatalf("critical.Level = %q, want %q", critical.Level, "critical")
	}
	if medium.Level != "medium" {
		t.Fatalf("medium.Level = %q, want %q", medium.Level, "medium")
	}
	if medium.Score >= critical.Score {
		t.Fatalf("medium.Score = %d, want less than %d", medium.Score, critical.Score)
	}
}

func TestBuildSignalsGeneratesDeterministicEvidenceHints(t *testing.T) {
	t.Parallel()

	correlationID := "2eb0c8d2-4f1a-4f2b-aeb7-4210f3f1b3bd"
	deploymentID := "deploy-42"
	investigation := investigations.Investigation{
		ID:            "investigation-1",
		Title:         "Billing anomaly",
		Status:        investigations.StatusOpen,
		Trigger:       investigations.TriggerAnomaly,
		Service:       "billing-api",
		Environment:   "production",
		CorrelationID: &correlationID,
		DeploymentID:  &deploymentID,
	}
	trigger := &events.Event{
		ID:        "trigger-1",
		Type:      events.EventTypeAlert,
		Timestamp: time.Date(2026, time.March, 16, 10, 10, 0, 0, time.UTC),
	}
	proof := []events.Event{
		{ID: "event-1", Severity: events.SeverityError, Type: events.EventTypeAlert, Timestamp: time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC)},
		{ID: "event-2", Severity: events.SeverityWarn, Type: events.EventTypeMetric, Timestamp: time.Date(2026, time.March, 16, 10, 1, 0, 0, time.UTC)},
		{ID: "event-3", Severity: events.SeverityInfo, Type: events.EventTypeDeployment, Timestamp: time.Date(2026, time.March, 16, 10, 2, 0, 0, time.UTC), CorrelationID: &correlationID},
		{ID: "event-4", Severity: events.SeverityError, Type: events.EventTypeAnomaly, Timestamp: time.Date(2026, time.March, 16, 10, 3, 0, 0, time.UTC), CorrelationID: &correlationID},
		{ID: "event-5", Severity: events.SeverityError, Type: events.EventTypeAppLog, Timestamp: time.Date(2026, time.March, 16, 10, 4, 0, 0, time.UTC)},
		{ID: "event-6", Severity: events.SeverityWarn, Type: events.EventTypeTest, Timestamp: time.Date(2026, time.March, 16, 9, 50, 0, 0, time.UTC)},
		{ID: "event-7", Severity: events.SeverityFatal, Type: events.EventTypePodRestart, Timestamp: time.Date(2026, time.March, 16, 10, 5, 0, 0, time.UTC)},
		{ID: "event-9", Severity: events.SeverityError, Type: events.EventTypePodRestart, Timestamp: time.Date(2026, time.March, 16, 10, 6, 0, 0, time.UTC)},
		{ID: "event-8", Severity: events.SeverityError, Type: events.EventTypeAlert, Timestamp: time.Date(2026, time.March, 16, 10, 4, 30, 0, time.UTC)},
	}

	correlation := BuildCorrelationSummary(proof)
	deployment := AnalyzeDeployment(proof, trigger)
	signals := BuildSignals(investigation, trigger, proof, correlation, deployment)

	if len(signals) < 7 {
		t.Fatalf("len(Signals) = %d, want at least %d", len(signals), 7)
	}

	foundKinds := map[string]bool{}
	for _, signal := range signals {
		foundKinds[signal.Kind] = true
		if signal.Confidence < 0.2 || signal.Confidence > 1.0 {
			t.Fatalf("Signal confidence = %f, want bounded value", signal.Confidence)
		}
	}

	for _, kind := range []string{
		"trigger_event",
		"deployment_linked",
		"correlation_linked",
		"alert_log_correlation",
		"test_correlation",
		"nearby_deployment",
		"alert_cluster",
		"error_spike",
		"restart_burst",
		"correlation_group",
	} {
		if !foundKinds[kind] {
			t.Fatalf("missing signal kind %q", kind)
		}
	}
}

func TestBuildCorrelationSummaryCapturesCrossTypeLinks(t *testing.T) {
	t.Parallel()

	proof := []events.Event{
		{Type: events.EventTypeAlert},
		{Type: events.EventTypeAppLog},
		{Type: events.EventTypePodRestart},
		{Type: events.EventTypeAnomaly},
		{Type: events.EventTypeTest},
		{Type: events.EventTypeMetric},
	}

	summary := BuildCorrelationSummary(proof)

	if summary.Alerts != 1 || summary.Logs != 1 || summary.Restarts != 1 || summary.Tests != 1 || summary.Anomalies != 1 || summary.Metrics != 1 {
		t.Fatalf("unexpected correlation counts: %#v", summary)
	}
	if !summary.HasAlertLogLink {
		t.Fatal("HasAlertLogLink = false, want true")
	}
	if !summary.HasRestartLink {
		t.Fatal("HasRestartLink = false, want true")
	}
	if !summary.HasTestLink {
		t.Fatal("HasTestLink = false, want true")
	}
}

func TestAnalyzeDeploymentFindsNearbyDeploymentAndAnomalyRise(t *testing.T) {
	t.Parallel()

	trigger := &events.Event{
		ID:        "trigger-1",
		Timestamp: time.Date(2026, time.March, 16, 10, 5, 0, 0, time.UTC),
	}
	proof := []events.Event{
		{
			ID:        "event-1",
			Timestamp: time.Date(2026, time.March, 16, 9, 59, 0, 0, time.UTC),
			Type:      events.EventTypeAnomaly,
		},
		{
			ID:          "event-2",
			Timestamp:   time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC),
			Source:      "argo",
			Type:        events.EventTypeDeployment,
			Severity:    events.SeverityInfo,
			Message:     "deploy started",
			Service:     "billing-api",
			Environment: "production",
		},
		{
			ID:        "event-3",
			Timestamp: time.Date(2026, time.March, 16, 10, 3, 0, 0, time.UTC),
			Type:      events.EventTypeAnomaly,
		},
		{
			ID:        "event-4",
			Timestamp: time.Date(2026, time.March, 16, 10, 4, 0, 0, time.UTC),
			Type:      events.EventTypeAnomaly,
		},
		{
			ID:        "event-5",
			Timestamp: time.Date(2026, time.March, 16, 10, 6, 0, 0, time.UTC),
			Type:      events.EventTypeAlert,
		},
	}

	insight := AnalyzeDeployment(proof, trigger)

	if insight.Nearby == nil || insight.Nearby.EventID != "event-2" {
		t.Fatalf("Nearby deployment = %#v, want event-2", insight.Nearby)
	}
	if insight.NearbyEventCount != 5 {
		t.Fatalf("NearbyEventCount = %d, want %d", insight.NearbyEventCount, 5)
	}
	if insight.AnomaliesBefore != 1 || insight.AnomaliesAfter != 2 {
		t.Fatalf("unexpected anomaly split: %#v", insight)
	}
	if !insight.IntensityRose {
		t.Fatal("IntensityRose = false, want true")
	}
}

func TestAnalyzeDeploymentPrefersPriorDeploymentOverLaterMitigation(t *testing.T) {
	t.Parallel()

	trigger := &events.Event{
		ID:        "trigger-1",
		Timestamp: time.Date(2026, time.March, 16, 10, 5, 0, 0, time.UTC),
	}
	proof := []events.Event{
		{
			ID:        "deploy-before",
			Timestamp: time.Date(2026, time.March, 16, 9, 58, 0, 0, time.UTC),
			Type:      events.EventTypeDeployment,
			Severity:  events.SeverityInfo,
		},
		{
			ID:        "deploy-after",
			Timestamp: time.Date(2026, time.March, 16, 10, 6, 0, 0, time.UTC),
			Type:      events.EventTypeDeployment,
			Severity:  events.SeverityInfo,
		},
	}

	insight := AnalyzeDeployment(proof, trigger)

	if insight.Nearby == nil || insight.Nearby.EventID != "deploy-before" {
		t.Fatalf("Nearby deployment = %#v, want deploy-before", insight.Nearby)
	}
}

func TestStrongestSignalCategoriesRanksModulesByConfidence(t *testing.T) {
	t.Parallel()

	signals := []Signal{
		{Module: "deployment_correlation", Confidence: 0.9},
		{Module: "deployment_correlation", Confidence: 0.6},
		{Module: "alert_cluster", Confidence: 0.8},
		{Module: "context", Confidence: 1.0},
		{Module: "restart_burst", Confidence: 0.4},
	}

	categories := strongestSignalCategories(signals, 3)

	want := []string{"deployment", "context", "alerts"}
	if len(categories) != len(want) {
		t.Fatalf("len(categories) = %d, want %d", len(categories), len(want))
	}
	for i := range want {
		if categories[i] != want[i] {
			t.Fatalf("categories[%d] = %q, want %q", i, categories[i], want[i])
		}
	}
}
