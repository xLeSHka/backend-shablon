-- +goose Up
-- +goose StatementBegin
SELECT 'up SQL query';
CREATE TABLE users
(
    id               UUID PRIMARY KEY,
    email            TEXT        NOT NULL,
    normalized_email text        NOT NULL UNIQUE,
    full_name        TEXT        NOT NULL,
    password_hash    TEXT        NOT NULL,
    role             TEXT        NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL,
    updated_at       TIMESTAMPTZ NOT NULL
);

CREATE TABLE feature_flags
(
    id            UUID PRIMARY KEY,
    key           TEXT        NOT NULL UNIQUE,
    description   TEXT,
    value_type    TEXT        NOT NULL,
    default_value JSONB       NOT NULL ,
    created_at    TIMESTAMPTZ NOT NULL,
    updated_at    TIMESTAMPTZ NOT NULL
);

CREATE TABLE experiments
(
    id               UUID PRIMARY KEY,
    owner_id         UUID        NOT NULL REFERENCES users (id),
    flag_key         TEXT        NOT NULL REFERENCES feature_flags (key),
    description      TEXT,
    name             TEXT        NOT NULL,
    status           TEXT        NOT NULL DEFAULT 'draft',
    seed             TEXT        NOT NULL,
    version          INT         NOT NULL DEFAULT 1,
    targeting        TEXT,
    layer_id         TEXT,
    layer_start      INT,
    layer_end        INT,
    audience_percent INT         NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL,
    updated_at       TIMESTAMPTZ NOT NULL
);


CREATE INDEX idx_experiments_layer ON experiments (layer_id, status) WHERE status = 'running' OR status = 'active';

CREATE UNIQUE INDEX idx_one_active_experiment_per_flag
    ON experiments (flag_key) WHERE status IN ('running', 'paused');

CREATE TABLE experiment_versions
(
    id              UUID PRIMARY KEY,
    experiment_id   UUID        NOT NULL REFERENCES experiments (id),
    version         INT         NOT NULL,
    status          TEXT        NOT NULL,
    changed_by      UUID        NOT NULL REFERENCES users (id),
    changed_at      TIMESTAMPTZ NOT NULL,
    config_snapshot JSONB       NOT NULL,
    change_reason   TEXT
);
CREATE TABLE experiment_variants
(
    id            UUID PRIMARY KEY,
    experiment_id UUID  NOT NULL REFERENCES experiments (id),
    name          TEXT  NOT NULL,
    value         JSONB NOT NULL,
    weight        INT   NOT NULL,
    is_control    BOOLEAN,
    UNIQUE (experiment_id, name)
);

