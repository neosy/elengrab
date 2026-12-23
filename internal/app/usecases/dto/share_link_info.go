package dto

import (
	"time"
	"uuid"

	ddownload "github.com/neosy/elengrab/internal/domain/download"
	dlink "github.com/neosy/elengrab/internal/domain/link"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	ptrx "github.com/neosy/elengrab/internal/pkg/utils/pointer"
)

type ShareLink struct {
	ShareID         uuid.UUID
	LinkID          uuid.UUID
	IsShort         bool
	IsDeterministic bool
	ShareType       dtypes.ShareType

	ResourceType dtypes.ShareResourceType
	ResourceID   uuid.UUID

	OwnerID *uuid.UUID

	OriginalURL string
	Code        string
	ExpiresAt   time.Time
	Expired     bool

	LinkURL string
}

type ShareLinkInfo struct {
	ShareLink

	DownloadInfo *MediaDownloadInfo
}

func NewShareLink(
	share *ddownload.Share, link *dlink.Link,
	now time.Time,
	linkURL func(code string, isShort bool) string,
) *ShareLink {
	shareLink := &ShareLink{}

	shareLink.InitFromShare(share)
	shareLink.InitFromLink(link, now)
	shareLink.LinkURL = linkURL(shareLink.Code, shareLink.IsShort)

	return shareLink
}

func (s *ShareLink) InitFromShare(share *ddownload.Share) {
	s.ShareID = share.ShareID
	s.LinkID = share.LinkID
	s.IsShort = share.IsShort
	s.IsDeterministic = share.IsDeterministic
	s.ShareType = share.Type()

	s.ResourceType = share.ResourceType
	s.ResourceID = share.ResourceID

	s.OwnerID = share.OwnerID
}

func (s *ShareLink) InitFromLink(link *dlink.Link, now time.Time) {
	s.OriginalURL = link.OriginalURL
	s.Code = link.ShortCode
	s.Expired = link.IsExpired(now)
	s.ExpiresAt = ptrx.Deref(link.ExpiresAt)
}
