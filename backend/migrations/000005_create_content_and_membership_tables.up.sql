CREATE TABLE IF NOT EXISTS contents (
    id BIGSERIAL PRIMARY KEY,
    platform_id BIGINT NOT NULL REFERENCES platforms(id) ON DELETE CASCADE,
    created_by_user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    updated_by_user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    content_type VARCHAR(30) NOT NULL,
    title VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL,
    summary TEXT,
    status VARCHAR(30) NOT NULL DEFAULT 'DRAFT',
    scheduled_for TIMESTAMPTZ,
    published_at TIMESTAMPTZ,
    archived_at TIMESTAMPTZ,
    version BIGINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_contents_platform_slug UNIQUE (platform_id, slug),
    CONSTRAINT uq_contents_platform_id_id UNIQUE (platform_id, id),
    CONSTRAINT chk_contents_type CHECK (
        content_type IN ('ARTICLE', 'VIDEO', 'IMAGE', 'DOCUMENT', 'MIXED')
    ),
    CONSTRAINT chk_contents_status CHECK (
        status IN ('DRAFT', 'SCHEDULED', 'PUBLISHED', 'UNPUBLISHED', 'ARCHIVED')
    ),
    CONSTRAINT chk_contents_title_not_blank CHECK (BTRIM(title) <> ''),
    CONSTRAINT chk_contents_slug_not_blank CHECK (BTRIM(slug) <> ''),
    CONSTRAINT chk_contents_version_positive CHECK (version > 0),
    CONSTRAINT chk_contents_scheduled_at CHECK (
        status <> 'SCHEDULED' OR scheduled_for IS NOT NULL
    ),
    CONSTRAINT chk_contents_published_at CHECK (
        status <> 'PUBLISHED' OR published_at IS NOT NULL
    ),
    CONSTRAINT chk_contents_archived_at CHECK (
        status <> 'ARCHIVED' OR archived_at IS NOT NULL
    )
);

CREATE TABLE IF NOT EXISTS content_bodies (
    id BIGSERIAL PRIMARY KEY,
    content_id BIGINT NOT NULL UNIQUE REFERENCES contents(id) ON DELETE CASCADE,
    body_format VARCHAR(30) NOT NULL,
    body_text TEXT,
    body_json JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT chk_content_bodies_format CHECK (
        body_format IN ('MARKDOWN', 'RICH_TEXT', 'STRUCTURED')
    ),
    CONSTRAINT chk_content_bodies_payload CHECK (
        (
            body_format = 'MARKDOWN'
            AND body_text IS NOT NULL
            AND body_json IS NULL
        )
        OR
        (
            body_format IN ('RICH_TEXT', 'STRUCTURED')
            AND body_text IS NULL
            AND body_json IS NOT NULL
            AND JSONB_TYPEOF(body_json) IN ('object', 'array')
        )
    )
);

