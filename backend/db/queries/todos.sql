-- name: CreateTodo :one
INSERT INTO todos (user_id, category_id, title, description, status, priority, due_date)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetTodoByID :one
SELECT * FROM todos
WHERE id = $1 LIMIT 1;

-- name: ListTodosByUserID :many
SELECT * FROM todos
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: UpdateTodo :one
UPDATE todos
SET category_id = $2,
    title = $3,
    description = $4,
    status = $5,
    priority = $6,
    due_date = $7,
    completed_at = $8,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteTodo :exec
DELETE FROM todos
WHERE id = $1;
