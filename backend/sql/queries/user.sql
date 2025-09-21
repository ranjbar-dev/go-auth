-- name: AllUsers :many
SELECT * FROM users;

-- name: GetUsers :many
SELECT * FROM users ORDER BY id DESC LIMIT ? OFFSET ?;

-- name: FindUser :one
SELECT * FROM users WHERE id = ?; 

-- name: InsertUser :one
INSERT INTO users (id, name, username, created_at) VALUES (?, ?, ?, ?) RETURNING *;

-- name: DeleteUser :one
DELETE FROM users WHERE id = ? RETURNING *;
