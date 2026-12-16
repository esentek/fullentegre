DELETE FROM catalog.item_attributes WHERE value_type = 'formula';

ALTER TABLE catalog.item_attributes
    DROP CONSTRAINT ck_item_attributes_value_type;

ALTER TABLE catalog.item_attributes
    ADD CONSTRAINT ck_item_attributes_value_type CHECK (
        (value_type = 'text'   AND attr_number IS NULL)
     OR (value_type = 'number' AND attr_number IS NOT NULL)
    );

ALTER TABLE catalog.item_attributes DROP COLUMN attr_formula;
