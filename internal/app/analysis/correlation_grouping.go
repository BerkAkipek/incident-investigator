package analysis

import (
	"sort"

	"github.com/BerkAkipek/incident-investigator/internal/events"
	"github.com/BerkAkipek/incident-investigator/internal/investigations"
)

func correlationGroupSignals(investigation investigations.Investigation, proof []events.Event) []Signal {
	groups := make(map[string][]events.Event)
	for _, event := range proof {
		if event.CorrelationID == nil || *event.CorrelationID == "" {
			continue
		}
		groups[*event.CorrelationID] = append(groups[*event.CorrelationID], event)
	}

	signals := make([]Signal, 0, len(groups)+1)
	if investigation.CorrelationID != nil {
		signals = append(signals, Signal{
			Module:     "correlation_id_grouping",
			Kind:       "correlation_linked",
			Confidence: 0.9,
			EventCount: len(proof),
			Labels: map[string]any{
				"correlation_id": *investigation.CorrelationID,
			},
			Description: "Investigation is explicitly linked by correlation ID",
		})
	}

	type group struct {
		id     string
		events []events.Event
	}
	ordered := make([]group, 0, len(groups))
	for id, grouped := range groups {
		if len(grouped) < 2 {
			continue
		}
		ordered = append(ordered, group{id: id, events: grouped})
	}
	sort.Slice(ordered, func(i, j int) bool {
		return len(ordered[i].events) > len(ordered[j].events)
	})
	for _, grouped := range ordered {
		signals = append(signals, Signal{
			Module:          "correlation_id_grouping",
			Kind:            "correlation_group",
			Confidence:      boundedConfidence(len(grouped.events), 4),
			EventCount:      len(grouped.events),
			RelatedEventIDs: eventIDs(grouped.events),
			Labels: map[string]any{
				"correlation_id": grouped.id,
			},
			Description: "Multiple events share the same correlation ID",
		})
	}
	return signals
}

