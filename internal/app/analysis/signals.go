package analysis

import (
	"sort"

	"github.com/BerkAkipek/incident-investigator/internal/events"
	"github.com/BerkAkipek/incident-investigator/internal/investigations"
)

type Signal struct {
	Module          string         `json:"module"`
	Kind            string         `json:"kind"`
	Confidence      float64        `json:"confidence"`
	EventCount      int            `json:"event_count"`
	RelatedEventIDs []string       `json:"related_event_ids,omitempty"`
	Labels          map[string]any `json:"labels,omitempty"`
	Description     string         `json:"description"`
}

func BuildSignals(investigation investigations.Investigation, triggerEvent *events.Event, proof []events.Event, correlation CorrelationSummary, deployment DeploymentInsight) []Signal {
	signals := make([]Signal, 0, 8)
	signals = append(signals, deploymentSignals(investigation, deployment)...)
	signals = append(signals, alertClusterSignals(proof)...)
	signals = append(signals, errorSpikeSignals(proof)...)
	signals = append(signals, restartBurstSignals(proof)...)
	signals = append(signals, testProximitySignals(proof, triggerEvent, deployment)...)
	signals = append(signals, correlationGroupSignals(investigation, proof)...)
	signals = append(signals, supportingSignals(triggerEvent, correlation)...)

	sort.Slice(signals, func(i, j int) bool {
		if signals[i].Confidence == signals[j].Confidence {
			if signals[i].Module == signals[j].Module {
				return signals[i].Kind < signals[j].Kind
			}
			return signals[i].Module < signals[j].Module
		}
		return signals[i].Confidence > signals[j].Confidence
	})

	return signals
}

func supportingSignals(triggerEvent *events.Event, correlation CorrelationSummary) []Signal {
	signals := make([]Signal, 0, 4)
	if triggerEvent != nil {
		signals = append(signals, Signal{
			Module:          "context",
			Kind:            "trigger_event",
			Confidence:      1.0,
			EventCount:      1,
			RelatedEventIDs: []string{triggerEvent.ID},
			Labels: map[string]any{
				"source": string(triggerEvent.Type),
			},
			Description: "Investigation has an explicit trigger event",
		})
	}
	if correlation.HasAlertLogLink {
		signals = append(signals, Signal{
			Module:     "alert_cluster",
			Kind:       "alert_log_correlation",
			Confidence: boundedConfidence(correlation.Alerts+correlation.Logs, 4),
			EventCount: correlation.Alerts + correlation.Logs,
			Labels: map[string]any{
				"alerts": correlation.Alerts,
				"logs":   correlation.Logs,
			},
			Description: "Alerts and application logs overlap in the same investigation window",
		})
	}
	if correlation.HasRestartLink {
		signals = append(signals, Signal{
			Module:     "restart_burst",
			Kind:       "restart_correlation",
			Confidence: boundedConfidence(correlation.Restarts+correlation.Anomalies+correlation.Logs, 4),
			EventCount: correlation.Restarts,
			Labels: map[string]any{
				"restarts":  correlation.Restarts,
				"anomalies": correlation.Anomalies,
				"logs":      correlation.Logs,
			},
			Description: "Restart evidence overlaps with anomalies or application logs",
		})
	}
	if correlation.HasTestLink {
		signals = append(signals, Signal{
			Module:     "failed_test_proximity",
			Kind:       "test_correlation",
			Confidence: boundedConfidence(correlation.Tests+correlation.Anomalies+correlation.Alerts, 4),
			EventCount: correlation.Tests,
			Labels: map[string]any{
				"tests":     correlation.Tests,
				"anomalies": correlation.Anomalies,
				"alerts":    correlation.Alerts,
			},
			Description: "Test evidence overlaps with anomalies, alerts, or degraded metrics",
		})
	}
	return signals
}

