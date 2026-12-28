-- name: CreateTowerVersion :exec
INSERT INTO tower_versions (
    id,
    version,
    digest,
    previous_digest,
    activity_id,
    data,
    notarization_payload,
    notarization_quorum_public_key,
    notarization_signature
) VALUES (
    @id,
    @version,
    @digest,
    @previous_digest,
    @activity_id,
    @data,
    @notarization_payload,
    @notarization_quorum_public_key,
    @notarization_signature
);

-- name: GetTowerVersion :one
SELECT *
FROM tower_versions
WHERE id = @id
  AND version = @version
LIMIT 1;
