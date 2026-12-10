CREATE TABLE seller_profiles (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    shop_name       VARCHAR(100) NOT NULL,
    slug            VARCHAR(100) NOT NULL,
    bio             TEXT NOT NULL DEFAULT '',
    city            VARCHAR(100) NOT NULL,
    area            VARCHAR(100) NOT NULL DEFAULT '',
    phone           VARCHAR(30) NOT NULL DEFAULT '',
    offers_pickup   BOOLEAN NOT NULL DEFAULT TRUE,
    offers_delivery BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT seller_profiles_user_id_key UNIQUE (user_id),
    CONSTRAINT seller_profiles_slug_key UNIQUE (slug),
    CONSTRAINT seller_profiles_fulfillment_check CHECK (offers_pickup OR offers_delivery)
);

CREATE INDEX seller_profiles_city_idx ON seller_profiles (LOWER(city));