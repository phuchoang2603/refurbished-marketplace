-- +goose Up
CREATE TABLE account_projection (
    user_id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE account_projection_checkpoint (
    id SMALLINT PRIMARY KEY CHECK (id = 1),
    next_offset BIGINT NOT NULL CHECK (next_offset >= 0)
);

INSERT INTO account_projection_checkpoint (id, next_offset) VALUES (1, 0);

-- +goose Down
DROP TABLE account_projection_checkpoint;
DROP TABLE account_projection;
