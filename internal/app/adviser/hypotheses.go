package adviser

import (
	"sort"

	"github.com/BerkAkipek/incident-investigator/internal/app/analysis"
	"github.com/BerkAkipek/incident-investigator/internal/events"
)

func BuildHypothesisCandidates(ctx analysis.Context) []HypothesisCandidate {
	signalIndex := indexSignals(ctx.Signals)
	candidates := make([]HypothesisCandidate, 0, 6)

	if candidate := deploymentRegressionCandidate(ctx, signalIndex); candidate != nil {
		candidates = append(candidates, *candidate)
	}
	if candidate := infraFailureCandidate(ctx, signalIndex); candidate != nil {
		candidates = append(candidates, *candidate)
	}
	if candidate := restartInstabilityCandidate(ctx, signalIndex); candidate != nil {
		candidates = append(candidates, *candidate)
	}
	if candidate := errorSpikeCandidate(ctx, signalIndex); candidate != nil {
		candidates = append(candidates, *candidate)
	}
	if candidate := failedTestRolloutCandidate(ctx, signalIndex); candidate != nil {
		candidates = append(candidates, *candidate)
	}
	if candidate := alertCascadeCandidate(ctx, signalIndex); candidate != nil {
		candidates = append(candidates, *candidate)
	}
	if candidate := correlatedAnomalyCandidate(ctx, signalIndex); candidate != nil {
		candidates = append(candidates, *candidate)
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Confidence == candidates[j].Confidence {
			return candidates[i].ID < candidates[j].ID
		}
		return candidates[i].Confidence > candidates[j].Confidence
	})

	return candidates
}

func deploymentRegressionCandidate(ctx analysis.Context, signals map[string]analysis.Signal) *HypothesisCandidate {
	nearby, ok := signals["nearby_deployment"]
	if !ok {
		return nil
	}

	supportingSignals := []string{"nearby_deployment"}
	supportingEventIDs := append([]string{}, nearby.RelatedEventIDs...)
	confidence := nearby.Confidence
	why := "A deployment occurred near the earliest incident evidence."
	boost := 0.0

	if rise, ok := signals["post_deployment_anomaly_rise"]; ok {
		supportingSignals = append(supportingSignals, "post_deployment_anomaly_rise")
		supportingEventIDs = append(supportingEventIDs, rise.RelatedEventIDs...)
		confidence = averageConfidence(confidence, rise.Confidence)
		boost += 0.05
		why = "A deployment occurred near the earliest incident evidence and anomaly intensity increased afterward."
	}
	if linked, ok := signals["deployment_linked"]; ok {
		supportingSignals = append(supportingSignals, "deployment_linked")
		supportingEventIDs = append(supportingEventIDs, linked.RelatedEventIDs...)
		confidence = averageConfidence(confidence, linked.Confidence)
		boost += 0.05
	}
	confidence += boost
	if confidence > 0.99 {
		confidence = 0.99
	}

	return &HypothesisCandidate{
		ID:                 "deployment_regression",
		Kind:               "deployment_regression",
		Title:              "Recent deployment introduced the incident",
		Confidence:         confidence,
		Category:           HypothesisCategoryDeployment,
		Why:                why,
		SupportingSignals:  dedupeStrings(supportingSignals),
		SupportingEventIDs: dedupeStrings(supportingEventIDs),
	}
}

func infraFailureCandidate(ctx analysis.Context, signals map[string]analysis.Signal) *HypothesisCandidate {
	if ctx.Summary.HighestSeverity == nil || *ctx.Summary.HighestSeverity != events.SeverityFatal {
		return nil
	}
	restartSignal, hasRestart := signals["restart_burst"]
	if !hasRestart && ctx.Correlation.Restarts == 0 {
		return nil
	}

	confidence := 0.75
	supportingSignals := []string{}
	supportingEventIDs := []string{}
	if hasRestart {
		confidence = averageConfidence(confidence, restartSignal.Confidence)
		supportingSignals = append(supportingSignals, "restart_burst")
		supportingEventIDs = append(supportingEventIDs, restartSignal.RelatedEventIDs...)
	}
	if correlated, ok := signals["restart_correlation"]; ok {
		confidence = averageConfidence(confidence, correlated.Confidence)
		supportingSignals = append(supportingSignals, "restart_correlation")
		supportingEventIDs = append(supportingEventIDs, correlated.RelatedEventIDs...)
	}

	return &HypothesisCandidate{
		ID:                 "infra_failure",
		Kind:               "infra_failure",
		Title:              "Infrastructure instability contributed to the incident",
		Confidence:         confidence,
		Category:           HypothesisCategoryInfra,
		Why:                "Fatal severity and restart evidence indicate infrastructure or platform instability.",
		SupportingSignals:  dedupeStrings(supportingSignals),
		SupportingEventIDs: dedupeStrings(supportingEventIDs),
	}
}

func restartInstabilityCandidate(_ analysis.Context, signals map[string]analysis.Signal) *HypothesisCandidate {
	restartBurst, ok := signals["restart_burst"]
	if !ok {
		return nil
	}

	supportingSignals := []string{"restart_burst"}
	supportingEventIDs := append([]string{}, restartBurst.RelatedEventIDs...)
	confidence := restartBurst.Confidence
	why := "Restart events clustered inside a short time window."

	if correlated, ok := signals["restart_correlation"]; ok {
		supportingSignals = append(supportingSignals, "restart_correlation")
		supportingEventIDs = append(supportingEventIDs, correlated.RelatedEventIDs...)
		confidence = averageConfidence(confidence, correlated.Confidence)
		why = "Restart events clustered and overlapped with anomalies or application logs."
	}

	return &HypothesisCandidate{
		ID:                 "restart_instability",
		Kind:               "restart_instability",
		Title:              "Restart instability is amplifying the incident",
		Confidence:         confidence,
		Category:           HypothesisCategoryRestart,
		Why:                why,
		SupportingSignals:  dedupeStrings(supportingSignals),
		SupportingEventIDs: dedupeStrings(supportingEventIDs),
	}
}

