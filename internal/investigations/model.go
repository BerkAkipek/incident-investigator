package investigations

import (
	"time"

	"github.com/BerkAkipek/incident-investigator/internal/events"
)

type Status string

const (
	StatusOpen       Status = "open"
	StatusTriaging   Status = "triaging"
	StatusMonitoring Status = "monitoring"
	StatusResolved   Status = "resolved"
	StatusClosed     Status = "closed"
)

type Trigger string

const (
	TriggerAnomaly    Trigger = "anomaly"
	TriggerAlert      Trigger = "alert"
	TriggerDeployment Trigger = "deployment"
	TriggerTest       Trigger = "test"
	TriggerMetric     Trigger = "metric"
	TriggerManual     Trigger = "manual"
	TriggerChange     Trigger = "change"
	TriggerInfra      Trigger = "infra"
	TriggerUnknown    Trigger = "unknown"
)

type Investigation struct {
	ID               string           `json:"id"`
	Title            string           `json:"title"`
	Status           Status           `json:"status"`
	Trigger          Trigger          `json:"trigger"`
	Service          string           `json:"service"`
	Environment      string           `json:"environment"`
	StartedAt        time.Time        `json:"started_at"`
	EndedAt          *time.Time       `json:"ended_at,omitempty"`
	TimeWindowFrom   time.Time        `json:"time_window_from"`
	TimeWindowTo     time.Time        `json:"time_window_to"`
	TriggerEventID   *string          `json:"trigger_event_id,omitempty"`
	CorrelationID    *string          `json:"correlation_id,omitempty"`
	DeploymentID     *string          `json:"deployment_id,omitempty"`
	Severity         *events.Severity `json:"severity,omitempty"`
	Summary          *string          `json:"summary,omitempty"`
	PrimarySignal    *string          `json:"primary_signal,omitempty"`
	ResolutionReason *string          `json:"resolution_reason,omitempty"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
}

type Filter struct {
	Service     *string
	Environment *string
	Status      *Status
	Trigger     *Trigger
	From        *time.Time
	To          *time.Time
	Limit       int
	Offset      int
}

func ValidStatus(value Status) bool {
	switch value {
	case StatusOpen, StatusTriaging, StatusMonitoring, StatusResolved, StatusClosed:
		return true
	default:
		return false
	}
}

func AllowedStatuses() []Status {
	return []Status{
		StatusOpen,
		StatusTriaging,
		StatusMonitoring,
		StatusResolved,
		StatusClosed,
	}
}

func ValidTrigger(value Trigger) bool {
	switch value {
	case TriggerAnomaly, TriggerAlert, TriggerDeployment, TriggerTest, TriggerMetric, TriggerManual, TriggerChange, TriggerInfra, TriggerUnknown:
		return true
	default:
		return false
	}
}

func AllowedTriggers() []Trigger {
	return []Trigger{
		TriggerAnomaly,
		TriggerAlert,
		TriggerDeployment,
		TriggerTest,
		TriggerMetric,
		TriggerManual,
		TriggerChange,
		TriggerInfra,
		TriggerUnknown,
	}
}
