-- +migrate Up
CREATE SCHEMA IF NOT EXISTS messaging;

CREATE TABLE messaging.conversations (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(100), -- null for private 1:1 chats
    is_group        BOOLEAN NOT NULL DEFAULT false,
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE TABLE messaging.participants (
    conversation_id UUID NOT NULL REFERENCES messaging.conversations(id) ON DELETE CASCADE,
    user_id         UUID NOT NULL, -- comes from auth.users.id
    joined_at       TIMESTAMP WITH TIME ZONE DEFAULT now(),
    PRIMARY KEY (conversation_id, user_id)
);

CREATE TABLE messaging.messages (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id UUID NOT NULL REFERENCES messaging.conversations(id) ON DELETE CASCADE,
    sender_id       UUID NOT NULL, -- comes from auth.users.id
    body            TEXT NOT NULL,
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT now(),
    delivered       BOOLEAN NOT NULL DEFAULT false
);

-- +migrate Down
DROP SCHEMA messaging cascade;
