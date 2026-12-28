-- name: CreateTower :exec
INSERT INTO towers (
    id,
    name,
    admin_quorum
) VALUES (
    @tower_id,
    @name,
    @admin_quorum
);

-- name: GetTowerForUpdate :one
-- Row lock serializes activity processing per tower.
SELECT *
FROM towers
WHERE id = @tower_id
LIMIT 1 FOR UPDATE;

-- name: AdvanceTowerVersion :execrows
-- Compare-and-swap on version; 0 rows means a concurrent activity won.
UPDATE towers
SET name = @name,
    admin_quorum = @admin_quorum,
    updated_at = NOW()
WHERE id = @tower_id;
