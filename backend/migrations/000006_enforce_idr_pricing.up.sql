DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM membership_tiers
        WHERE currency <> 'IDR'
    ) OR EXISTS (
        SELECT 1
        FROM content_offers
        WHERE currency <> 'IDR'
    ) THEN
        RAISE EXCEPTION
            'Cannot enforce IDR pricing while non-IDR prices exist';
    END IF;
END $$;

ALTER TABLE membership_tiers
    RENAME COLUMN price_minor TO price_amount;

ALTER TABLE membership_tiers
    RENAME CONSTRAINT chk_membership_tiers_price
    TO chk_membership_tiers_price_amount;

ALTER TABLE membership_tiers
    DROP CONSTRAINT chk_membership_tiers_currency,
    ALTER COLUMN currency SET DEFAULT 'IDR';

ALTER TABLE membership_tiers
    ADD CONSTRAINT chk_membership_tiers_currency_idr
    CHECK (currency = 'IDR');

ALTER TABLE content_offers
    RENAME COLUMN price_minor TO price_amount;

ALTER TABLE content_offers
    RENAME CONSTRAINT chk_content_offers_price
    TO chk_content_offers_price_amount;

ALTER TABLE content_offers
    DROP CONSTRAINT chk_content_offers_currency,
    ALTER COLUMN currency SET DEFAULT 'IDR';

ALTER TABLE content_offers
    ADD CONSTRAINT chk_content_offers_currency_idr
    CHECK (currency = 'IDR');
