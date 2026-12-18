package mappers

import (
	"uuid"

	"github.com/neosy/elengrab/internal/app/usecases/dto"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	ddownload "github.com/neosy/elengrab/internal/domain/download"
)

func (m *Mappers) MapCreateShareRequestToShare(req dto.CreateShareRequest) *ddownload.Share {
	var ownerID *uuid.UUID

	if req.UserID != dauth.AnonymousUserID() {
		ownerID = &req.UserID
	}

	return &ddownload.Share{
		LinkID:       req.LinkID,
		ResourceType: req.ResourceType,
		ResourceID:   req.ResourceID,
		OwnerID:      ownerID,
	}
}

func (m *Mappers) MapCreateShareLinkRequestToShare(req dto.CreateShareLinkRequest, linkID uuid.UUID) (*ddownload.Share, error) {
	share := m.MapCreateShareRequestToShare(req.CreateShareRequest)
	share.LinkID = linkID

	return share, nil
}

func (m *Mappers) MapCreateShortLinkRequestToShare(req dto.CreateShortLinkRequest, linkID uuid.UUID) (*ddownload.Share, error) {
	share := m.MapCreateShareRequestToShare(req.CreateShareRequest)
	share.LinkID = linkID

	return share, nil
}
