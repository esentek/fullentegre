ALTER TABLE catalog.stock_documents
    DROP CONSTRAINT IF EXISTS ck_stock_documents_entry_source,
    DROP COLUMN IF EXISTS entry_source;
