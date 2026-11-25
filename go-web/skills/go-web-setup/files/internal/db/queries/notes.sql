-- name: ListNotes :many
-- One page of the notes of a user, with an optional search. The handler allows only the sort keys title and created.
SELECT id, title, body, created_at
FROM notes
WHERE user_id = @user_id
  AND (sqlc.narg(search)::text IS NULL OR title ILIKE '%' || sqlc.narg(search)::text || '%' OR body ILIKE '%' || sqlc.narg(search)::text || '%')
ORDER BY
  CASE WHEN @sort::text = 'title' AND NOT @descending::bool THEN lower(title) END ASC,
  CASE WHEN @sort::text = 'title' AND @descending::bool THEN lower(title) END DESC,
  CASE WHEN @sort::text = 'created' AND NOT @descending::bool THEN created_at END ASC,
  CASE WHEN @sort::text = 'created' AND @descending::bool THEN created_at END DESC,
  id DESC
LIMIT @page_size OFFSET @page_offset;

-- name: CountNotes :one
SELECT count(*)
FROM notes
WHERE user_id = @user_id
  AND (sqlc.narg(search)::text IS NULL OR title ILIKE '%' || sqlc.narg(search)::text || '%' OR body ILIKE '%' || sqlc.narg(search)::text || '%');

-- name: CreateNote :one
INSERT INTO notes (user_id, title, body) VALUES (@user_id, @title, @body) RETURNING id, title, body, created_at;

-- name: DeleteNote :execrows
DELETE FROM notes WHERE id = @id AND user_id = @user_id;

-- name: NotesPerDay :many
-- Notes created per day over the last days days, including empty days, for the dashboard chart.
SELECT d.day::date AS day, count(n.id) AS notes
FROM generate_series(CURRENT_DATE - make_interval(days => sqlc.arg(days)::int - 1), CURRENT_DATE, interval '1 day') AS d(day)
LEFT JOIN notes n ON n.user_id = sqlc.arg(user_id) AND n.created_at >= d.day AND n.created_at < d.day + interval '1 day'
GROUP BY d.day
ORDER BY d.day;

-- name: NoteTotals :one
SELECT count(*) AS total,
       count(*) FILTER (WHERE created_at >= now() - interval '7 days') AS last_week
FROM notes WHERE user_id = @user_id;