CREATE TABLE IF NOT EXISTS media_assets (
    id BIGSERIAL PRIMARY KEY,
    platform_id BIGINT NOT NULL REFERENCES platforms(id) ON DELETE CASCADE,
    uploaded_by_user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    media_kind VARCHAR(30) NOT NULL,
    original_filename VARCHAR(512) NOT NULL,
    mime_type VARCHAR(255) NOT NULL,
    byte_size BIGINT,
    status VARCHAR(30) NOT NULL DEFAULT 'PENDING_UPLOAD',
    storage_provider VARCHAR(50),
    storage_bucket VARCHAR(255),
    original_object_key TEXT UNIQUE,
    provider_checksum_algorithm VARCHAR(50),
    provider_checksum TEXT,
    sha256_checksum CHAR(64),
    width INTEGER,
    height INTEGER,
    duration_ms BIGINT,
    page_count INTEGER,
    metadata JSONB NOT NULL DEFAULT '{}'::JSONB,
    failure_code VARCHAR(100),
    ready_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_media_assets_platform_id_id UNIQUE (platform_id, id),
    CONSTRAINT chk_media_assets_kind CHECK (
        media_kind IN ('VIDEO', 'IMAGE', 'DOCUMENT', 'AUDIO', 'OTHER')
    ),
    CONSTRAINT chk_media_assets_status CHECK (
        status IN (
            'PENDING_UPLOAD',
            'UPLOADING',
            'COMPLETING',
            'QUEUED',
            'PROCESSING',
            'RETRYING',
            'READY',
            'FAILED',
            'DELETED'
        )
    ),
    CONSTRAINT chk_media_assets_filename_not_blank CHECK (
        BTRIM(original_filename) <> ''
    ),
    CONSTRAINT chk_media_assets_mime_type_not_blank CHECK (BTRIM(mime_type) <> ''),
    CONSTRAINT chk_media_assets_byte_size CHECK (byte_size IS NULL OR byte_size >= 0),
    CONSTRAINT chk_media_assets_width CHECK (width IS NULL OR width > 0),
    CONSTRAINT chk_media_assets_height CHECK (height IS NULL OR height > 0),
    CONSTRAINT chk_media_assets_duration CHECK (duration_ms IS NULL OR duration_ms >= 0),
    CONSTRAINT chk_media_assets_page_count CHECK (page_count IS NULL OR page_count > 0),
    CONSTRAINT chk_media_assets_metadata CHECK (JSONB_TYPEOF(metadata) = 'object'),
    CONSTRAINT chk_media_assets_sha256 CHECK (
        sha256_checksum IS NULL OR sha256_checksum ~ '^[0-9A-Fa-f]{64}$'
    ),
    CONSTRAINT chk_media_assets_ready_at CHECK (
        status <> 'READY' OR ready_at IS NOT NULL
    ),
    CONSTRAINT chk_media_assets_failure_code CHECK (
        status <> 'FAILED' OR failure_code IS NOT NULL
    ),
    CONSTRAINT chk_media_assets_deleted_at CHECK (
        status <> 'DELETED' OR deleted_at IS NOT NULL
    )
);

CREATE TABLE IF NOT EXISTS content_assets (
    id BIGSERIAL PRIMARY KEY,
    platform_id BIGINT NOT NULL,
    content_id BIGINT NOT NULL,
    media_asset_id BIGINT NOT NULL,
    asset_role VARCHAR(30) NOT NULL,
    sort_order INTEGER NOT NULL DEFAULT 0,
    is_required BOOLEAN NOT NULL DEFAULT true,
    caption TEXT,
    alt_text TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_content_assets_content
        FOREIGN KEY (platform_id, content_id)
        REFERENCES contents(platform_id, id)
        ON DELETE CASCADE,
    CONSTRAINT fk_content_assets_media_asset
        FOREIGN KEY (platform_id, media_asset_id)
        REFERENCES media_assets(platform_id, id)
        ON DELETE CASCADE,
    CONSTRAINT uq_content_assets_content_media UNIQUE (content_id, media_asset_id),
    CONSTRAINT chk_content_assets_role CHECK (
        asset_role IN (
            'PRIMARY',
            'COVER',
            'THUMBNAIL',
            'GALLERY',
            'INLINE',
            'ATTACHMENT',
            'PREVIEW',
            'TRAILER'
        )
    ),
    CONSTRAINT chk_content_assets_sort_order CHECK (sort_order >= 0)
);

CREATE TABLE IF NOT EXISTS content_access_policies (
    id BIGSERIAL PRIMARY KEY,
    content_id BIGINT NOT NULL UNIQUE REFERENCES contents(id) ON DELETE CASCADE,
    access_mode VARCHAR(40) NOT NULL,
    membership_scope VARCHAR(30) NOT NULL,
    preview_mode VARCHAR(30) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT chk_content_access_policies_access_mode CHECK (
        access_mode IN ('PUBLIC', 'MEMBERS_ONLY', 'PURCHASE_ONLY', 'MEMBERS_OR_PURCHASE')
    ),
    CONSTRAINT chk_content_access_policies_membership_scope CHECK (
        membership_scope IN ('NONE', 'ALL_ACTIVE_TIERS', 'SELECTED_TIERS')
    ),
    CONSTRAINT chk_content_access_policies_preview_mode CHECK (
        preview_mode IN ('NONE', 'METADATA_ONLY', 'EXCERPT', 'PREVIEW_ASSET')
    ),
    CONSTRAINT chk_content_access_policies_membership_combination CHECK (
        (
            access_mode IN ('PUBLIC', 'PURCHASE_ONLY')
            AND membership_scope = 'NONE'
        )
        OR
        (
            access_mode IN ('MEMBERS_ONLY', 'MEMBERS_OR_PURCHASE')
            AND membership_scope IN ('ALL_ACTIVE_TIERS', 'SELECTED_TIERS')
        )
    )
);

