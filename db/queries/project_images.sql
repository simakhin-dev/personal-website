-- name: GetProjectImage :one
SELECT
	*
FROM
	project_images
WHERE
	id = $1
LIMIT
	1;

-- name: GetProjectImages :many
SELECT
	*
FROM
	project_images
WHERE
	project_id = $1
ORDER BY
	sort_order ASC,
	created_at ASC;

-- name: CreateProjectImage :one
INSERT INTO
	project_images (project_id, url, alt, sort_order)
VALUES
	($1, $2, $3, $4)
RETURNING
	*;

-- name: DeleteProjectImage :exec
DELETE FROM project_images
WHERE
	id = $1;