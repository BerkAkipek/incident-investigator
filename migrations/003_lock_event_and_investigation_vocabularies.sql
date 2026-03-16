ALTER TABLE events
    DROP CONSTRAINT IF EXISTS type_check;

ALTER TABLE events
    ADD CONSTRAINT type_check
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
        ));

ALTER TABLE investigations
    DROP CONSTRAINT IF EXISTS investigations_trigger_check;

ALTER TABLE investigations
    ADD CONSTRAINT investigations_trigger_check
        CHECK (trigger IN (
            'anomaly',
            'alert',
            'deployment',
            'test',
            'metric',
            'manual',
            'change',
            'infra',
            'unknown'
        ));
