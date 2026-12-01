ALTER TABLE content_offers
    DROP CONSTRAINT chk_content_offers_currency_idr,
    ALTER COLUMN currency DROP DEFAULT;

ALTER TABLE content_offers
    ADD CONSTRAINT chk_content_offers_currency
    CHECK (currency ~ '^[A-Z]{3}$');

ALTER TABLE content_offers
    RENAME CONSTRAINT chk_content_offers_price_amount
    TO chk_content_offers_price;

ALTER TABLE content_offers
    RENAME COLUMN price_amount TO price_minor;

ALTER TABLE membership_tiers
    DROP CONSTRAINT chk_membership_tiers_currency_idr,
    ALTER COLUMN currency DROP DEFAULT;

ALTER TABLE membership_tiers
    ADD CONSTRAINT chk_membership_tiers_currency
    CHECK (currency ~ '^[A-Z]{3}$');

ALTER TABLE membership_tiers
    RENAME CONSTRAINT chk_membership_tiers_price_amount
    TO chk_membership_tiers_price;

ALTER TABLE membership_tiers
    RENAME COLUMN price_amount TO price_minor;
