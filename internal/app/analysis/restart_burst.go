package analysis

import (
	"time"

	"github.com/BerkAkipek/incident-investigator/internal/events"
)

func restartBurstSignals(proof []events.Event) []Signal {
	cluster := densestCluster(filterByType(proof, events.EventTypePodRestart), 10*time.Minute)
	if len(cluster) < 2 {
		return nil
	}
	return []Signal{{
		Module:          "restart_burst",
		Kind:            "restart_burst",
		Confidence:      boundedConfidence(len(cluster), 4),
		EventCount:      len(cluster),
		RelatedEventIDs: eventIDs(cluster),
		Labels: map[string]any{
			"window_minutes": 10,
		},
		Description: "Restart events burst inside a short time window",
	}}
}

