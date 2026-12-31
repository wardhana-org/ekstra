-- Original identity deliberately has no contents foreign key: deletion must not
-- erase creation history and allow a retry to recreate the draft.
CREATE TABLE content_draft_creation_requests (
    platform_id BIGINT NOT NULL REFERENCES platforms(id) ON DELETE CASCADE,
    creation_key UUID NOT NULL,
    request_hash CHAR(64) NOT NULL CHECK (request_hash ~ '^[0-9a-f]{64}$'),
    original_content_id BIGINT NOT NULL CHECK (original_content_id > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (platform_id, creation_key)
);

CREATE INDEX idx_contents_video_drafts
    ON contents (platform_id, id DESC)
    WHERE content_type='VIDEO' AND status='DRAFT';
