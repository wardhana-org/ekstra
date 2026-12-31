ALTER TABLE platforms ADD CONSTRAINT chk_platforms_status
    CHECK (status IN ('active', 'inactive'));
