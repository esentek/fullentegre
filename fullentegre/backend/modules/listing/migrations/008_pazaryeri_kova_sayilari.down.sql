-- ROL:     DRIVEN ADAPTER
--          008'in geri alınması.
-- KALIP:   -

ALTER TABLE listing.channel_pull_runs
    DROP COLUMN IF EXISTS status_counts;
