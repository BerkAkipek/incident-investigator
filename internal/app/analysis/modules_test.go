package analysis

import (
	"testing"
	"time"

	"github.com/BerkAkipek/incident-investigator/internal/events"
	"github.com/BerkAkipek/incident-investigator/internal/investigations"
)

func TestDeploymentSignals(t *testing.T) {
	t.Parallel()

	deploymentID := "deploy-42"
	investigation := investigations.Investigation{DeploymentID: &deploymentID}
	insight := DeploymentInsight{
		Nearby: &TimelineEntry{
			EventID:   "deploy-event",
			Timestamp: time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC),
		},
		NearbyEventCount: 4,
		AnomaliesBefore:  1,
		AnomaliesAfter:   3,
		IntensityRose:    true,
	}

	signals := deploymentSignals(investigation, insight)
	if len(signals) != 3 {
		t.Fatalf("len(signals) = %d, want %d", len(signals), 3)
	}
}

func TestAlertClusterSignals(t *testing.T) {
	t.Parallel()

	proof := []events.Event{
		{ID: "a1", Type: events.EventTypeAlert, Timestamp: time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC)},
		{ID: "a2", Type: events.EventTypeAlert, Timestamp: time.Date(2026, time.March, 16, 10, 3, 0, 0, time.UTC)},
		{ID: "a3", Type: events.EventTypeAlert, Timestamp: time.Date(2026, time.March, 16, 10, 4, 0, 0, time.UTC)},
	}

	signals := alertClusterSignals(proof)
	if len(signals) != 1 || signals[0].Kind != "alert_cluster" {
		t.Fatalf("signals = %#v, want one alert_cluster signal", signals)
	}
}

func TestErrorSpikeSignals(t *testing.T) {
	t.Parallel()

	proof := []events.Event{
		{ID: "e1", Severity: events.SeverityError, Timestamp: time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC)},
		{ID: "e2", Severity: events.SeverityError, Timestamp: time.Date(2026, time.March, 16, 10, 5, 0, 0, time.UTC)},
		{ID: "e3", Severity: events.SeverityFatal, Timestamp: time.Date(2026, time.March, 16, 10, 8, 0, 0, time.UTC)},
	}

	signals := errorSpikeSignals(proof)
	if len(signals) != 1 || signals[0].Kind != "error_spike" {
		t.Fatalf("signals = %#v, want one error_spike signal", signals)
	}
}

func TestRestartBurstSignals(t *testing.T) {
	t.Parallel()

	proof := []events.Event{
		{ID: "r1", Type: events.EventTypePodRestart, Timestamp: time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC)},
		{ID: "r2", Type: events.EventTypePodRestart, Timestamp: time.Date(2026, time.March, 16, 10, 2, 0, 0, time.UTC)},
	}

	signals := restartBurstSignals(proof)
	if len(signals) != 1 || signals[0].Kind != "restart_burst" {
		t.Fatalf("signals = %#v, want one restart_burst signal", signals)
	}
}

func TestTestProximitySignals(t *testing.T) {
	t.Parallel()

	trigger := &events.Event{Timestamp: time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC)}
	proof := []events.Event{
		{ID: "t1", Type: events.EventTypeTest, Timestamp: time.Date(2026, time.March, 16, 9, 40, 0, 0, time.UTC)},
		{ID: "t2", Type: events.EventTypeTest, Timestamp: time.Date(2026, time.March, 16, 9, 50, 0, 0, time.UTC)},
	}

	signals := testProximitySignals(proof, trigger, DeploymentInsight{})
	if len(signals) != 1 || signals[0].Kind != "failed_test_near_incident" {
		t.Fatalf("signals = %#v, want one failed_test_near_incident signal", signals)
	}
}

func TestCorrelationGroupSignals(t *testing.T) {
	t.Parallel()

	correlationID := "corr-1"
	investigation := investigations.Investigation{CorrelationID: &correlationID}
	proof := []events.Event{
		{ID: "c1", CorrelationID: &correlationID},
		{ID: "c2", CorrelationID: &correlationID},
	}

	signals := correlationGroupSignals(investigation, proof)
	if len(signals) != 2 {
		t.Fatalf("len(signals) = %d, want %d", len(signals), 2)
	}
	if signals[0].Module != "correlation_id_grouping" || signals[1].Module != "correlation_id_grouping" {
		t.Fatalf("signals = %#v, want correlation_id_grouping module", signals)
	}
}
