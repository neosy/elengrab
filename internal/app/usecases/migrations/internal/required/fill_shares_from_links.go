package required

import (
	"context"
	"strings"
	"time"
	"uuid"

	"github.com/neosy/elengrab/internal/app/usecases/dto"
	dlink "github.com/neosy/elengrab/internal/domain/link"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	"github.com/neosy/elengrab/internal/pkg/errorx"
	"github.com/neosy/elengrab/internal/pkg/idcodec"
)

func (m *migrations) fillSharesFromLinks(ctx context.Context) error {
	var links []*dlink.Link

	now := time.Now()

	err := m.Usecases().ShareLink.IterateAllLinks(ctx,
		func(link *dlink.Link) error {
			if link == nil || link.IsExpired(now) {
				return nil
			}

			share, err := m.Usecases().ShareLink.FindShareByLinkID(ctx, link.LinkID)
			if err != nil {
				return err
			}
			if share != nil {
				return nil
			}

			downloadID, err := extractUUIDFromURL(link.OriginalURL)
			if err != nil {
				return nil
			}

			exists, err := m.Usecases().Downloader.MediaDownload().ExistsByDownloadIDNoCache(ctx, downloadID)
			if err != nil {
				return err
			}
			if !exists {
				return nil
			}

			links = append(links, link)

			return nil
		},
	)
	if err != nil {
		return err
	}

	for _, link := range links {
		downloadID, err := extractUUIDFromURL(link.OriginalURL)
		if err != nil {
			continue
		}

		download, err := m.Usecases().Downloader.MediaDownload().FindByDownloadID(ctx, downloadID)
		if err != nil {
			return err
		}
		if download == nil {
			continue
		}

		var ownerID uuid.UUID
		if download.UserID != nil {
			ownerID = *download.UserID
		}

		isShort := uint8(len(link.ShortCode)) <= m.Usecases().ShareLink.ShortCodeLength()

		err = m.Usecases().ShareLink.CreateShare(ctx,
			dto.CreateShareRequest{
				LinkID:          link.LinkID,
				ResourceType:    dtypes.ShareResourceTypeMediaDownload,
				ResourceID:      downloadID,
				IsShort:         isShort,
				IsDeterministic: true,
				OwnerID:         ownerID,
			},
		)
		if err != nil {
			return err
		}
	}

	return nil
}

func extractUUIDFromURL(url string) (uuid.UUID, error) {
	extractedUUID := stripUUIDFromIDPath(url)
	if extractedUUID == uuid.Nil() {
		return uuid.Nil(), errorx.Errorf("uuid not found in URL: %v", url)
	}

	return extractedUUID, nil
}

func stripUUIDFromIDPath(path string) uuid.UUID {
	parts := strings.Split(path, "/")

	for _, p := range parts {
		if p == "" {
			continue
		}

		u, err := idcodec.DecodeUUIDBase64URL(p)
		if err == nil {
			return u
		}
	}

	return uuid.Nil()
}
