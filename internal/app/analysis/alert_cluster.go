package analysis

import (
	"time"

	"github.com/BerkAkipek/incident-investigator/internal/events"
)

func alertClusterSignals(proof []events.Event) []Signal {
	cluster := densestCluster(filterByType(proof, events.EventTypeAlert), 5*time.Minute)
	if len(cluster) < 2 {
		return nil
	}
	return []Signal{{
		Module:          "alert_cluster",
		Kind:            "alert_cluster",
		Confidence:      boundedConfidence(len(cluster), 4),
		EventCount:      len(cluster),
		RelatedEventIDs: eventIDs(cluster),
		Labels: map[string]any{
			"window_minutes": 5,
		},
		Description: "Multiple alerts clustered into a short time window",
	}}
}

