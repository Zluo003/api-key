-- Async multimodal generation tasks (video / audio / image)
CREATE TABLE IF NOT EXISTS async_media_tasks (
    id BIGSERIAL PRIMARY KEY,
    task_id VARCHAR(64) NOT NULL UNIQUE,
    upstream_task_id VARCHAR(128) NOT NULL DEFAULT '',
    idempotency_key VARCHAR(255),
    media_type VARCHAR(16) NOT NULL,
    platform VARCHAR(50) NOT NULL,
    model VARCHAR(128) NOT NULL,
    upstream_model VARCHAR(128) NOT NULL DEFAULT '',
    user_id BIGINT NOT NULL,
    api_key_id BIGINT NOT NULL DEFAULT 0,
    group_id BIGINT,
    account_id BIGINT,
    status VARCHAR(32) NOT NULL DEFAULT 'queued',
    progress INTEGER NOT NULL DEFAULT 0,
    request_endpoint VARCHAR(128) NOT NULL DEFAULT '',
    request_summary JSONB NOT NULL DEFAULT '{}'::jsonb,
    has_video_input BOOLEAN NOT NULL DEFAULT FALSE,
    input_video_duration_seconds DECIMAL(12,3) NOT NULL DEFAULT 0,
    input_image_count INTEGER NOT NULL DEFAULT 0,
    requested_duration_seconds INTEGER NOT NULL DEFAULT 0,
    actual_duration_seconds DECIMAL(12,3) NOT NULL DEFAULT 0,
    billing_seconds INTEGER NOT NULL DEFAULT 0,
    billing_rule VARCHAR(32) NOT NULL DEFAULT '',
    unit_price DECIMAL(20,8) NOT NULL DEFAULT 0,
    rate_multiplier DECIMAL(10,4) NOT NULL DEFAULT 1.0,
    hold_amount DECIMAL(20,8) NOT NULL DEFAULT 0,
    actual_cost DECIMAL(20,8) NOT NULL DEFAULT 0,
    billing_status VARCHAR(20) NOT NULL DEFAULT 'none',
    delivery_mode VARCHAR(32) NOT NULL DEFAULT 'passthrough',
    artifact_urls JSONB NOT NULL DEFAULT '[]'::jsonb,
    upstream_artifact_urls JSONB NOT NULL DEFAULT '[]'::jsonb,
    upstream_response JSONB,
    error_code VARCHAR(128) NOT NULL DEFAULT '',
    error_message TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS async_media_tasks_task_id_uq
    ON async_media_tasks (task_id);

CREATE UNIQUE INDEX IF NOT EXISTS async_media_tasks_user_idempotency_key_uq
    ON async_media_tasks (user_id, idempotency_key)
    WHERE idempotency_key IS NOT NULL AND idempotency_key <> '';

CREATE INDEX IF NOT EXISTS async_media_tasks_status_idx
    ON async_media_tasks (status);

CREATE INDEX IF NOT EXISTS async_media_tasks_status_updated_at_idx
    ON async_media_tasks (status, updated_at);

CREATE INDEX IF NOT EXISTS async_media_tasks_media_type_idx
    ON async_media_tasks (media_type);

CREATE INDEX IF NOT EXISTS async_media_tasks_user_id_created_at_idx
    ON async_media_tasks (user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS async_media_tasks_account_id_idx
    ON async_media_tasks (account_id);

CREATE INDEX IF NOT EXISTS async_media_tasks_created_at_idx
    ON async_media_tasks (created_at DESC);
