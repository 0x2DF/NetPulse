CREATE TABLE endpoints (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    url TEXT NOT NULL,
    interval_seconds INTEGER NOT NULL CHECK (interval_seconds > 0),
    enabled BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE check_results (
    id BIGSERIAL PRIMARY KEY,
    endpoint_id UUID NOT NULL REFERENCES endpoints(id) ON DELETE CASCADE,
    checked_at TIMESTAMPTZ NOT NULL,
    latency_ms INTEGER CHECK (latency_ms IS NULL OR latency_ms >= 0),
    status_code INTEGER CHECK (status_code IS NULL OR status_code BETWEEN 100 AND 599),
    success BOOLEAN NOT NULL
);

CREATE TABLE alerts (
    id UUID PRIMARY KEY,
    endpoint_id UUID NOT NULL REFERENCES endpoints(id) ON DELETE CASCADE,
    state TEXT NOT NULL CHECK (state IN ('active', 'resolved')),
    created_at TIMESTAMPTZ NOT NULL,
    resolved_at TIMESTAMPTZ,
    CHECK (
        (state = 'active' AND resolved_at IS NULL)
        OR (state = 'resolved' AND resolved_at IS NOT NULL)
    )
);

CREATE INDEX check_results_endpoint_checked_at_idx
    ON check_results(endpoint_id, checked_at DESC, id DESC);

CREATE INDEX alerts_endpoint_state_idx
    ON alerts(endpoint_id, state);

CREATE INDEX alerts_active_idx
    ON alerts(created_at DESC)
    WHERE state = 'active';
