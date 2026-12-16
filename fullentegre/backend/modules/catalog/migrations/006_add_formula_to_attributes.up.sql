-- Özellik değerinin ÜÇÜNCÜ türü: sistem değişkeni (formül).
--
-- metin  -> toplanmaz, hesaba girmez
-- sayı   -> doğrudan değer
-- formül -> okuma anında HESAPLANIR; sonuç saklanmıyor
--
-- Sonucun saklanmaması bilinçli: formül "başlangıç miktarı × A4 Adedi"
-- diyorsa ve miktar değişirse saklanan sonuç eskir. Kullanıcının istediği
-- şey tam da güncel kalması.
ALTER TABLE catalog.item_attributes
    ADD COLUMN attr_formula JSONB;

-- CHECK yeniden yazılıyor: üçüncü tür eklendi.
ALTER TABLE catalog.item_attributes
    DROP CONSTRAINT ck_item_attributes_value_type;

ALTER TABLE catalog.item_attributes
    ADD CONSTRAINT ck_item_attributes_value_type CHECK (
        (value_type = 'text'    AND attr_number IS NULL
                                AND attr_formula IS NULL)
     OR (value_type = 'number'  AND attr_number IS NOT NULL
                                AND attr_formula IS NULL)
     OR (value_type = 'formula' AND attr_formula IS NOT NULL)
    );
