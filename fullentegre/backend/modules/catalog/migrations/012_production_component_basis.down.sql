ALTER TABLE catalog.production_components
    DROP CONSTRAINT IF EXISTS ck_production_components_basis_key,
    DROP CONSTRAINT IF EXISTS ck_production_components_basis_kind,
    DROP COLUMN IF EXISTS basis_key,
    DROP COLUMN IF EXISTS basis_kind;
