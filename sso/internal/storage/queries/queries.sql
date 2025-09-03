-- users

-- name: CreateUser :one
INSERT INTO users (email, password_hash)
VALUES ($1, $2)
RETURNING id;

-- name: GetUserByEmail :one
SELECT id, email, password_hash, is_admin
FROM users
WHERE email = $1;

-- name: IsAdmin :one
SELECT is_admin
FROM users
WHERE id = $1;

-- apps

-- name: GetAppByID :one
SELECT id, name, secret
FROM apps
WHERE id = $1;
