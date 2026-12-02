ALTER TABLE user_auth_providers
    DROP CONSTRAINT IF EXISTS chk_user_auth_providers_data_shape,
    DROP CONSTRAINT IF EXISTS chk_user_auth_providers_provider_not_blank;
