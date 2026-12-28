CREATE TABLE IF NOT EXISTS tower_versions (
    id UUID PRIMARY KEY,
    version NUMERIC(20, 0) NOT NULL CHECK (version BETWEEN 0 AND 18446744073709551615),
    digest BYTEA NOT NULL UNIQUE,
    previous_digest BYTEA REFERENCES tower_versions(digest),
    activity_id UUID NOT NULL,
    -- exact signed proto bytes (SignedTower.tower); never JSONB, digest is over bytes
    data BYTEA NOT NULL,
    notarization_payload BYTEA NOT NULL,
    notarization_quorum_public_key BYTEA NOT NULL,
    notarization_signature BYTEA NOT NULL,
    created_at TIMESTAMPTZ(3) NOT NULL DEFAULT NOW(),
    CHECK ((version = 1) = (previous_digest IS NULL))
);

CREATE TABLE IF NOT EXISTS towers (
    id UUID PRIMARY KEY,
    -- name/admin_quorum mirror the head version; written only together with version
    name VARCHAR(255) NOT NULL,
    admin_quorum NUMERIC(20, 0) NOT NULL CHECK (admin_quorum BETWEEN 0 AND 4294967295), -- uint32
    created_at TIMESTAMPTZ(3) NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ(3) NOT NULL DEFAULT NOW()
);
