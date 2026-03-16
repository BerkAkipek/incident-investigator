package analysis

import (
	"time"

	"github.com/BerkAkipek/incident-investigator/internal/events"
)

func errorSpikeSignals(proof []events.Event) []Signal {
	filtered := make([]events.Event, 0, len(proof))
	for _, event := range proof {
		if event.Severity == events.SeverityError || event.Severity == events.SeverityFatal {
			filtered = append(filtered, event)
		}
	}
	cluster := densestCluster(filtered, 10*time.Minute)
	if len(cluster) < 3 {
		return nil
	}
	return []Signal{{
		Module:          "error_spike",
		Kind:            "error_spike",
		Confidence:      boundedConfidence(len(cluster), 5),
		EventCount:      len(cluster),
		RelatedEventIDs: eventIDs(cluster),
		Labels: map[string]any{
			"window_minutes": 10,
		},
		Description: "High-severity errors spiked inside a short time window",
	}}
}

