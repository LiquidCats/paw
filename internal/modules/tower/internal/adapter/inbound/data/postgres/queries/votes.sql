-- name: CreateVote :exec
INSERT INTO votes (
    activity_id,
    vote_activity_id,
    user_id,
    choice,
    message,
    public_key,
    signature,
    scheme
) VALUES (
    @activity_id,
    @vote_activity_id,
    @user_id,
    @choice,
    @message,
    @public_key,
    @signature,
    @scheme
);

-- name: ListVotesByActivityID :many
SELECT *
FROM votes
WHERE activity_id = @activity_id
ORDER BY id ASC;
