package sharelink

import (
	"context"
	"time"

	"github.com/neosy/elengrab/internal/app/usecases/dto"
	"github.com/neosy/elengrab/internal/pkg/errorx"
	"github.com/neosy/elengrab/internal/pkg/errorx/exceptionx"
)

func (u *shareLink) ResolveShortLinkByURL(ctx context.Context, url string) (*dto.ShareLink, error) {
	link, err := u.link.ResolveLinkCode(ctx, u.generateShortCode(url))
	if err != nil {
		return nil, err
	}

	if link == nil {
		u.logger.Warn("Link not found", "url", url)
		return nil, errorx.New("link not found", exceptionx.NOT_FOUND)
	}

	share, err := u.share.GetByLinkID(ctx, link.LinkID)
	if err != nil {
		return nil, err
	}

	shareLink := dto.NewShareLink(share, link, time.Now(), u.linkURL)

	return shareLink, nil

}