CREATE TABLE IF NOT EXISTS membership_tiers (
    id BIGSERIAL PRIMARY KEY,
    platform_id BIGINT NOT NULL REFERENCES platforms(id) ON DELETE CASCADE,
    name VARCHAR(150) NOT NULL,
    slug VARCHAR(150) NOT NULL,
    description TEXT,
    price_minor BIGINT NOT NULL,
    currency CHAR(3) NOT NULL,
    billing_interval VARCHAR(20) NOT NULL,
    billing_interval_count INTEGER NOT NULL DEFAULT 1,
    status VARCHAR(20) NOT NULL DEFAULT 'DRAFT',
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    archived_at TIMESTAMPTZ,
    CONSTRAINT uq_membership_tiers_platform_slug UNIQUE (platform_id, slug),
    CONSTRAINT uq_membership_tiers_platform_id_id UNIQUE (platform_id, id),
    CONSTRAINT chk_membership_tiers_name_not_blank CHECK (BTRIM(name) <> ''),
    CONSTRAINT chk_membership_tiers_slug_not_blank CHECK (BTRIM(slug) <> ''),
    CONSTRAINT chk_membership_tiers_price CHECK (price_minor >= 0),
    CONSTRAINT chk_membership_tiers_currency CHECK (currency ~ '^[A-Z]{3}$'),
    CONSTRAINT chk_membership_tiers_billing_interval CHECK (
        billing_interval = 'MONTH'
    ),
    CONSTRAINT chk_membership_tiers_billing_interval_count CHECK (
        billing_interval_count > 0
    ),
    CONSTRAINT chk_membership_tiers_status CHECK (
        status IN ('DRAFT', 'ACTIVE', 'PAUSED', 'ARCHIVED')
    ),
    CONSTRAINT chk_membership_tiers_sort_order CHECK (sort_order >= 0),
    CONSTRAINT chk_membership_tiers_archived_at CHECK (
        status <> 'ARCHIVED' OR archived_at IS NOT NULL
    )
);

CREATE TABLE IF NOT EXISTS membership_tier_benefits (
    id BIGSERIAL PRIMARY KEY,
    membership_tier_id BIGINT NOT NULL REFERENCES membership_tiers(id) ON DELETE CASCADE,
    description TEXT NOT NULL,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT chk_membership_tier_benefits_description CHECK (
        BTRIM(description) <> ''
    ),
    CONSTRAINT chk_membership_tier_benefits_sort_order CHECK (sort_order >= 0)
);

