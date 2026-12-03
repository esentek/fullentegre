CREATE SCHEMA IF NOT EXISTS partners;

CREATE TABLE partners.business_partners (
    id            UUID        PRIMARY KEY,
    role          VARCHAR     NOT NULL,
    title         VARCHAR     NOT NULL,
    tax_office    VARCHAR     NOT NULL DEFAULT '',
    tax_number    VARCHAR     NOT NULL DEFAULT '',
    contact_name  VARCHAR     NOT NULL DEFAULT '',
    contact_phone VARCHAR     NOT NULL DEFAULT '',
    contact_email VARCHAR     NOT NULL DEFAULT '',
    address       TEXT        NOT NULL DEFAULT '',
    active        BOOLEAN     NOT NULL DEFAULT true,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Tek sahip kısıtı: role = 'owner' olan en fazla bir satır olabilir.
CREATE UNIQUE INDEX uq_business_partners_owner
    ON partners.business_partners (role) WHERE role = 'owner';

-- Vergi numarası tekil kısıtı: boş olmayan vergi numaraları benzersiz olmalı.
CREATE UNIQUE INDEX uq_business_partners_tax_number
    ON partners.business_partners (tax_number) WHERE tax_number IS NOT NULL AND tax_number != '';
