// users

CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    uuid VARCHAR(36) NOT NULL,
    email varchar(256) NOT NULL,
    password varchar(256) NOT NULL,
    token text NULL,
    refresh_token text NULL,
    expired_at timestamp NULL,
    created_at timestamp NOT NULL,
    CONSTRAINT chk_users_email_not_blank CHECK (btrim(email) <> '')
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_users_email_lower
    ON users (lower(btrim(email)));

CREATE UNIQUE INDEX idx_uq_users_uuid ON users(uuid);

// news_category
CREATE TABLE IF NOT EXISTS news_categories (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code        VARCHAR(64) NOT NULL UNIQUE,
    name        VARCHAR(150) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    is_paid     BOOLEAN NOT NULL DEFAULT false,
    price       BIGINT NOT NULL DEFAULT 0,
    CONSTRAINT chk_news_categories_code_not_blank CHECK (btrim(code) <> '')
);

CREATE INDEX IF NOT EXISTS idx_news_category_id_published_at ON news (category_id, published_at DESC);


CREATE EXTENSION IF NOT EXISTS pgcrypto;

// news
CREATE TABLE IF NOT EXISTS news (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    uuid         UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE,
    category_id  BIGINT NOT NULL,
    short_text   TEXT NOT NULL,
    body         TEXT NOT NULL,
    published_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT fk_news_category FOREIGN KEY (category_id) REFERENCES news_categories (id) ON UPDATE CASCADE ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_news_category_published_at
    ON news (category, published_at DESC);

// subscriptions
CREATE TABLE IF NOT EXISTS subscriptions (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id       BIGINT,
    session_id    UUID,
    category_id   BIGINT NOT NULL,
    subscribed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    last_charged_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    CONSTRAINT fk_subscriptions_user
        FOREIGN KEY (user_id)
        REFERENCES users (id)
        ON DELETE CASCADE,
    CONSTRAINT fk_subscriptions_category
        FOREIGN KEY (category_id)
        REFERENCES news_categories (id)
        ON DELETE RESTRICT,
    CONSTRAINT uq_subscriptions_user_category
        UNIQUE (user_id, category_id),
    CONSTRAINT chk_subscriptions_status 
        CHECK (status IN ('ACTIVE', 'SUSPENDED', 'PENDING_PAYMENT'))
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_subscriptions_session_category
    ON subscriptions (session_id, category_id)
    WHERE session_id IS NOT NULL AND user_id IS NULL;

CREATE INDEX IF NOT EXISTS idx_subscriptions_category_id
    ON subscriptions (category_id);

// balance
CREATE TABLE IF NOT EXISTS balance (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id       BIGINT NOT NULL,
    operation     VARCHAR(32) NOT NULL,
    amount        BIGINT NOT NULL,
    balance_after BIGINT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT fk_balance_user
        FOREIGN KEY (user_id)
        REFERENCES users (id)
        ON DELETE RESTRICT,
    CONSTRAINT chk_balance_operation
        CHECK (operation IN ('deposit', 'subscription_charge', 'refund')),
    CONSTRAINT chk_balance_amount_positive
        CHECK (amount > 0),
    CONSTRAINT chk_balance_after_non_negative
        CHECK (balance_after >= 0)
);

CREATE INDEX IF NOT EXISTS idx_balance_user_created_at
    ON balance (user_id, created_at DESC, id DESC);

