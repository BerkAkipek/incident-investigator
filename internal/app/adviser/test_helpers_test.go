package adviser

import (
	"time"

	"github.com/BerkAkipek/incident-investigator/internal/app/analysis"
	"github.com/BerkAkipek/incident-investigator/internal/events"
	"github.com/BerkAkipek/incident-investigator/internal/investigations"
)

func adviserFixtureRequest() ChatRequest {
	highest := events.SeverityFatal
	deploymentID := "deploy-42"

	return ChatRequest{
		InvestigationID: "investigation-1",
		UserMessage:     "What should I inspect first?",
		Context: analysis.Context{
			Investigation: investigations.Investigation{
				ID:          "investigation-1",
				Title:       "Billing fatal incident",
				Status:      investigations.StatusOpen,
				Trigger:     investigations.TriggerAlert,
				Service:     "billing-api",
				Environment: events.EnvironmentProduction,
			},
			Events: []events.Event{
				{
					ID:           "event-1",
					Timestamp:    time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC),
					Source:       "grafana",
					Service:      "billing-api",
					Environment:  events.EnvironmentProduction,
					Severity:     events.SeverityError,
					Type:         events.EventTypeAlert,
					Message:      "latency alert",
					DeploymentID: &deploymentID,
				},
			},
			Summary: analysis.Summary{
				TotalEvents:               1,
				HighestSeverity:           &highest,
				StrongestSignalCategories: []string{"deployment", "errors"},
				CandidateDeployment: &analysis.TimelineEntry{
					EventID: "deploy-event",
					RelatedIDs: analysis.RelatedIDs{
						DeploymentID: &deploymentID,
					},
				},
			},
			Correlation: analysis.CorrelationSummary{
				Alerts:          1,
				Tests:           1,
				HasAlertLogLink: true,
			},
			Deployment: analysis.DeploymentInsight{
				Nearby:           &analysis.TimelineEntry{EventID: "deploy-event"},
				NearbyEventCount: 4,
				AnomaliesBefore:  1,
				AnomaliesAfter:   2,
				IntensityRose:    true,
			},
			Timeline: []analysis.TimelineEntry{
				{
					EventID:   "event-1",
					Timestamp: time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC),
					Source:    "grafana",
					Type:      events.EventTypeAlert,
					Severity:  events.SeverityError,
					Message:   "latency alert",
					Importance: analysis.Importance{
						Level: "high",
					},
					RelatedIDs: analysis.RelatedIDs{
						DeploymentID: &deploymentID,
					},
					Service:     "billing-api",
					Environment: events.EnvironmentProduction,
				},
			},
			Signals: []analysis.Signal{
				{Module: "deployment_correlation", Kind: "nearby_deployment", Confidence: 0.94, RelatedEventIDs: []string{"event-1"}},
				{Module: "deployment_correlation", Kind: "deployment_linked", Confidence: 0.9, RelatedEventIDs: []string{"event-1"}},
				{Module: "failed_test_proximity", Kind: "failed_test_near_incident", Confidence: 0.72, RelatedEventIDs: []string{"event-1"}},
			},
		},
		HypothesisCandidates: []HypothesisCandidate{
			{
				ID:                 "deployment_regression",
				Kind:               "deployment_regression",
				Title:              "Recent deployment introduced the incident",
				Confidence:         0.94,
				Category:           HypothesisCategoryDeployment,
				Why:                "A deployment occurred near the earliest incident evidence and anomaly intensity increased afterward.",
				SupportingSignals:  []string{"nearby_deployment", "post_deployment_anomaly_rise"},
				SupportingEventIDs: []string{"event-1"},
			},
			{
				ID:                 "error_spike",
				Kind:               "error_spike",
				Title:              "Application errors spiked during the incident window",
				Confidence:         0.82,
				Category:           HypothesisCategoryErrors,
				Why:                "High-severity errors clustered into a short window during the incident.",
				SupportingSignals:  []string{"error_spike"},
				SupportingEventIDs: []string{"event-1"},
			},
		},
		RecentMessages: []ChatMessage{
			{ID: "msg-1", Role: MessageRoleUser, Content: "What changed after the deployment?"},
			{ID: "msg-2", Role: MessageRoleAssistant, Content: "Deployment evidence is nearby."},
		},
	}
}
