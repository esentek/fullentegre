DROP INDEX IF EXISTS catalog.ix_channel_publications_external;
DROP INDEX IF EXISTS catalog.ix_channel_publications_partner;

ALTER TABLE catalog.channel_publications DROP COLUMN IF EXISTS raw_state;
ALTER TABLE catalog.channel_publications DROP COLUMN IF EXISTS last_error;
ALTER TABLE catalog.channel_publications DROP COLUMN IF EXISTS external_status_at;
ALTER TABLE catalog.channel_publications DROP COLUMN IF EXISTS external_status;
ALTER TABLE catalog.channel_publications DROP COLUMN IF EXISTS external_id;

DROP INDEX IF EXISTS catalog.ux_channel_publications_target;
ALTER TABLE catalog.channel_publications DROP COLUMN IF EXISTS target_partner_id;
CREATE UNIQUE INDEX ux_channel_publications_variant_channel
    ON catalog.channel_publications (variant_id, channel);
