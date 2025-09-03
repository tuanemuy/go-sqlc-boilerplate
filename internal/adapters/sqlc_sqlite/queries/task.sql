-- name: CreateTask :one
INSERT INTO
    tasks(
        user_id,
        title,
        description,
        task_status,
        due_date
    )
VALUES
    (?, ?, ?, ?, ?)
RETURNING
    *;

-- name: GetTaskByID :one
SELECT
    *
FROM
    tasks
WHERE
    id = ?;

-- name: ListTasksByUserID :many
SELECT
    *
FROM
    tasks
WHERE
    user_id = sqlc.arg(user_id)
ORDER BY
    created_at DESC,
    due_date ASC
LIMIT
    sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: UpdateTask :one
UPDATE
    tasks
SET
    title = COALESCE(sqlc.narg(title), title),
    description = COALESCE(sqlc.narg(description), description),
    task_status = COALESCE(sqlc.narg(task_status), task_status),
    due_date = COALESCE(sqlc.narg(due_date), due_date),
    updated_at = CURRENT_TIMESTAMP
WHERE
    id = sqlc.arg(id)
RETURNING
    *;

-- name: DeleteTask :exec
DELETE FROM
    tasks
WHERE
    id = ?;
