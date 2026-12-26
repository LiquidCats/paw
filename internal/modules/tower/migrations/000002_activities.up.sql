CREATE TABLE IF NOT EXISTS activities (
    id UUID PRIMARY KEY,
    tower_id UUID NOT NULL REFERENCES towers(id),
    status VARCHAR(64) NOT NULL CHECK (status IN (
        'ACTIVITY_STATUS_CREATED',
        'ACTIVITY_STATUS_PENDING',
        'ACTIVITY_STATUS_CONSENSUS_NEEDED',
        'ACTIVITY_STATUS_COMPLETED',
        'ACTIVITY_STATUS_FAILED',
        'ACTIVITY_STATUS_REJECTED'
    )),
    type TEXT NOT NULL,
    fingerprint TEXT NOT NULL UNIQUE,
    params JSONB NOT NULL,
    result JSONB,
    failure JSONB,
    notarization BYTEA,
    submitted_at TIMESTAMPTZ(3) NOT NULL,
    created_at TIMESTAMPTZ(3) NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ(3) NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_activities_tower_id_id ON activities (tower_id, status);

CREATE TABLE IF NOT EXISTS votes (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    activity_id UUID NOT NULL REFERENCES activities(id),
    -- activity carrying the signed vote: the activity itself for the submitter, else the APPROVE/REJECT activity
    vote_activity_id UUID NOT NULL REFERENCES activities(id),
    -- users live in the versioned tower blob, so no FK
    user_id UUID NOT NULL,
    choice VARCHAR(64) NOT NULL CHECK (choice IN ('VOTE_CHOICE_APPROVE', 'VOTE_CHOICE_REJECT')),
    -- self-contained signed proof (Turnkey vote shape), verifiable without the activity row
    -- API key: signed body; WebAuthn: authenticator_data=<b64url>&client_data_json=<b64url>&post_body=<b64url>
    message BYTEA NOT NULL,
    public_key BYTEA NOT NULL,
    signature BYTEA NOT NULL,
    scheme VARCHAR(64) NOT NULL CHECK (scheme IN ('SIGNATURE_TYPE_MLDSA', 'SIGNATURE_TYPE_WEBAUTHN')),
    created_at TIMESTAMPTZ(3) NOT NULL DEFAULT NOW(),
    UNIQUE (activity_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_votes_vote_activity_id ON votes (vote_activity_id);
