-- name: CreateTowerVersion :exec
INSERT INTO tower_versions (
    tower_id,
    version,
    digest,
    previous_digest,
    activity_id,
    data,
    stamp
) VALUES (
    @tower_id,
    @version,
    @digest,
    @previous_digest,
    @activity_id,
    @data,
    @stamp
);

-- name: GetTowerVersion :one
SELECT *
FROM tower_versions
WHERE tower_id = @tower_id
  AND version = @version
LIMIT 1;

-- name: GetCurrentTowerVersion :one
SELECT tv.*
FROM tower_versions tv
JOIN towers t ON t.id = tv.tower_id AND t.version = tv.version
WHERE tv.tower_id = @tower_id
LIMIT 1;
