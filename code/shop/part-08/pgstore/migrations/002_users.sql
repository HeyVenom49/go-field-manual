CREATE TABLE users (
    id            text PRIMARY KEY,
    email         text NOT NULL UNIQUE, -- stored lowercase by the app
    password_hash text NOT NULL,
    admin         boolean NOT NULL DEFAULT false,
    created_at    timestamptz NOT NULL DEFAULT now()
);

-- Only the SHA-256 of each session token is stored.
CREATE TABLE sessions (
    token_hash bytea PRIMARY KEY,
    user_id    text NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL
);

-- For a cleanup job that deletes expired sessions.
CREATE INDEX sessions_by_expiry ON sessions (expires_at);
