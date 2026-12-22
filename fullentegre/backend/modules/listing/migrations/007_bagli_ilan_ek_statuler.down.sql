-- ROL:     DRIVEN ADAPTER
--          007'nin geri alınması.
-- KALIP:   -

ALTER TABLE listing.channel_publications
    DROP COLUMN IF EXISTS extra_statuses;
