DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM user_auth_providers
        WHERE BTRIM(provider) = ''
           OR (
                provider = 'password'
                AND (
                    NULLIF(BTRIM(password_hash), '') IS NULL
                    OR provider_user_id IS NOT NULL
                )
           )
           OR (
                provider <> 'password'
                AND (
                    NULLIF(BTRIM(provider_user_id), '') IS NULL
                    OR password_hash IS NOT NULL
                )
           )
    ) THEN
        RAISE EXCEPTION
            'Cannot enforce authentication provider shape while invalid provider records exist';
    END IF;
END $$;

ALTER TABLE user_auth_providers
    ADD CONSTRAINT chk_user_auth_providers_provider_not_blank
    CHECK (BTRIM(provider) <> ''),
    ADD CONSTRAINT chk_user_auth_providers_data_shape
    CHECK (
        (
            provider = 'password'
            AND NULLIF(BTRIM(password_hash), '') IS NOT NULL
            AND provider_user_id IS NULL
        )
        OR
        (
            provider <> 'password'
            AND NULLIF(BTRIM(provider_user_id), '') IS NOT NULL
            AND password_hash IS NULL
        )
    );
