-- Hesap kilidi (ad-soyad, istemci IP) çifti başına hesaplanır (ADR-0036
-- kural 4). Yalnız ad-soyad başına kilit, adı bilen herkesin gerçek
-- kullanıcıyı başka bir yerden kilitlemesine izin veriyordu.
-- Eski satırların IP'si bilinmiyor; boş dize olarak kalırlar ve yeni
-- denemelerle hiçbir çifte denk gelmezler.
-- Bu adım geri alınabilir: eşi 0002_login_attempts_client_ip.down.sql.

ALTER TABLE identity.login_attempts
    ADD COLUMN client_ip text NOT NULL DEFAULT '';

DROP INDEX identity.login_attempts_lookup_idx;

CREATE INDEX login_attempts_lookup_idx
    ON identity.login_attempts (first_name, last_name, client_ip, attempted_at);
