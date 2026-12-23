package downloader

import (
	"context"
	"sort"
	"uuid"

	"github.com/neosy/elengrab/internal/app/usecases/consts"
	"github.com/neosy/elengrab/internal/app/usecases/downloader/internal/helper"
	"github.com/neosy/elengrab/internal/app/usecases/dto"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

func (u *downloader) GetShareLinks(
	ctx context.Context,
	authCtx dauth.AuthContext,
) ([]*dto.ShareLinkInfo, error) {
	if err := u.validateGetShareLinksAccess(authCtx); err != nil {
		return nil, err
	}

	retrievedShareLinks, err := u.shareLink.GetShareLinkByOwnerID(ctx, authCtx.UserID)
	if err != nil {
		return nil, err
	}

	if len(retrievedShareLinks) == 0 {
		return nil, nil
	}

	shareLinksByDownloadID := make(map[uuid.UUID][]*dto.ShareLinkInfo)
	var downloadIDs []uuid.UUID

	for _, link := range retrievedShareLinks {
		if link.ResourceType != dtypes.ShareResourceTypeMediaDownload {
			continue
		}

		links := shareLinksByDownloadID[link.ResourceID]
		shareLinksByDownloadID[link.ResourceID] = append(links, &dto.ShareLinkInfo{ShareLink: *link})
	}

	for id := range shareLinksByDownloadID {
		downloadIDs = append(downloadIDs, id)
	}

	if len(downloadIDs) == 0 {
		return nil, nil
	}

	shareLinks := make([]*dto.ShareLinkInfo, 0, len(retrievedShareLinks))

	for i := range helper.DivCeil(len(downloadIDs), consts.ShareLinksBatchSize) {
		from := i * consts.ShareLinksBatchSize
		to := min((i+1)*consts.ShareLinksBatchSize, len(downloadIDs))

		if to-from == 0 {
			break
		}

		batchDownloads, err := u.download.GetByIDs(ctx, downloadIDs[from:to])
		if err != nil {
			return nil, err
		}

		for _, download := range batchDownloads {
			batchLinks := shareLinksByDownloadID[download.DownloadID]
			if len(batchLinks) == 0 {
				continue
			}

			downloadInfo, _ := u.resolveActualDownloadInfoByDownload(ctx, download)
			if downloadInfo == nil {
				continue
			}

			for _, link := range batchLinks {
				link.DownloadInfo = downloadInfo
				shareLinks = append(shareLinks, link)
			}
		}
	}

	sort.SliceStable(shareLinks,
		func(i, j int) bool {
			linkI := shareLinks[i]
			linkJ := shareLinks[j]

			specialI := linkI.Expired || linkI.ExpiresAt.IsZero()
			specialJ := linkJ.Expired || linkJ.ExpiresAt.IsZero()

			if specialI != specialJ {
				return !specialI
			}

			if specialI {
				return linkI.DownloadInfo.MediaTitle < linkJ.DownloadInfo.MediaTitle
			}

			return linkI.ExpiresAt.Before(linkJ.ExpiresAt)
		},
	)

	return shareLinks, nil
}
