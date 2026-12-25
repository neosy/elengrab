package dto

import (
	"time"
	"uuid"

	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

type CreateShareRequest struct {
	LinkID uuid.UUID

	ResourceType dtypes.ShareResourceType
	ResourceID   uuid.UUID

	IsShort         bool
	IsDeterministic bool

	OwnerID uuid.UUID
}

type CreateShareLinkRequest struct {
	URL           string
	TTL           time.Duration
	Deterministic bool

	ResourceType dtypes.ShareResourceType
	ResourceID   uuid.UUID

	OwnerID uuid.UUID
}

type CreateShortLinkRequest struct {
	URL string
	TTL time.Duration

	ResourceType dtypes.ShareResourceType
	ResourceID   uuid.UUID

	OwnerID uuid.UUID
}
