package dto

import (
	"time"
	"uuid"

	ddownload "github.com/neosy/elengrab/internal/domain/download"
	dlink "github.com/neosy/elengrab/internal/domain/link"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

type ShareLinkInfo struct {
	ShareID uuid.UUID
	LinkID  uuid.UUID

	ResourceType dtypes.ShareResourceType
	ResourceID   uuid.UUID

	OriginalURL string
	ShortCode   string
	Expired     bool

	OwnerID *uuid.UUID

	DownloadInfo *MediaDownloadInfo
}

func (s *ShareLinkInfo) InitFromShare(share *ddownload.Share) {
	s.ShareID = share.ShareID
	s.LinkID = share.LinkID
	s.ResourceType = share.ResourceType
	s.ResourceID = share.ResourceID
	s.OwnerID = share.OwnerID
}

func (s *ShareLinkInfo) InitFromLink(link *dlink.Link, now time.Time) {
	s.OriginalURL = link.OriginalURL
	s.ShortCode = link.ShortCode
	s.Expired = link.IsExpired(now)
}
