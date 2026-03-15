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
	EventTypeDeployment EventType = "deployment"
	EventTypeTest       EventType = "test"
	EventTypeInfra      EventType = "infra"
	EventTypeAlert      EventType = "alert"
	EventTypePodRestart EventType = "pod_restart"
	EventTypeBuild      EventType = "build"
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
	Service     *string
	Environment *string
	Severity    *Severity
	Type        *EventType
	From        *time.Time
	To          *time.Time
	Limit       int
	Offset      int
}
