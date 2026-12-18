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

	UserID uuid.UUID
}

type CreateShareLinkRequest struct {
	URL           string
	TTL           time.Duration
	Deterministic bool

	CreateShareRequest
}

type CreateShortLinkRequest struct {
	URL string

	CreateShareRequest
}
