-- name: GetUserByEmail :one
SELECT * FROM users WHERE lower(email) = lower(@email);

-- name: GetUser :one
SELECT * FROM users WHERE id = @id;

-- name: ListUsers :many
-- Every account with its roles, for the user management page.
SELECT u.id, u.email, u.name, u.must_change_password, u.temporary_password, u.created_at,
       coalesce(array_agg(r.role ORDER BY r.role) FILTER (WHERE r.role IS NOT NULL), '{}')::text[] AS roles
FROM users u
LEFT JOIN user_roles r ON r.user_id = u.id
GROUP BY u.id
ORDER BY lower(u.name), lower(u.email);

-- name: CountUsers :one
SELECT count(*) FROM users;

-- name: CreateUser :one
INSERT INTO users (id, email, name, password_hash, must_change_password, temporary_password)
VALUES (@id, @email, @name, @password_hash, @must_change_password, @temporary_password)
RETURNING *;

-- name: UpdateUserProfile :exec
UPDATE users SET email = @email, name = @name, updated_at = now() WHERE id = @id;

-- name: SetPassword :exec
-- Sets a password hash. A temporary password is stored in clear only until it is replaced, so admins can hand it on.
UPDATE users
SET password_hash = @password_hash, must_change_password = @must_change_password, temporary_password = @temporary_password, updated_at = now()
WHERE id = @id;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = @id;

-- name: ListUserRoles :many
SELECT role FROM user_roles WHERE user_id = @user_id ORDER BY role;

-- name: AddUserRole :exec
INSERT INTO user_roles (user_id, role) VALUES (@user_id, @role) ON CONFLICT DO NOTHING;

-- name: DeleteUserRoles :exec
DELETE FROM user_roles WHERE user_id = @user_id;

-- name: ListUserIDsWithRole :many
SELECT user_id FROM user_roles WHERE role = @role ORDER BY user_id;

-- name: RemoveUserRole :exec
DELETE FROM user_roles WHERE user_id = @user_id AND role = @role;
