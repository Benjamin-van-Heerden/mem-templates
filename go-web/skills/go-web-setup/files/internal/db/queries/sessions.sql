-- name: CreateSession :exec
INSERT INTO sessions (id, user_id, expires_at, ip, user_agent) VALUES (@id, @user_id, @expires_at, @ip, @user_agent);

-- name: GetSession :one
-- A live session with its user. Expired sessions are never returned.
SELECT s.id, s.user_id, s.last_seen_at, s.expires_at, u.email, u.name, u.must_change_password
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.id = @id AND s.expires_at > now();

-- name: TouchSession :exec
UPDATE sessions SET last_seen_at = now(), expires_at = @expires_at WHERE id = @id;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE id = @id;

-- name: DeleteUserSessions :exec
DELETE FROM sessions WHERE user_id = @user_id;

-- name: DeleteExpiredSessions :execrows
DELETE FROM sessions WHERE expires_at <= now();

-- name: DeleteOtherSessions :execrows
DELETE FROM sessions WHERE user_id = @user_id AND id <> @keep_id;
