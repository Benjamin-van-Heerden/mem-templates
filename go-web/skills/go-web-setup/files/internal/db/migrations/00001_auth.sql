-- +goose Up
-- Accounts, their roles and their sessions (internal/auth). Ids are text so users imported from another system keep theirs.
CREATE TABLE users (
    id                   text PRIMARY KEY,
    email                text NOT NULL,
    name                 text NOT NULL,
    password_hash        text,
    must_change_password boolean NOT NULL DEFAULT false,
    temporary_password   text,
    created_at           timestamptz NOT NULL DEFAULT now(),
    updated_at           timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_email_key ON users (lower(email));

-- One row per role a user holds; roles and their permissions are defined in internal/auth/roles.go.
CREATE TABLE user_roles (
    user_id text NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role    text NOT NULL,
    PRIMARY KEY (user_id, role)
);

-- The id is the SHA-256 of the cookie's token, so a database read never yields a usable session.
CREATE TABLE sessions (
    id           text PRIMARY KEY,
    user_id      text NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    expires_at   timestamptz NOT NULL,
    ip           text NOT NULL DEFAULT '',
    user_agent   text NOT NULL DEFAULT ''
);
CREATE INDEX sessions_user_id_idx ON sessions (user_id);
CREATE INDEX sessions_expires_at_idx ON sessions (expires_at);

-- +goose Down
DROP TABLE sessions;
DROP TABLE user_roles;
DROP TABLE users;
