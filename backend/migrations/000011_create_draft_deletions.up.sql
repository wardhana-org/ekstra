-- Deletion proof survives removal of the contents row and permits version-bound
-- retries without recreating content or removing media/storage.
CREATE TABLE content_draft_deletions (
    content_id BIGINT PRIMARY KEY CHECK (content_id > 0),
    platform_id BIGINT NOT NULL REFERENCES platforms(id) ON DELETE CASCADE,
    deleted_version BIGINT NOT NULL CHECK (deleted_version > 0),
    deleted_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
