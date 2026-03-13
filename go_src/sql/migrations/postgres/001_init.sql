-- +goose Up
-- +goose StatementBegin
SELECT 'up SQL query';
CREATE TABLE users
(
    id               UUID PRIMARY KEY,
    email            TEXT        NOT NULL,
    normalized_email text        NOT NULL UNIQUE,
    full_name        TEXT        NOT NULL,
    password_hash    TEXT        NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL,
    updated_at       TIMESTAMPTZ NOT NULL
);


-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
DROP TABLE users;
-- +goose StatementEnd
