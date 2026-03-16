package analysis

import (
	"sort"
	"time"

	"github.com/BerkAkipek/incident-investigator/internal/events"
)

func densestCluster(proof []events.Event, window time.Duration) []events.Event {
	if len(proof) == 0 {
		return nil
	}
	ordered := append([]events.Event(nil), proof...)
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].Timestamp.Equal(ordered[j].Timestamp) {
			return ordered[i].ID < ordered[j].ID
		}
		return ordered[i].Timestamp.Before(ordered[j].Timestamp)
	})

	bestStart, bestEnd := 0, 1
	start := 0
	for end := 0; end < len(ordered); end++ {
		for ordered[end].Timestamp.Sub(ordered[start].Timestamp) > window {
			start++
		}
		if end-start+1 > bestEnd-bestStart {
			bestStart = start
			bestEnd = end + 1
		}
	}
	return ordered[bestStart:bestEnd]
}

func filterByType(proof []events.Event, wanted events.EventType) []events.Event {
	filtered := make([]events.Event, 0, len(proof))
	for _, event := range proof {
		if event.Type == wanted {
			filtered = append(filtered, event)
		}
	}
	return filtered
}

func eventIDs(proof []events.Event) []string {
	ids := make([]string, 0, len(proof))
	for _, event := range proof {
		ids = append(ids, event.ID)
	}
	return ids
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
