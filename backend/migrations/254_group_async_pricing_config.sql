ALTER TABLE groups
    ADD COLUMN IF NOT EXISTS async_pricing_config JSONB;

COMMENT ON COLUMN groups.async_pricing_config IS
    'Group-level pricing and billing duration rules for async_video / async_audio / async_image groups, with optional per-model overrides';
