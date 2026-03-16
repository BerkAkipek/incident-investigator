CREATE TABLE IF NOT EXISTS investigations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title TEXT NOT NULL,
    status TEXT NOT NULL,
    trigger TEXT NOT NULL,

    service TEXT NOT NULL,
    environment TEXT NOT NULL,

    started_at TIMESTAMPTZ NOT NULL,
    ended_at TIMESTAMPTZ,

    time_window_from TIMESTAMPTZ NOT NULL,
    time_window_to TIMESTAMPTZ NOT NULL,

    trigger_event_id UUID,
    correlation_id UUID,
    deployment_id TEXT,

    severity TEXT,
    summary TEXT,
    primary_signal TEXT,
    resolution_reason TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT investigations_status_check
        CHECK (status IN ('open', 'triaging', 'monitoring', 'resolved', 'closed')),

    CONSTRAINT investigations_trigger_check
        CHECK (trigger IN ('anomaly', 'alert', 'deployment', 'test', 'metric', 'manual', 'change', 'infra', 'unknown')),

    CONSTRAINT investigations_environment_check
        CHECK (environment IN ('development', 'staging', 'production')),

    CONSTRAINT investigations_severity_check
        CHECK (severity IS NULL OR severity IN ('debug', 'info', 'warn', 'error', 'fatal')),

    CONSTRAINT investigations_time_window_check
        CHECK (time_window_from <= time_window_to),

    CONSTRAINT investigations_ended_after_started_check
        CHECK (ended_at IS NULL OR ended_at >= started_at),

    CONSTRAINT investigations_trigger_event_fk
        FOREIGN KEY (trigger_event_id)
        REFERENCES events(id)
        ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_investigations_service_environment_started_at
ON investigations (service, environment, started_at DESC);

CREATE INDEX IF NOT EXISTS idx_investigations_status_created_at
ON investigations (status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_investigations_trigger_event_id
ON investigations (trigger_event_id);

CREATE INDEX IF NOT EXISTS idx_investigations_correlation_id
ON investigations (correlation_id);

CREATE INDEX IF NOT EXISTS idx_investigations_deployment_id
ON investigations (deployment_id);

CREATE INDEX IF NOT EXISTS idx_investigations_time_window
ON investigations (time_window_from, time_window_to);
