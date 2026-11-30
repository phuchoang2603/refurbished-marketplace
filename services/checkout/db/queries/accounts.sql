-- name: GetAccountCreatedAt :one
SELECT created_at FROM account_projection WHERE user_id = $1;

-- name: UpsertAccountCreated :exec
INSERT INTO account_projection (user_id, created_at)
VALUES ($1, $2)
ON CONFLICT (user_id) DO UPDATE SET created_at = excluded.created_at;

-- name: GetAccountProjectionOffset :one
SELECT next_offset FROM account_projection_checkpoint WHERE id = 1;

-- name: AdvanceAccountProjection :execrows
UPDATE account_projection_checkpoint
SET next_offset = sqlc.arg(next_offset)
WHERE id = 1 AND next_offset = sqlc.arg(expected_offset);
