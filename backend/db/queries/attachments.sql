-- name: CreateAttachment :one
INSERT INTO attachments (todo_id, filename, original_filename, file_size, mime_type, storage_path)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetAttachmentByID :one
SELECT * FROM attachments
WHERE id = $1 LIMIT 1;

-- name: ListAttachmentsByTodoID :many
SELECT * FROM attachments
WHERE todo_id = $1
ORDER BY created_at DESC;

-- name: DeleteAttachment :exec
DELETE FROM attachments
WHERE id = $1;