CREATE TABLE IF NOT EXISTS content_membership_tiers (
    platform_id BIGINT NOT NULL,
    content_id BIGINT NOT NULL,
    membership_tier_id BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (content_id, membership_tier_id),
    CONSTRAINT fk_content_membership_tiers_content
        FOREIGN KEY (platform_id, content_id)
        REFERENCES contents(platform_id, id)
        ON DELETE CASCADE,
    CONSTRAINT fk_content_membership_tiers_tier
        FOREIGN KEY (platform_id, membership_tier_id)
        REFERENCES membership_tiers(platform_id, id)
        ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS content_offers (
    id BIGSERIAL PRIMARY KEY,
    content_id BIGINT NOT NULL UNIQUE REFERENCES contents(id) ON DELETE CASCADE,
    created_by_user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    price_minor BIGINT NOT NULL,
    currency CHAR(3) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'DRAFT',
    access_duration_days INTEGER,
    sale_starts_at TIMESTAMPTZ,
    sale_ends_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    archived_at TIMESTAMPTZ,
    CONSTRAINT chk_content_offers_price CHECK (price_minor > 0),
    CONSTRAINT chk_content_offers_currency CHECK (currency ~ '^[A-Z]{3}$'),
    CONSTRAINT chk_content_offers_status CHECK (
        status IN ('DRAFT', 'ACTIVE', 'PAUSED', 'ARCHIVED')
    ),
    CONSTRAINT chk_content_offers_access_duration CHECK (
        access_duration_days IS NULL OR access_duration_days > 0
    ),
    CONSTRAINT chk_content_offers_sale_range CHECK (
        sale_starts_at IS NULL
        OR sale_ends_at IS NULL
        OR sale_ends_at > sale_starts_at
    ),
    CONSTRAINT chk_content_offers_archived_at CHECK (
        status <> 'ARCHIVED' OR archived_at IS NOT NULL
    )
);

CREATE TABLE IF NOT EXISTS tags (
    id BIGSERIAL PRIMARY KEY,
    platform_id BIGINT NOT NULL REFERENCES platforms(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    slug VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_tags_platform_slug UNIQUE (platform_id, slug),
    CONSTRAINT uq_tags_platform_id_id UNIQUE (platform_id, id),
    CONSTRAINT chk_tags_name_not_blank CHECK (BTRIM(name) <> ''),
    CONSTRAINT chk_tags_slug_not_blank CHECK (BTRIM(slug) <> '')
);

CREATE TABLE IF NOT EXISTS content_tags (
    platform_id BIGINT NOT NULL,
    content_id BIGINT NOT NULL,
    tag_id BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (content_id, tag_id),
    CONSTRAINT fk_content_tags_content
        FOREIGN KEY (platform_id, content_id)
        REFERENCES contents(platform_id, id)
        ON DELETE CASCADE,
    CONSTRAINT fk_content_tags_tag
        FOREIGN KEY (platform_id, tag_id)
        REFERENCES tags(platform_id, id)
        ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_contents_created_by_user_id
    ON contents(created_by_user_id);
CREATE INDEX IF NOT EXISTS idx_contents_updated_by_user_id
    ON contents(updated_by_user_id);
CREATE INDEX IF NOT EXISTS idx_contents_platform_status
    ON contents(platform_id, status);
CREATE INDEX IF NOT EXISTS idx_contents_published_feed
    ON contents(platform_id, published_at DESC)
    WHERE status = 'PUBLISHED';
CREATE INDEX IF NOT EXISTS idx_contents_scheduled_publication
    ON contents(scheduled_for)
    WHERE status = 'SCHEDULED';

CREATE INDEX IF NOT EXISTS idx_media_assets_uploaded_by_user_id
    ON media_assets(uploaded_by_user_id);
CREATE INDEX IF NOT EXISTS idx_media_assets_platform_status
    ON media_assets(platform_id, status);

CREATE INDEX IF NOT EXISTS idx_content_assets_content_sort
    ON content_assets(content_id, sort_order);
CREATE INDEX IF NOT EXISTS idx_content_assets_media_asset_id
    ON content_assets(media_asset_id);
CREATE UNIQUE INDEX IF NOT EXISTS content_assets_one_primary
    ON content_assets(content_id)
    WHERE asset_role = 'PRIMARY';
CREATE UNIQUE INDEX IF NOT EXISTS content_assets_one_cover
    ON content_assets(content_id)
    WHERE asset_role = 'COVER';
CREATE UNIQUE INDEX IF NOT EXISTS content_assets_one_thumbnail
    ON content_assets(content_id)
    WHERE asset_role = 'THUMBNAIL';

CREATE INDEX IF NOT EXISTS idx_membership_tiers_platform_display
    ON membership_tiers(platform_id, status, sort_order);
CREATE INDEX IF NOT EXISTS idx_membership_tier_benefits_tier_sort
    ON membership_tier_benefits(membership_tier_id, sort_order);
CREATE INDEX IF NOT EXISTS idx_content_membership_tiers_tier_id
    ON content_membership_tiers(membership_tier_id);

CREATE INDEX IF NOT EXISTS idx_content_offers_created_by_user_id
    ON content_offers(created_by_user_id);
CREATE INDEX IF NOT EXISTS idx_content_offers_status
    ON content_offers(status);

CREATE INDEX IF NOT EXISTS idx_content_tags_tag_id
    ON content_tags(tag_id);
