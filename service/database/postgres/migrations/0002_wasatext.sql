-- 0002_wasatext.sql
-- Schema of WASATextPlus (PostgreSQL).
--
-- Optional references (photo_file_id, file_id, reply_to_message_id,
-- forwarded_from_message_id) are empty strings when not set, so they are not
-- declared as foreign keys: this keeps the schema simple and avoids reference
-- cycles. Ownership and membership relations are enforced with foreign keys.

CREATE TABLE users (
    id            TEXT        NOT NULL PRIMARY KEY,
    name          TEXT        NOT NULL UNIQUE,
    photo_file_id TEXT        NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE uploads (
    id           TEXT        NOT NULL PRIMARY KEY,
    owner_id     TEXT        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    file_name    TEXT        NOT NULL,
    content_type TEXT        NOT NULL,
    size         BIGINT      NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    used_at      TIMESTAMPTZ
);

CREATE INDEX uploads_stale_idx ON uploads (created_at) WHERE used_at IS NULL;

CREATE TABLE conversations (
    id            TEXT        NOT NULL PRIMARY KEY,
    type          TEXT        NOT NULL CHECK (type IN ('direct', 'group')),
    name          TEXT        NOT NULL DEFAULT '',
    photo_file_id TEXT        NOT NULL DEFAULT '',
    -- Sorted pair of user IDs for direct conversations; NULL for groups.
    direct_key    TEXT        UNIQUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE conversation_members (
    conversation_id TEXT        NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
    user_id         TEXT        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    joined_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (conversation_id, user_id)
);

CREATE INDEX conversation_members_user_idx ON conversation_members (user_id);

CREATE TABLE messages (
    id                        TEXT        NOT NULL PRIMARY KEY,
    conversation_id           TEXT        NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
    sender_id                 TEXT        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    type                      TEXT        NOT NULL CHECK (type IN ('text', 'photo', 'file')),
    content                   TEXT        NOT NULL DEFAULT '',
    file_id                   TEXT        NOT NULL DEFAULT '',
    reply_to_message_id       TEXT        NOT NULL DEFAULT '',
    forwarded_from_message_id TEXT        NOT NULL DEFAULT '',
    created_at                TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX messages_conversation_idx ON messages (conversation_id, created_at DESC, id DESC);

-- One row per recipient of a message, created when the message is sent. The
-- message status is derived from these rows: read when every recipient read it,
-- delivered when every recipient received it in their conversation list.
CREATE TABLE message_receipts (
    message_id   TEXT        NOT NULL REFERENCES messages (id) ON DELETE CASCADE,
    user_id      TEXT        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    delivered_at TIMESTAMPTZ,
    read_at      TIMESTAMPTZ,
    PRIMARY KEY (message_id, user_id)
);

CREATE INDEX message_receipts_user_idx ON message_receipts (user_id) WHERE read_at IS NULL;

CREATE TABLE reactions (
    id         TEXT        NOT NULL PRIMARY KEY,
    message_id TEXT        NOT NULL REFERENCES messages (id) ON DELETE CASCADE,
    user_id    TEXT        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    emoji      TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (message_id, user_id, emoji)
);

CREATE INDEX reactions_message_idx ON reactions (message_id);

-- The template's example table is not used anymore.
DROP TABLE IF EXISTS example_table;
