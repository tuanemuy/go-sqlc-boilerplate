-- name: CreateUser :one
INSERT INTO
    users (id, name)
VALUES
    (?, ?)
RETURNING
    *;

-- name: GetUserByID :one
SELECT
    *
FROM
    users
WHERE
    id = ?;
