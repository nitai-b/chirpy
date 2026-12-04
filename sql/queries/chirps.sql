-- name: CreateChirp :one
INSERT INTO chrips (id, created_at, updated_at, body, user_id)
VALUES (gen_random_uuid(), now(), now(), $1, $2)
RETURNING *;