func errorSpikeCandidate(ctx analysis.Context, signals map[string]analysis.Signal) *HypothesisCandidate {
	spike, ok := signals["error_spike"]
	if !ok {
		return nil
	}

	confidence := spike.Confidence
	if ctx.Summary.HighestSeverity != nil && *ctx.Summary.HighestSeverity == events.SeverityFatal {
		confidence = averageConfidence(confidence, 0.95)
	}

	return &HypothesisCandidate{
		ID:                 "error_spike",
		Kind:               "error_spike",
		Title:              "Application errors spiked during the incident window",
		Confidence:         confidence,
		Category:           HypothesisCategoryErrors,
		Why:                "High-severity errors clustered into a short window during the incident.",
		SupportingSignals:  []string{"error_spike"},
		SupportingEventIDs: dedupeStrings(spike.RelatedEventIDs),
	}
}

func failedTestRolloutCandidate(ctx analysis.Context, signals map[string]analysis.Signal) *HypothesisCandidate {
	testSignal, ok := signals["failed_test_near_incident"]
	if !ok {
		return nil
	}

	supportingSignals := []string{"failed_test_near_incident"}
	supportingEventIDs := append([]string{}, testSignal.RelatedEventIDs...)
	confidence := testSignal.Confidence
	why := "Failed tests appeared shortly before the incident trigger."

	if ctx.Summary.CandidateDeployment != nil {
		why = "Failed tests appeared shortly before the incident trigger and a nearby deployment was identified."
	}
	if correlated, ok := signals["test_correlation"]; ok {
		supportingSignals = append(supportingSignals, "test_correlation")
		supportingEventIDs = append(supportingEventIDs, correlated.RelatedEventIDs...)
		confidence = averageConfidence(confidence, correlated.Confidence)
	}

	return &HypothesisCandidate{
		ID:                 "failed_test_rollout_link",
		Kind:               "failed_test_rollout_link",
		Title:              "Failed tests signaled the incident before impact",
		Confidence:         confidence,
		Category:           HypothesisCategoryTests,
		Why:                why,
		SupportingSignals:  dedupeStrings(supportingSignals),
		SupportingEventIDs: dedupeStrings(supportingEventIDs),
	}
}

func alertCascadeCandidate(_ analysis.Context, signals map[string]analysis.Signal) *HypothesisCandidate {
	cluster, hasCluster := signals["alert_cluster"]
	logLink, hasLogLink := signals["alert_log_correlation"]
	if !hasCluster && !hasLogLink {
		return nil
	}

	confidence := 0.7
	supportingSignals := []string{}
	supportingEventIDs := []string{}
	why := "Alert evidence clustered during the incident window."
	if hasCluster {
		confidence = cluster.Confidence
		supportingSignals = append(supportingSignals, "alert_cluster")
		supportingEventIDs = append(supportingEventIDs, cluster.RelatedEventIDs...)
	}
	if hasLogLink {
		confidence = averageConfidence(confidence, logLink.Confidence)
		supportingSignals = append(supportingSignals, "alert_log_correlation")
		supportingEventIDs = append(supportingEventIDs, logLink.RelatedEventIDs...)
		why = "Alert evidence clustered and overlapped with application log activity."
	}

	return &HypothesisCandidate{
		ID:                 "alert_cascade",
		Kind:               "alert_cascade",
		Title:              "Alerting cascaded from application symptoms",
		Confidence:         confidence,
		Category:           HypothesisCategoryAlerting,
		Why:                why,
		SupportingSignals:  dedupeStrings(supportingSignals),
		SupportingEventIDs: dedupeStrings(supportingEventIDs),
	}
}

func correlatedAnomalyCandidate(ctx analysis.Context, signals map[string]analysis.Signal) *HypothesisCandidate {
	group, hasGroup := signals["correlation_group"]
	if !hasGroup && ctx.Correlation.Anomalies == 0 {
		return nil
	}

	confidence := 0.65
	supportingSignals := []string{}
	supportingEventIDs := []string{}
	if hasGroup {
		confidence = group.Confidence
		supportingSignals = append(supportingSignals, "correlation_group")
		supportingEventIDs = append(supportingEventIDs, group.RelatedEventIDs...)
	}
	if linked, ok := signals["correlation_linked"]; ok {
		confidence = averageConfidence(confidence, linked.Confidence)
		supportingSignals = append(supportingSignals, "correlation_linked")
		supportingEventIDs = append(supportingEventIDs, linked.RelatedEventIDs...)
	}

	return &HypothesisCandidate{
		ID:                 "correlated_anomaly",
		Kind:               "correlated_anomaly",
		Title:              "Correlated anomaly evidence points to a shared incident path",
		Confidence:         confidence,
		Category:           HypothesisCategoryAnomaly,
		Why:                "Multiple incident events share correlation evidence and anomaly activity.",
		SupportingSignals:  dedupeStrings(supportingSignals),
		SupportingEventIDs: dedupeStrings(supportingEventIDs),
	}
}

func indexSignals(signals []analysis.Signal) map[string]analysis.Signal {
	index := make(map[string]analysis.Signal, len(signals))
	for _, signal := range signals {
		index[signal.Kind] = signal
	}
	return index
}

func averageConfidence(values ...float64) float64 {
	if len(values) == 0 {
		return 0
	}
	total := 0.0
	for _, value := range values {
		total += value
	}
	return total / float64(len(values))
}

func dedupeStrings(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}
