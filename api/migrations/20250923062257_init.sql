-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS books(
  id INTEGER NOT NULL PRIMARY KEY,
  createdAt INTEGER NOT NULL,
  updatedAt INTEGER NOT NULL, 
  deletedAt INTEGER NOT NULL,

  title TEXT NOT NULL,
  isbn TEXT NOT NULL,
  url TEXT NOT NULL
);

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE cards
-- +goose StatementEnd


