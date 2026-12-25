package downloader

import (
	"context"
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

	retrievedShareLinks, err := u.shareLink.GetByOwnerID(ctx, authCtx.UserID)
	if err != nil {
		return nil, err
	}

	if len(retrievedShareLinks) == 0 {
		return nil, nil
	}

	shareLinksByDownloadID := make(map[uuid.UUID][]*dto.ShareLinkInfo)
	downloadIDs := make([]uuid.UUID, 0, len(retrievedShareLinks))
	for _, link := range retrievedShareLinks {
		if link.ResourceType != dtypes.ShareResourceTypeMediaDownload {
			continue
		}

		downloadIDs = append(downloadIDs, link.ResourceID)

		links := shareLinksByDownloadID[link.ResourceID]
		shareLinksByDownloadID[link.ResourceID] = append(links, link)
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

	return shareLinks, nil
}
