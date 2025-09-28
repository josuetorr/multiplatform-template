-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS cards(
);

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE cards
-- +goose StatementEnd


