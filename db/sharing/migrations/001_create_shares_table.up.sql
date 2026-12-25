CREATE TABLE shares (
    -- Unique share identifier.
    share_id TEXT PRIMARY KEY NOT NULL,

    -- Unique identifier of the link in the Link service.
    link_id TEXT NOT NULL UNIQUE,

    -- Type of the shared resource (e.g. download, playlist).
    resource_type TEXT NOT NULL,

    -- Identifier of the shared resource.
    resource_id TEXT NOT NULL,

    -- Indicates whether the share uses a short link.
    is_short BOOLEAN NOT NULL,

    -- Indicates whether the share code is generated deterministically.
    is_deterministic BOOLEAN NOT NULL,

    -- ID of the user who created the share.
    owner_id TEXT NULL,

    -- Share creation timestamp (Unix timestamp).
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    -- Record update timestamp, set automatically
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
);

-- Index for searching shares by resource type and resource ID.
CREATE INDEX shares_resource_idx ON shares (resource_type, resource_id);

-- Index for searching shares by owner ID.
CREATE INDEX shares_owner_id_idx ON shares (owner_id);
