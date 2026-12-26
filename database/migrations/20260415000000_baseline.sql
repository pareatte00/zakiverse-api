CREATE TYPE account_role AS ENUM ('user', 'admin');

CREATE TABLE account (
    id         UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    discord_id VARCHAR(255) NOT NULL UNIQUE,
    username   VARCHAR(50)  NOT NULL UNIQUE,
    email      VARCHAR(255) NOT NULL UNIQUE,
    avatar     VARCHAR(255),
    role       account_role NOT NULL DEFAULT 'user',
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TYPE banner_type AS ENUM ('standard', 'featured');
CREATE TYPE rotation_type AS ENUM ('none', 'weekly', 'monthly');
CREATE TYPE rotation_order_mode AS ENUM ('auto', 'manual');

CREATE TABLE pack_pool (
    id                  UUID                PRIMARY KEY DEFAULT gen_random_uuid(),
    name                VARCHAR(100)        NOT NULL,
    description         TEXT,
    image               VARCHAR(500),
    banner_type         banner_type         NOT NULL DEFAULT 'standard',
    sort_order          INT                 NOT NULL DEFAULT 0,
    is_active           BOOLEAN             NOT NULL DEFAULT FALSE,
    open_at             TIMESTAMPTZ,
    close_at            TIMESTAMPTZ,
    active_count        INT                 NOT NULL DEFAULT 1,
    rotation_type       rotation_type       NOT NULL DEFAULT 'none',
    rotation_day        INT,
    rotation_interval   INT                 NOT NULL DEFAULT 1,
    rotation_hour       INT                 NOT NULL DEFAULT 0,
    rotation_order_mode rotation_order_mode NOT NULL DEFAULT 'auto',
    next_rotation_at    TIMESTAMPTZ,
    last_rotated_at     TIMESTAMPTZ,
    preview_days        INT                 NOT NULL DEFAULT 0,
    created_at          TIMESTAMPTZ         NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ         NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_pack_pool_is_active ON pack_pool(is_active);
CREATE INDEX idx_pack_pool_open_at ON pack_pool(open_at);
CREATE INDEX idx_pack_pool_banner_type ON pack_pool(banner_type);
CREATE INDEX idx_pack_pool_sort_order ON pack_pool(sort_order);
CREATE INDEX idx_pack_pool_next_rotation ON pack_pool(next_rotation_at);

CREATE TABLE anime (
    id          UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    mal_id      INT           NOT NULL UNIQUE,
    title       VARCHAR(255)  NOT NULL,
    synopsis    TEXT,
    cover_image VARCHAR(500),
    created_at  TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE TABLE card_tag (
    id         UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    name       VARCHAR(50)   NOT NULL,
    created_at TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_card_tag_name ON card_tag(LOWER(name));

CREATE TYPE card_rarity AS ENUM ('common', 'uncommon', 'rare', 'epic', 'legendary', 'prismatic');

CREATE TABLE card (
    id         UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    mal_id     INT           NOT NULL,
    anime_id   UUID          NOT NULL REFERENCES anime(id),
    rarity     card_rarity   NOT NULL,
    name       VARCHAR(100)  NOT NULL,
    image      VARCHAR(500)  NOT NULL,
    config     JSONB         NOT NULL DEFAULT '{}',
    tag_id     UUID          NOT NULL REFERENCES card_tag(id),
    favorite   INT           NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_card_anime_id ON card(anime_id);
CREATE INDEX idx_card_rarity ON card(rarity);
CREATE UNIQUE INDEX idx_card_mal_id_tag_id ON card(mal_id, tag_id);

CREATE TABLE account_card (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id  UUID        NOT NULL REFERENCES account(id),
    card_id     UUID        NOT NULL REFERENCES card(id),
    level       INTEGER     NOT NULL DEFAULT 1,
    obtained_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (account_id, card_id),
    CONSTRAINT account_card_level_check CHECK (level >= 1 AND level <= 5)
);

CREATE INDEX idx_account_card_account_id ON account_card(account_id);
CREATE INDEX idx_account_card_card_id ON account_card(card_id);

CREATE TABLE pack (
    id                     UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    code                   VARCHAR(20)   NOT NULL DEFAULT '' UNIQUE,
    name                   VARCHAR(100)  NOT NULL,
    description            TEXT,
    image                  VARCHAR(500)  NOT NULL,
    name_image             VARCHAR(500),
    cards_per_pull         INT           NOT NULL DEFAULT 5,
    sort_order             INT           NOT NULL DEFAULT 0,
    config                 JSONB         NOT NULL DEFAULT '{}',
    pool_id                UUID          REFERENCES pack_pool(id) ON DELETE SET NULL,
    rotation_order         INT,
    last_pool_activated_at TIMESTAMPTZ,
    created_at             TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at             TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE TABLE pack_card (
    id            UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    pack_id       UUID    NOT NULL REFERENCES pack(id) ON DELETE CASCADE,
    card_id       UUID    NOT NULL REFERENCES card(id) ON DELETE CASCADE,
    weight        FLOAT   NOT NULL DEFAULT 1.0,
    is_featured   BOOLEAN NOT NULL DEFAULT FALSE,
    featured_rate FLOAT,
    UNIQUE(pack_id, card_id)
);

CREATE INDEX idx_pack_card_pack_id ON pack_card(pack_id);
CREATE INDEX idx_pack_card_card_id ON pack_card(card_id);
CREATE INDEX idx_pack_pool_id ON pack(pool_id);
CREATE INDEX idx_pack_sort_order ON pack(sort_order);

CREATE TABLE account_pack_pity (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id UUID        NOT NULL REFERENCES account(id),
    pack_id    UUID        NOT NULL REFERENCES pack(id) ON DELETE CASCADE,
    rarity     card_rarity NOT NULL,
    counter    INT         NOT NULL DEFAULT 0,
    UNIQUE(account_id, pack_id, rarity)
);

CREATE INDEX idx_account_pack_pity_account_pack ON account_pack_pity(account_id, pack_id);

CREATE TABLE account_pull_history (
    id          UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id  UUID          NOT NULL REFERENCES account(id),
    pack_id     UUID          NOT NULL REFERENCES pack(id) ON DELETE CASCADE,
    card_id     UUID          NOT NULL REFERENCES card(id),
    rarity      card_rarity   NOT NULL,
    is_pity     BOOLEAN       NOT NULL DEFAULT FALSE,
    is_featured BOOLEAN       NOT NULL DEFAULT FALSE,
    is_new      BOOLEAN       NOT NULL DEFAULT FALSE,
    pulled_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_pull_history_account ON account_pull_history(account_id);
CREATE INDEX idx_pull_history_account_pack ON account_pull_history(account_id, pack_id);

CREATE TABLE account_balance (
    account_id  UUID PRIMARY KEY REFERENCES account(id),
    coin        INTEGER NOT NULL DEFAULT 0,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TYPE check_in_type AS ENUM ('recurring', 'streak', 'calendar');
CREATE TYPE check_in_reset_policy AS ENUM ('rolling', 'daily_reset', 'weekly_reset', 'monthly_reset');

CREATE TABLE check_in_plan (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code            VARCHAR(50) NOT NULL UNIQUE,
    name            VARCHAR(100) NOT NULL,
    description     TEXT,
    type            check_in_type NOT NULL,
    interval        INTEGER NOT NULL,
    max_claims      INTEGER NOT NULL DEFAULT 0,
    rewards         JSONB NOT NULL,
    reset_policy    check_in_reset_policy NOT NULL,
    is_active       BOOLEAN NOT NULL DEFAULT true,
    starts_at       TIMESTAMPTZ,
    ends_at         TIMESTAMPTZ,
    sort_order      INTEGER NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE check_in_record (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id      UUID NOT NULL REFERENCES account(id),
    plan_id         UUID NOT NULL REFERENCES check_in_plan(id),
    claim_count     INTEGER NOT NULL DEFAULT 0,
    streak          INTEGER NOT NULL DEFAULT 0,
    last_claimed    TIMESTAMPTZ,
    reset_at        TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(account_id, plan_id)
);

CREATE INDEX idx_check_in_record_account ON check_in_record(account_id);

CREATE TABLE profile (
    account_id      UUID PRIMARY KEY REFERENCES account(id),
    display_name    VARCHAR(50) NOT NULL,
    bio             TEXT,
    showcase_cards  JSONB NOT NULL DEFAULT '[]',
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_profile_display_name ON profile(display_name);

