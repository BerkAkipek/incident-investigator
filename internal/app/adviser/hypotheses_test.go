package adviser

import (
	"testing"
	"time"

	"github.com/BerkAkipek/incident-investigator/internal/app/analysis"
	"github.com/BerkAkipek/incident-investigator/internal/events"
	"github.com/BerkAkipek/incident-investigator/internal/investigations"
)

func TestBuildHypothesisCandidatesBuildsRankedDeterministicCandidates(t *testing.T) {
	t.Parallel()

	fatal := events.SeverityFatal
	ctx := analysis.Context{
		Investigation: investigations.Investigation{
			ID:            "investigation-1",
			Title:         "Billing fatal incident",
			Status:        investigations.StatusOpen,
			Trigger:       investigations.TriggerAlert,
			Service:       "billing-api",
			Environment:   events.EnvironmentProduction,
			Severity:      &fatal,
			CorrelationID: stringPtr("corr-1"),
			DeploymentID:  stringPtr("deploy-42"),
		},
		Summary: analysis.Summary{
			HighestSeverity: &fatal,
			CandidateDeployment: &analysis.TimelineEntry{
				EventID:   "deploy-event",
				Timestamp: time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC),
			},
		},
		Correlation: analysis.CorrelationSummary{
			Alerts:    2,
			Restarts:  2,
			Tests:     1,
			Logs:      1,
			Anomalies: 3,
		},
		Signals: []analysis.Signal{
			{Module: "deployment_correlation", Kind: "nearby_deployment", Confidence: 0.9, RelatedEventIDs: []string{"deploy-event"}},
			{Module: "deployment_correlation", Kind: "post_deployment_anomaly_rise", Confidence: 0.8, RelatedEventIDs: []string{"deploy-event", "anomaly-1"}},
			{Module: "deployment_correlation", Kind: "deployment_linked", Confidence: 0.9, RelatedEventIDs: []string{"deploy-event"}},
			{Module: "error_spike", Kind: "error_spike", Confidence: 0.85, RelatedEventIDs: []string{"err-1", "err-2"}},
			{Module: "restart_burst", Kind: "restart_burst", Confidence: 0.8, RelatedEventIDs: []string{"restart-1", "restart-2"}},
			{Module: "restart_burst", Kind: "restart_correlation", Confidence: 0.7, RelatedEventIDs: []string{"restart-2"}},
			{Module: "failed_test_proximity", Kind: "failed_test_near_incident", Confidence: 0.72, RelatedEventIDs: []string{"test-1"}},
			{Module: "failed_test_proximity", Kind: "test_correlation", Confidence: 0.68, RelatedEventIDs: []string{"test-1", "alert-1"}},
			{Module: "alert_cluster", Kind: "alert_cluster", Confidence: 0.76, RelatedEventIDs: []string{"alert-1", "alert-2"}},
			{Module: "alert_cluster", Kind: "alert_log_correlation", Confidence: 0.66, RelatedEventIDs: []string{"alert-2", "log-1"}},
			{Module: "correlation_id_grouping", Kind: "correlation_linked", Confidence: 0.9, RelatedEventIDs: []string{"corr-1"}},
			{Module: "correlation_id_grouping", Kind: "correlation_group", Confidence: 0.74, RelatedEventIDs: []string{"event-1", "event-2"}},
		},
	}

	candidates := BuildHypothesisCandidates(ctx)

	if len(candidates) < 6 {
		t.Fatalf("len(candidates) = %d, want at least %d", len(candidates), 6)
	}
	if candidates[0].ID != "deployment_regression" {
		t.Fatalf("candidates[0].ID = %q, want %q", candidates[0].ID, "deployment_regression")
	}

	found := map[string]HypothesisCandidate{}
	for _, candidate := range candidates {
		found[candidate.ID] = candidate
	}

	for _, id := range []string{
		"deployment_regression",
		"infra_failure",
		"restart_instability",
		"error_spike",
		"failed_test_rollout_link",
		"alert_cascade",
		"correlated_anomaly",
	} {
		if _, ok := found[id]; !ok {
			t.Fatalf("missing candidate %q", id)
		}
	}

	deployment := found["deployment_regression"]
	if deployment.Category != HypothesisCategoryDeployment {
		t.Fatalf("deployment.Category = %q, want %q", deployment.Category, HypothesisCategoryDeployment)
	}
	if len(deployment.SupportingSignals) < 2 {
		t.Fatalf("deployment.SupportingSignals = %#v, want multiple signals", deployment.SupportingSignals)
	}

	tests := found["failed_test_rollout_link"]
	if tests.Category != HypothesisCategoryTests {
		t.Fatalf("tests.Category = %q, want %q", tests.Category, HypothesisCategoryTests)
	}
	if tests.Confidence <= 0.6 {
		t.Fatalf("tests.Confidence = %f, want > 0.6", tests.Confidence)
	}
}

func TestBuildHypothesisCandidatesReturnsEmptyWithoutSignals(t *testing.T) {
	t.Parallel()

	ctx := analysis.Context{
		Investigation: investigations.Investigation{
			ID:          "investigation-1",
			Title:       "Quiet incident",
			Status:      investigations.StatusOpen,
			Trigger:     investigations.TriggerUnknown,
			Service:     "billing-api",
			Environment: events.EnvironmentProduction,
		},
		Summary: analysis.Summary{},
	}

	candidates := BuildHypothesisCandidates(ctx)
	if len(candidates) != 0 {
		t.Fatalf("len(candidates) = %d, want %d", len(candidates), 0)
	}
}

func TestBuildHypothesisCandidatesDedupesSupportingEventIDs(t *testing.T) {
	t.Parallel()

	ctx := analysis.Context{
		Summary: analysis.Summary{
			CandidateDeployment: &analysis.TimelineEntry{EventID: "deploy-event"},
		},
		Signals: []analysis.Signal{
			{Module: "deployment_correlation", Kind: "nearby_deployment", Confidence: 0.9, RelatedEventIDs: []string{"deploy-event", "deploy-event"}},
			{Module: "deployment_correlation", Kind: "deployment_linked", Confidence: 0.8, RelatedEventIDs: []string{"deploy-event"}},
		},
	}

	candidates := BuildHypothesisCandidates(ctx)
	if len(candidates) != 1 {
		t.Fatalf("len(candidates) = %d, want %d", len(candidates), 1)
	}
	if len(candidates[0].SupportingEventIDs) != 1 || candidates[0].SupportingEventIDs[0] != "deploy-event" {
		t.Fatalf("SupportingEventIDs = %#v, want deduped deploy-event", candidates[0].SupportingEventIDs)
	}
}

func stringPtr(value string) *string {
	return &value
}
