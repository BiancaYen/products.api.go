-- name: CreateApp :execresult
INSERT INTO apps (name, domain) VALUES (?, ?);

-- name: GetAppByID :one
SELECT id, name, domain, created_at, updated_at FROM apps WHERE id = ?;

-- name: GetAppByDomain :one
SELECT id, name, domain, created_at, updated_at FROM apps WHERE domain = ?;

-- name: ListApps :many
SELECT id, name, domain, created_at, updated_at FROM apps ORDER BY id;

-- name: UpdateApp :exec
UPDATE apps SET name = ?, domain = ? WHERE id = ?;

-- name: DeleteApp :exec
DELETE FROM apps WHERE id = ?;

-- name: AppExists :one
SELECT EXISTS(SELECT 1 FROM apps WHERE id = ?) as `exists`;