CREATE TABLE experimenter_approval_group
(
    experimenter_id    UUID PRIMARY KEY REFERENCES users (id),
    approval_threshold INT         NOT NULL,
    created_at         TIMESTAMPTZ NOT NULL,
    updated_at         TIMESTAMPTZ NOT NULL
);
CREATE TABLE experimenter_allowed_approvers
(
    experimenter_id UUID NOT NULL REFERENCES experimenter_approval_group (experimenter_id),
    approver_id     UUID NOT NULL  REFERENCES users (id),
    PRIMARY KEY (experimenter_id, approver_id)
);
CREATE TABLE experiment_decisions
(
    experiment_id   UUID NOT NULL REFERENCES experiments (id),
    experimenter_id UUID NOT NULL REFERENCES experimenter_approval_group (experimenter_id),
    approver_id     UUID NOT NULL REFERENCES users (id),

    version         INT         NOT NULL,
    decision        TEXT        NOT NULL,
    comment         TEXT,
    created_at      TIMESTAMPTZ NOT NULL,

    PRIMARY KEY (experiment_id, version, approver_id, decision)
);
CREATE TABLE targeting_fields
(
    field      TEXT PRIMARY KEY,
    field_type TEXT NOT NULL
);
CREATE TABLE event_types
(
    key                 TEXT PRIMARY KEY,
    name                TEXT        NOT NULL,
    description         TEXT,
    requires_exposure   BOOLEAN DEFAULT FALSE,
    required_properties JSONB DEFAULT '[]',
    validation_rules    JSONB DEFAULT '{}',
    is_archived         BOOLEAN              DEFAULT FALSE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE metrics
(
    id                   UUID PRIMARY KEY,
    name                 TEXT        NOT NULL,
    type                 TEXT        NOT NULL,
    numerator_event      TEXT,
    denominator_event    TEXT,
    experiment_id        UUID NOT NULL REFERENCES experiments (id),
    value_property       TEXT,
    percentile           DECIMAL,
    requires_attribution BOOLEAN              DEFAULT TRUE,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE guardrails
(
    id             UUID PRIMARY KEY,
    experiment_id  UUID NOT NULL REFERENCES experiments (id),
    metric_id      UUID NOT NULL REFERENCES metrics (id),
    user_id UUID NOT NULL REFERENCES users(id),
    threshold      DECIMAL NOT NULL,
    direction TEXT NOT NULL,
    enabled BOOL NOT NULL,
    window_seconds INT              NOT NULL,
    action         TEXT             NOT NULL,
    created_at     TIMESTAMPTZ      NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ      NOT NULL DEFAULT NOW()
);
CREATE TABLE guardrail_incidents
(
    id             UUID PRIMARY KEY,
    experiment_id  UUID NOT NULL REFERENCES experiments (id),
    guardrail_id   UUID NOT NULL REFERENCES guardrails (id),
    direction TEXT NOT NULL,
    metric_id      UUID NOT NULL REFERENCES metrics (id),
    triggered_at   TIMESTAMPTZ      NOT NULL,
    metric_value   DECIMAL NOT NULL,
    threshold      DECIMAL NOT NULL,
    action         TEXT             NOT NULL,
    window_seconds INT              NOT NULL,
    variant_name   TEXT
);

CREATE INDEX idx_guardrail_incidents_experiment ON guardrail_incidents (experiment_id, triggered_at);
CREATE INDEX idx_guardrail_incidents_triggered_at ON guardrail_incidents (triggered_at);

CREATE TABLE  notification_rules (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    name TEXT NOT NULL,
    description TEXT,
    enabled BOOLEAN NOT NULL,
    events TEXT[] NOT NULL,
    channels TEXT[] NOT NULL,
    experiment_ids UUID[] ,
    severities TEXT[] ,
    environments TEXT[] ,
    metric_ids UUID[] ,
    recipients JSONB NOT NULL,
    max_notifications INT NOT NULL,
    window_seconds INT NOT NULL,
    priority INT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE experiment_learnings (
    experiment_id UUID PRIMARY KEY REFERENCES experiments(id),

    hypothesis   TEXT        NOT NULL,
    metric_id  UUID        NOT NULL REFERENCES metrics(id),
    result       TEXT        NOT NULL,
    action       TEXT        NOT NULL,
    outcome      TEXT        NOT NULL,
    insights     TEXT,
    layer_id     TEXT,
    flag_key     TEXT        NOT NULL,
    target       TEXT,
    reason TEXT NOT NULL,
    created_by   UUID        NOT NULL REFERENCES users(id),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE experiment_learnings_versions
(
    id UUID PRIMARY KEY,
    experiment_id   UUID        NOT NULL REFERENCES experiments (id),
    changed_by      UUID        NOT NULL REFERENCES users (id),
    changed_at      TIMESTAMPTZ NOT NULL,
    config_snapshot JSONB       NOT NULL,
    change_reason   TEXT
);
CREATE TABLE ramp_plans (
    experiment_id UUID PRIMARY KEY REFERENCES experiments(id),
    user_id UUID NOT NULL REFERENCES users(id),
    enabled BOOLEAN DEFAULT TRUE,
    status TEXT NOT NULL,
    stages JSONB NOT NULL,
    metric_id UUID NOT NULL REFERENCES metrics(id),
    on_guardrail_fail TEXT NOT NULL,
    on_gate_fail TEXT NOT NULL,
    on_dq_fail TEXT NOT NULL,
    min_exposures_total      BIGINT NOT NULL,
    min_exposures_per_variant BIGINT NOT NULL,
    min_minutes_on_stage      INT NOT NULL,
    current_stage INT DEFAULT 0,
    stage_started_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE ramp_decisions (
    id UUID PRIMARY KEY,
    experiment_id UUID NOT NULL REFERENCES ramp_plans(experiment_id),
    stage_from INT NOT NULL,
    stage_to INT,
    action TEXT NOT NULL,
    reason TEXT NOT NULL,
    metric_id UUID REFERENCES metrics(id),
    metric_value DECIMAL,
    decided_by TEXT NOT NULL,
    manual_operator UUID REFERENCES users(id),
    decided_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);





-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
DROP TABLE ramp_decisions;
DROP TABLE ramp_plans;
DROP TABLE experiment_learnings_versions;
DROP TABLE experiment_learnings;
DROP TABLE notifications;
DROP TABLE notification_rules;
DROP TABLE guardrail_incidents;
DROP TABLE guardrails;
DROP TABLE metrics;
DROP TABLE event_types;
DROP TABLE targeting_fields;
DROP TABLE experiment_decisions;
DROP TABLE experimenter_allowed_approvers;
DROP TABLE experimenter_approval_group;
DROP TABLE experiment_variants;
DROP TABLE experiment_versions;
DROP TABLE experiments;
DROP TABLE feature_flags;
DROP TABLE users;
-- +goose StatementEnd
