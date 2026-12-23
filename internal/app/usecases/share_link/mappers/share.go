package mappers

import (
	"uuid"

	"github.com/neosy/elengrab/internal/app/usecases/dto"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	ddownload "github.com/neosy/elengrab/internal/domain/download"
)

func (m *Mappers) MapCreateShareRequestToShare(req dto.CreateShareRequest) *ddownload.Share {
	var ownerID *uuid.UUID

	if req.OwnerID != dauth.AnonymousUserID() {
		ownerID = &req.OwnerID
	}

	return &ddownload.Share{
		LinkID: req.LinkID,

		ResourceType: req.ResourceType,
		ResourceID:   req.ResourceID,

		IsShort:         req.IsShort,
		IsDeterministic: req.IsDeterministic,

		OwnerID: ownerID,
	}
}

func (m *Mappers) MapCreateShareLinkRequestToShare(req dto.CreateShareLinkRequest, linkID uuid.UUID) (*ddownload.Share, error) {
	var ownerID *uuid.UUID

	if req.OwnerID != dauth.AnonymousUserID() {
		ownerID = &req.OwnerID
	}

	return &ddownload.Share{
		LinkID: linkID,

		ResourceType: req.ResourceType,
		ResourceID:   req.ResourceID,

		IsShort:         false,
		IsDeterministic: req.Deterministic,

		OwnerID: ownerID,
	}, nil
}

func (m *Mappers) MapCreateShortLinkRequestToShare(req dto.CreateShortLinkRequest, linkID uuid.UUID) (*ddownload.Share, error) {
	var ownerID *uuid.UUID

	if req.OwnerID != dauth.AnonymousUserID() {
		ownerID = &req.OwnerID
	}

	return &ddownload.Share{
		LinkID: linkID,

		ResourceType: req.ResourceType,
		ResourceID:   req.ResourceID,

		IsShort:         true,
		IsDeterministic: true,

		OwnerID: ownerID,
	}, nil
}
