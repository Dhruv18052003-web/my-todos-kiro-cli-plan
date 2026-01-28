-- name: CreateCategory :one
INSERT INTO categories (user_id, name, color)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetCategoryByID :one
SELECT * FROM categories
WHERE id = $1 LIMIT 1;

-- name: ListCategoriesByUserID :many
SELECT * FROM categories
WHERE user_id = $1
ORDER BY name ASC;

-- name: UpdateCategory :one
UPDATE categories
SET name = $2,
    color = $3,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteCategory :exec
DELETE FROM categories
WHERE id = $1;
