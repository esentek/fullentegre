-- identity modülünün şeması ve tabloları (ADR-0016 şema ayrımı).
-- Bu adım geri alınabilir: eşi 0001_identity.down.sql.

CREATE SCHEMA IF NOT EXISTS identity;

-- users: uygulamaya giren kişiler. Satıcıya bağlı değil (tek kurulumun
-- kendi çalışanları), o yüzden seller_id yok.
-- id kod tarafında üretilir (ADR-0009), DB varsayılanı yok.
-- Şifre pbkdf2 ile özütlenir: tuz + özüt + tur sayısı ayrı sütunlarda saklanır
-- (ADR-0022, ADR-0036 kural 1). Düz metin şifre tutulmaz.
CREATE TABLE identity.users (
    id            uuid PRIMARY KEY,
    first_name    text NOT NULL,
    last_name     text NOT NULL,
    salt          bytea NOT NULL,
    password_hash bytea NOT NULL,
    iterations    integer NOT NULL,
    role          text NOT NULL,
    is_active     boolean NOT NULL DEFAULT true,
    created_at    timestamptz NOT NULL DEFAULT now(),
    -- Giriş ad + soyadla yapıldığı için bu çift benzersiz olmak zorunda.
    CONSTRAINT users_name_unique UNIQUE (first_name, last_name)
);

-- user_permissions: kullanıcının etkin panel izinleri. Rol varsayılanından
-- türetilir, admin tek tek değiştirebilir (ADR-0038).
CREATE TABLE identity.user_permissions (
    user_id        uuid NOT NULL REFERENCES identity.users(id) ON DELETE CASCADE,
    permission_key text NOT NULL,
    PRIMARY KEY (user_id, permission_key)
);

-- revoked_tokens: çıkışta iptal edilen jetonların jti değeri. authMiddleware
-- doğrulamadan sonra buraya bakar (ADR-0036 kural 3). Süresi dolanlar temizlenir.
CREATE TABLE identity.revoked_tokens (
    jti        text PRIMARY KEY,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX revoked_tokens_expires_at_idx ON identity.revoked_tokens (expires_at);

-- login_attempts: giriş denemeleri. Hız sınırı ve geçici hesap kilidi bu
-- tablodan hesaplanır (ADR-0036 kural 4). Denenen ad-soyad saklanır; kullanıcı
-- var olmasa bile deneme yazılır. Girilen şifre ASLA saklanmaz.
CREATE TABLE identity.login_attempts (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    first_name   text NOT NULL,
    last_name    text NOT NULL,
    succeeded    boolean NOT NULL,
    attempted_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX login_attempts_lookup_idx
    ON identity.login_attempts (first_name, last_name, attempted_at);

-- activity_log: admin etkinlik görünümünün kaynağı. Başarısız girişler ve
-- kullanıcı işlemleri buraya yazılır (ADR-0036 kural 27). actor_id, işlemi yapan
-- kullanıcı; sistem veya başarısız giriş için boş olabilir.
CREATE TABLE identity.activity_log (
    id       bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    at       timestamptz NOT NULL DEFAULT now(),
    actor_id uuid NULL REFERENCES identity.users(id) ON DELETE SET NULL,
    action   text NOT NULL,
    detail   text NULL
);

CREATE INDEX activity_log_at_idx ON identity.activity_log (at);
