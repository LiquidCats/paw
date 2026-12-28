-- name: GetActivityByID :one
SELECT *
FROM activities
WHERE id = @activity_id
  AND tower_id = @tower_id
LIMIT 1;

-- name: GetActivityByIDForUpdate :one
SELECT *
FROM activities
WHERE id = @activity_id
  AND tower_id = @tower_id
LIMIT 1 FOR UPDATE;

-- name: GetActivityByFingerprint :one
SELECT *
FROM activities
WHERE fingerprint = @activity_fingerprint
LIMIT 1;

-- name: GetActivityCursor :many
SELECT *
FROM activities
WHERE tower_id = @tower_id
  AND id > @cursor
ORDER BY id ASC
LIMIT @page_size;

-- name: CreateActivity :exec
INSERT INTO activities (
    id,
    tower_id,
    status,
    type,
    fingerprint,
    params,
    result,
    failure,
    issueed_at,
    created_at,
    updated_at
) VALUES (
    @activity_id,
    @tower_id,
    @status,
    @type,
    @fingerprint,
    @params,
    @result,
    @failure,
    @issueed_at,
    @created_at,
    @updated_at
);

-- name: UpdateActivityOutcome :exec
UPDATE activities
SET status = @status,
    result = @result,
    failure = @failure,
    updated_at = @updated_at
WHERE id = @activity_id;
