-- 0002_login_attempts_client_ip.up.sql adımını geri alır.

DROP INDEX identity.login_attempts_lookup_idx;

ALTER TABLE identity.login_attempts
    DROP COLUMN client_ip;

CREATE INDEX login_attempts_lookup_idx
    ON identity.login_attempts (first_name, last_name, attempted_at);
