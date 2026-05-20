-- +goose Up
CREATE TABLE app_users (
    id BIGSERIAL PRIMARY KEY,
    provider_user_id TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL UNIQUE,
    display_name TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'user',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_app_users_role ON app_users(role);

-- +goose Down
DROP INDEX IF EXISTS idx_app_users_role;
DROP TABLE IF EXISTS app_users;
