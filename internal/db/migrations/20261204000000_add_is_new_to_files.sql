-- +goose Up
-- +goose StatementBegin
ALTER TABLE files ADD COLUMN is_new INTEGER NOT NULL DEFAULT 1 CHECK (is_new IN (0, 1));
CREATE INDEX IF NOT EXISTS idx_files_is_new ON files (is_new);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_files_is_new;
ALTER TABLE files DROP COLUMN is_new;
-- +goose StatementEnd