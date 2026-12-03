CREATE INDEX IF NOT EXISTS idx_platforms_owner_user_id ON platforms(owner_user_id);

ALTER TABLE platforms
    DROP CONSTRAINT IF EXISTS uq_platforms_owner_user_id;
