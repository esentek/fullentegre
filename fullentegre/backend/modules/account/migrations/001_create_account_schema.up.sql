CREATE SCHEMA IF NOT EXISTS account;

CREATE TABLE account.platform_connections (
    id          UUID            PRIMARY KEY,
    business_partner_id    UUID            NOT NULL,
    platform    VARCHAR         NOT NULL,
    credentials BYTEA           NOT NULL,
    status      VARCHAR         NOT NULL DEFAULT 'untested',
    created_at  TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ     NOT NULL DEFAULT now()
);

-- Bir taraf × bir platform = tek bağlantı.
CREATE UNIQUE INDEX uq_connections_party_platform
    ON account.platform_connections (business_partner_id, platform);
