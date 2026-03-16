package analysis

import "github.com/BerkAkipek/incident-investigator/internal/investigations"

func deploymentSignals(investigation investigations.Investigation, deployment DeploymentInsight) []Signal {
	signals := make([]Signal, 0, 3)
	if deployment.Nearby != nil {
		signals = append(signals, Signal{
			Module:          "deployment_correlation",
			Kind:            "nearby_deployment",
			Confidence:      boundedConfidence(deployment.NearbyEventCount, 5),
			EventCount:      deployment.NearbyEventCount,
			RelatedEventIDs: []string{deployment.Nearby.EventID},
			Labels: map[string]any{
				"deployment_event_id": deployment.Nearby.EventID,
				"anomalies_before":    deployment.AnomaliesBefore,
				"anomalies_after":     deployment.AnomaliesAfter,
			},
			Description: "A deployment was found near the trigger or earliest incident evidence",
		})
	}
	if deployment.IntensityRose && deployment.Nearby != nil {
		signals = append(signals, Signal{
			Module:          "deployment_correlation",
			Kind:            "post_deployment_anomaly_rise",
			Confidence:      boundedConfidence(deployment.AnomaliesAfter, 3),
			EventCount:      deployment.AnomaliesAfter,
			RelatedEventIDs: []string{deployment.Nearby.EventID},
			Labels: map[string]any{
				"anomalies_before": deployment.AnomaliesBefore,
				"anomalies_after":  deployment.AnomaliesAfter,
			},
			Description: "Anomaly evidence increased after the nearby deployment",
		})
	}
	if investigation.DeploymentID != nil {
		related := []string{}
		if deployment.Nearby != nil {
			related = append(related, deployment.Nearby.EventID)
		}
		signals = append(signals, Signal{
			Module:          "deployment_correlation",
			Kind:            "deployment_linked",
			Confidence:      0.9,
			EventCount:      max(1, len(related)),
			RelatedEventIDs: related,
			Labels: map[string]any{
				"deployment_id": *investigation.DeploymentID,
			},
			Description: "Investigation is explicitly linked to a deployment identifier",
		})
	}
	return signals
}

