-- 0001_identity.up.sql'in geri alınması. Bağımlılık sırası tersten:
-- önce yabancı anahtarla bağlı tablolar, en son şema.

DROP TABLE IF EXISTS identity.activity_log;
DROP TABLE IF EXISTS identity.login_attempts;
DROP TABLE IF EXISTS identity.revoked_tokens;
DROP TABLE IF EXISTS identity.user_permissions;
DROP TABLE IF EXISTS identity.users;
DROP SCHEMA IF EXISTS identity;
