-- name: GetProjectByID :one
SELECT
	*
FROM
	projects
WHERE
	id = $1
LIMIT
	1;

-- name: GetProjects :many
SELECT
	*
FROM
	projects
ORDER BY
	sort_order ASC,
	created_at ASC;

-- name: CreateProject :one
INSERT INTO
	projects (
		title,
		description,
		stack,
		main_image_url,
		url,
		source_url,
		is_featured,
		is_personal,
		sort_order
	)
VALUES
	($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING
	*;

-- name: DeleteProject :exec
DELETE FROM projects
WHERE
	id = $1;