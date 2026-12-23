package sharelink

import (
	"context"
	"time"
	"uuid"

	"github.com/neosy/elengrab/internal/app/usecases/consts"
	"github.com/neosy/elengrab/internal/app/usecases/dto"
	ddownload "github.com/neosy/elengrab/internal/domain/download"
	dlink "github.com/neosy/elengrab/internal/domain/link"
)

func (u *shareLink) FindShareByLinkID(ctx context.Context, linkID uuid.UUID) (*ddownload.Share, error) {
	return u.share.FindByLinkID(ctx, linkID)
}

func (u *shareLink) FindShareLinkByLinkID(ctx context.Context, linkID uuid.UUID) (*dto.ShareLink, error) {
	share, err := u.share.FindByLinkID(ctx, linkID)
	if err != nil {
		return nil, err
	}

	link, err := u.link.FindByLinkID(ctx, linkID)
	if err != nil {
		return nil, err
	}

	shareLink := dto.NewShareLink(share, link, time.Now(), u.linkURL)

	return shareLink, nil
}

func (u *shareLink) GetShareLinkByLinkID(ctx context.Context, linkID uuid.UUID) (*dto.ShareLink, error) {
	share, err := u.share.GetByLinkID(ctx, linkID)
	if err != nil {
		return nil, err
	}

	link, err := u.link.GetByLinkID(ctx, linkID)
	if err != nil {
		return nil, err
	}

	shareLink := dto.NewShareLink(share, link, time.Now(), u.linkURL)

	return shareLink, nil
}

func (u *shareLink) GetShareLinkByOwnerID(ctx context.Context, ownerID uuid.UUID) ([]*dto.ShareLink, error) {
	shares, err := u.share.GetByOwnerID(ctx, ownerID)
	if err != nil {
		return nil, err
	}

	linkIDs := make([]uuid.UUID, 0, len(shares))
	linksByID := make(map[uuid.UUID]*dlink.Link, len(shares))

	for _, share := range shares {
		linkIDs = append(linkIDs, share.LinkID)
	}

	for i := range divCeil(len(linkIDs), consts.ShareLinksBatchSize) {
		from := i * consts.ShareLinksBatchSize
		to := min((i+1)*consts.ShareLinksBatchSize, len(linkIDs))

		if to-from == 0 {
			break
		}

		batchLinks, err := u.link.GetByIDs(ctx, linkIDs[from:to])
		if err != nil {
			return nil, err
		}

		for _, link := range batchLinks {
			linksByID[link.LinkID] = link
		}
	}

	shareLinks := make([]*dto.ShareLink, 0, len(shares))

	now := time.Now()

	for _, share := range shares {
		link := linksByID[share.LinkID]
		if link == nil {
			continue
		}

		shareLink := dto.NewShareLink(share, link, now, u.linkURL)

		shareLinks = append(shareLinks, shareLink)
	}

	return shareLinks, nil
}

func (u *shareLink) GetShareLinkByCode(ctx context.Context, code string) (*dto.ShareLink, error) {
	link, err := u.link.GetLastByCode(ctx, code)
	if err != nil {
		return nil, err
	}

	share, err := u.share.GetByLinkID(ctx, link.LinkID)
	if err != nil {
		return nil, err
	}

	shareLink := dto.NewShareLink(share, link, time.Now(), u.linkURL)

	return shareLink, nil
}
