-- ROL:     DRIVEN ADAPTER
--          006'nın geri alınması.
-- KALIP:   -

ALTER TABLE listing.unlinked_listings
    DROP COLUMN IF EXISTS extra_statuses;
