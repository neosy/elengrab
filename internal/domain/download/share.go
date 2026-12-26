package ddownload

import (
	"errors"
	"time"

	"uuid"

	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

type Share struct {
	// Unique share identifier.
	ShareID uuid.UUID

	// Unique identifier of the link in the Link service.
	LinkID uuid.UUID

	// Type of the shared resource (e.g. download, playlist).
	ResourceType dtypes.ShareResourceType

	// Identifier of the shared resource.
	ResourceID uuid.UUID

	// Indicates whether the share uses a short link.
	IsShort bool

	// Indicates whether the share code is generated deterministically.
	IsDeterministic bool

	// ID of the user who created the share.
	OwnerID *uuid.UUID

	// Share creation timestamp (Unix timestamp).
	CreatedAt time.Time

	// Timestamp when the record was last updated
	UpdatedAt time.Time
}

func (s *Share) Validate() error {
	if s.ShareID == uuid.Nil() {
		return errors.New("shareID is not specified")
	}

	if s.LinkID == uuid.Nil() {
		return errors.New("linkID is not specified")
	}

	if err := s.ResourceType.Validate(); err != nil {
		return err
	}

	if s.ResourceID == uuid.Nil() {
		return errors.New("resourceID is not specified")
	}

	return nil
}

// Type returns the share type.
func (s *Share) Type() dtypes.ShareType {
	return dtypes.NewShareType(s.IsShort, s.IsDeterministic)
}
