package analysis

import (
	"time"

	"github.com/BerkAkipek/incident-investigator/internal/events"
)

func testProximitySignals(proof []events.Event, triggerEvent *events.Event, deployment DeploymentInsight) []Signal {
	anchor := testProximityAnchor(triggerEvent, deployment)
	if anchor == nil {
		return nil
	}

	matches := make([]events.Event, 0, len(proof))
	for _, event := range proof {
		if event.Type != events.EventTypeTest {
			continue
		}
		delta := anchor.Sub(event.Timestamp)
		if delta >= 0 && delta <= 30*time.Minute {
			matches = append(matches, event)
		}
	}
	if len(matches) == 0 {
		return nil
	}
	return []Signal{{
		Module:          "failed_test_proximity",
		Kind:            "failed_test_near_incident",
		Confidence:      boundedConfidence(len(matches), 3),
		EventCount:      len(matches),
		RelatedEventIDs: eventIDs(matches),
		Labels: map[string]any{
			"anchor":         anchor.Format(time.RFC3339),
			"window_minutes": 30,
		},
		Description: "Failed test evidence appeared shortly before the trigger or nearby deployment",
	}}
}

func testProximityAnchor(triggerEvent *events.Event, deployment DeploymentInsight) *time.Time {
	if triggerEvent != nil {
		return &triggerEvent.Timestamp
	}
	if deployment.Nearby != nil {
		return &deployment.Nearby.Timestamp
	}
	return nil
}

