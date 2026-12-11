-- +goose Up
CREATE TABLE conversations (
    id TEXT PRIMARY KEY NOT NULL CHECK (length(trim(id)) > 0),
    title TEXT NOT NULL CHECK (length(trim(title)) > 0 AND length(title) <= 120),
    provider_id TEXT NOT NULL CHECK (length(trim(provider_id)) > 0),
    model_id TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    last_activity_at TEXT NOT NULL
);

CREATE INDEX idx_conversations_last_activity
    ON conversations(last_activity_at DESC, id ASC);

CREATE TABLE messages (
    id TEXT PRIMARY KEY NOT NULL CHECK (length(trim(id)) > 0),
    conversation_id TEXT NOT NULL CHECK (length(trim(conversation_id)) > 0) REFERENCES conversations(id) ON DELETE CASCADE,
    sequence INTEGER NOT NULL CHECK (sequence > 0),
    role TEXT NOT NULL CHECK (role IN ('user', 'assistant')),
    content TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL CHECK (status IN ('completed', 'streaming', 'cancelled', 'failed', 'interrupted')),
    provider_response_id TEXT NOT NULL DEFAULT '',
    error_code TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    CHECK (
        (role = 'user' AND status = 'completed' AND length(trim(content)) > 0)
        OR
        (role = 'assistant' AND status IN ('streaming', 'completed', 'cancelled', 'failed', 'interrupted'))
    ),
    CHECK (role != 'user' OR (provider_response_id = '' AND error_code = '')),
    CHECK (status IN ('failed', 'interrupted') OR error_code = ''),
    CHECK (length(error_code) <= 64),
    CHECK (error_code NOT GLOB '*[^a-z0-9_-]*'),
    CHECK (status NOT IN ('failed', 'interrupted') OR length(trim(error_code)) > 0),
    UNIQUE (conversation_id, sequence)
);

-- +goose Down
DROP TABLE messages;
DROP TABLE conversations;
