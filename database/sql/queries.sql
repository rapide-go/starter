-- name: ListUsers :many
SELECT id, name, email, password_hash, deleted_at, created_at, updated_at
FROM users
WHERE deleted_at IS NULL
ORDER BY id ASC;

-- name: GetUserByEmail :one
SELECT id, name, email, password_hash, deleted_at, created_at, updated_at
FROM users
WHERE email = ? AND deleted_at IS NULL
LIMIT 1;

-- name: CreateUser :one
INSERT INTO users (name, email, password_hash, created_at, updated_at)
VALUES (?, ?, ?, ?, ?)
RETURNING id, name, email, password_hash, deleted_at, created_at, updated_at;

-- name: ListPublishedPosts :many
SELECT id, user_id, title, slug, body, published, deleted_at, created_at, updated_at
FROM posts
WHERE published = 1 AND deleted_at IS NULL
ORDER BY created_at DESC;

-- name: GetPostBySlug :one
SELECT id, user_id, title, slug, body, published, deleted_at, created_at, updated_at
FROM posts
WHERE slug = ? AND deleted_at IS NULL
LIMIT 1;

-- name: CreatePost :one
INSERT INTO posts (user_id, title, slug, body, published, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING id, user_id, title, slug, body, published, deleted_at, created_at, updated_at;

-- name: SoftDeletePost :exec
UPDATE posts SET deleted_at = ? WHERE id = ?;
