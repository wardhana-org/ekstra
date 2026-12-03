-- A user may own zero or one platform, regardless of visibility or status.
-- Existing duplicate owners must be resolved before this migration can succeed.
ALTER TABLE platforms
    ADD CONSTRAINT uq_platforms_owner_user_id UNIQUE (owner_user_id);

-- The unique constraint supplies an index on the same column.
DROP INDEX IF EXISTS idx_platforms_owner_user_id;
