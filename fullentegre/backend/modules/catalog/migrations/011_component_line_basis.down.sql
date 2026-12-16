ALTER TABLE catalog.component_lines
    DROP CONSTRAINT IF EXISTS ck_component_lines_basis_key,
    DROP CONSTRAINT IF EXISTS ck_component_lines_basis_kind,
    DROP COLUMN IF EXISTS basis_key,
    DROP COLUMN IF EXISTS basis_kind;
