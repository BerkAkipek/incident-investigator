CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    timestamp TIMESTAMPTZ NOT NULL,

    source TEXT NOT NULL,
    service TEXT NOT NULL,
    environment TEXT NOT NULL,

    severity TEXT NOT NULL,
    type TEXT NOT NULL,

    message TEXT NOT NULL,

    correlation_id UUID,
    deployment_id TEXT,
    parent_event_id UUID,

    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT severity_check
        CHECK (severity IN ('debug', 'info', 'warn', 'error', 'fatal')),

    CONSTRAINT type_check
        CHECK (type IN (
            'app_log',
            'alert',
            'metric',
            'deployment',
            'build',
            'test',
            'infra',
            'pod_restart',
            'anomaly',
            'change',
            'unknown'
        )),

    CONSTRAINT fk_parent_event
        FOREIGN KEY (parent_event_id)
        REFERENCES events(id)
        ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_events_timestamp
ON events (timestamp DESC);

CREATE INDEX IF NOT EXISTS idx_events_service_timestamp
ON events (service, timestamp DESC);

CREATE INDEX IF NOT EXISTS idx_events_environment_timestamp
ON events (environment, timestamp DESC);

CREATE INDEX IF NOT EXISTS idx_events_severity_timestamp
ON events (severity, timestamp DESC);

CREATE INDEX IF NOT EXISTS idx_events_type_timestamp
ON events (type, timestamp DESC);

CREATE INDEX IF NOT EXISTS idx_events_correlation_id
ON events (correlation_id);

CREATE INDEX IF NOT EXISTS idx_events_deployment_id
ON events (deployment_id);

CREATE INDEX IF NOT EXISTS idx_events_parent_event_id
ON events (parent_event_id);

CREATE INDEX IF NOT EXISTS idx_events_metadata
ON events USING GIN (metadata);
