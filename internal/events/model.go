package events

import "time"

type Severity string

const (
	SeverityDebug Severity = "debug"
	SeverityInfo  Severity = "info"
	SeverityWarn  Severity = "warn"
	SeverityError Severity = "error"
	SeverityFatal Severity = "fatal"
)

type EventType string

const (
	EventTypeAppLog     EventType = "app_log"
	EventTypeAlert      EventType = "alert"
	EventTypeMetric     EventType = "metric"
	EventTypeDeployment EventType = "deployment"
	EventTypeBuild      EventType = "build"
	EventTypeTest       EventType = "test"
	EventTypeInfra      EventType = "infra"
	EventTypePodRestart EventType = "pod_restart"
	EventTypeAnomaly    EventType = "anomaly"
	EventTypeChange     EventType = "change"
	EventTypeUnknown    EventType = "unknown"
)

type Event struct {
	ID            string                 `json:"id"`
	Timestamp     time.Time              `json:"timestamp"`
	Source        string                 `json:"source"`
	Service       string                 `json:"service"`
	Environment   string                 `json:"environment"`
	Severity      Severity               `json:"severity"`
	Type          EventType              `json:"type"`
	Message       string                 `json:"message"`
	CorrelationID *string                `json:"correlation_id,omitempty"`
	DeploymentID  *string                `json:"deployment_id,omitempty"`
	ParentEventID *string                `json:"parent_event_id,omitempty"`
	Metadata      map[string]interface{} `json:"metadata"`
	CreatedAt     time.Time              `json:"created_at"`
}

type EventFilter struct {
	Service       *string
	Environment   *string
	Severity      *Severity
	Type          *EventType
	CorrelationID *string
	DeploymentID  *string
	From          *time.Time
	To            *time.Time
	Limit         int
	Offset        int
}

const (
	EnvironmentDevelopment = "development"
	EnvironmentStaging     = "staging"
	EnvironmentProduction  = "production"
)

func ValidSeverity(value Severity) bool {
	switch value {
	case SeverityDebug, SeverityInfo, SeverityWarn, SeverityError, SeverityFatal:
		return true
	default:
		return false
	}
}

func ValidEventType(value EventType) bool {
	switch value {
	case EventTypeAppLog, EventTypeAlert, EventTypeMetric, EventTypeDeployment, EventTypeBuild, EventTypeTest, EventTypeInfra, EventTypePodRestart, EventTypeAnomaly, EventTypeChange, EventTypeUnknown:
		return true
	default:
		return false
	}
}

func AllowedSeverities() []Severity {
	return []Severity{
		SeverityDebug,
		SeverityInfo,
		SeverityWarn,
		SeverityError,
		SeverityFatal,
	}
}

func AllowedEventTypes() []EventType {
	return []EventType{
		EventTypeAppLog,
		EventTypeAlert,
		EventTypeMetric,
		EventTypeDeployment,
		EventTypeBuild,
		EventTypeTest,
		EventTypeInfra,
		EventTypePodRestart,
		EventTypeAnomaly,
		EventTypeChange,
		EventTypeUnknown,
	}
}

func ValidEnvironment(value string) bool {
	switch value {
	case EnvironmentDevelopment, EnvironmentStaging, EnvironmentProduction:
		return true
	default:
		return false
	}
}

func AllowedEnvironments() []string {
	return []string{
		EnvironmentDevelopment,
		EnvironmentStaging,
		EnvironmentProduction,
	}
}
