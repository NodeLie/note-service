-- +goose Up
-- +goose StatementBegin
ALTER TABLE users ALTER COLUMN
    password DROP DEFAULT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE users
    ALTER COLUMN password SET DEFAULT 'root';
-- +goose StatementEnd
