-- +goose Up
DROP TABLE IF EXISTS notes;
DROP TABLE IF EXISTS guild_settings;

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS description TEXT;

CREATE TABLE guilds (
    id          BIGINT PRIMARY KEY,
    description TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE social_platforms (
    code TEXT PRIMARY KEY
);

INSERT INTO social_platforms (code) VALUES
    ('website'),
    ('discord'),
    ('youtube'),
    ('instagram'),
    ('github'),
    ('x'),
    ('fab');

CREATE TABLE user_socials (
    user_id    BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    platform   TEXT        NOT NULL REFERENCES social_platforms (code) ON DELETE RESTRICT,
    url        TEXT        NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, platform)
);

CREATE TABLE guild_socials (
    guild_id   BIGINT      NOT NULL REFERENCES guilds (id) ON DELETE CASCADE,
    platform   TEXT        NOT NULL REFERENCES social_platforms (code) ON DELETE RESTRICT,
    url        TEXT        NOT NULL,
    updated_by BIGINT      NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (guild_id, platform)
);

CREATE TABLE guild_honeypots (
    guild_id         BIGINT      PRIMARY KEY REFERENCES guilds (id) ON DELETE CASCADE,
    enabled          BOOLEAN     NOT NULL DEFAULT false,
    channel_id       BIGINT      NOT NULL,
    long_member_days INTEGER     NOT NULL DEFAULT 7 CHECK (long_member_days BETWEEN 1 AND 365),
    updated_by       BIGINT      NOT NULL,
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE guild_announcements (
    guild_id   BIGINT      PRIMARY KEY REFERENCES guilds (id) ON DELETE CASCADE,
    channel_id BIGINT      NOT NULL,
    updated_by BIGINT      NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE guild_booster_roles (
    guild_id   BIGINT      PRIMARY KEY REFERENCES guilds (id) ON DELETE CASCADE,
    role_id    BIGINT      NOT NULL,
    updated_by BIGINT      NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE moderation_actions (
    code TEXT PRIMARY KEY
);

INSERT INTO moderation_actions (code) VALUES
    ('delete_message'),
    ('timeout'),
    ('kick'),
    ('ban'),
    ('unban');

CREATE TABLE guild_disabled_moderation_actions (
    guild_id   BIGINT      NOT NULL REFERENCES guilds (id) ON DELETE CASCADE,
    action     TEXT        NOT NULL REFERENCES moderation_actions (code) ON DELETE RESTRICT,
    updated_by BIGINT      NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (guild_id, action)
);

-- +goose Down
DROP TABLE IF EXISTS guild_disabled_moderation_actions;
DROP TABLE IF EXISTS moderation_actions;
DROP TABLE IF EXISTS guild_booster_roles;
DROP TABLE IF EXISTS guild_announcements;
DROP TABLE IF EXISTS guild_honeypots;
DROP TABLE IF EXISTS guild_socials;
DROP TABLE IF EXISTS user_socials;
DROP TABLE IF EXISTS social_platforms;
DROP TABLE IF EXISTS guilds;

ALTER TABLE users
    DROP COLUMN IF EXISTS description;

CREATE TABLE guild_settings (
    guild_id                BIGINT PRIMARY KEY,
    moderator_role_ids      JSONB       NOT NULL DEFAULT '[]',
    disabled_actions        JSONB       NOT NULL DEFAULT '[]',
    mousetrap_enabled       BOOLEAN     NOT NULL DEFAULT false,
    mousetrap_channel_id    BIGINT,
    long_member_days        INTEGER     NOT NULL DEFAULT 7,
    announcement_channel_id BIGINT,
    booster_role_id         BIGINT,
    socials                 JSONB       NOT NULL DEFAULT '{}',
    updated_by              BIGINT      NOT NULL,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE notes (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    BIGINT        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    title      VARCHAR(100)  NOT NULL,
    content    VARCHAR(2000) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ   NOT NULL DEFAULT now()
);
CREATE INDEX notes_user_id_idx ON notes (user_id, id DESC);
