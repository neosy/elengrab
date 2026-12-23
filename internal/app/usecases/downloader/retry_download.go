package downloader

import (
	"context"

	"uuid"

	"github.com/neosy/elengrab/internal/app/usecases/dto"
	"github.com/neosy/elengrab/internal/app/usecases/types"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	ddownload "github.com/neosy/elengrab/internal/domain/download"
)

// RetryDownload repeats the download process for a specific download.
func (uc *downloader) RetryDownload(
	ctx context.Context,
	authCtx dauth.AuthContext,
	downloadID uuid.UUID,
) (*dto.MediaDownloadInfo, error) {
	if err := uc.validateWriteAccessAndNotify(authCtx, types.BroadcastNotificationModuleResultRow); err != nil {
		return nil, err
	}

	var download *ddownload.MediaDownload

	resetStatusToNew := func(ctx context.Context) error {
		var err error

		download, err = uc.download.GetByDownloadIDNoCache(ctx, downloadID)
		if err != nil {
			return err
		}

		err = uc.validateDownloadRetryAccess(authCtx, download)
		if err != nil {
			return err
		}

		err = uc.downloadStatus.New(ctx, download.DownloadID)
		if err != nil {
			uc.logger.Error("Failed to set download status to new", "error", err)
			return err
		}

		return nil
	}

	err := uc.download.Tx(ctx, resetStatusToNew)
	if err != nil {
		return nil, err
	}

	if download.HasRegisteredUser() {
		uc.broadcastInProgressDownloadsCountForUser(ctx, *download.UserID)
	} else {
		uc.broadcastInProgressDownloadsCount(ctx, authCtx)
	}

	downloadUpdate, err := uc.enqueueDownloadByID(ctx, downloadID)
	if err != nil {
		uc.logger.Error("Failed add to queue", "error", err)
		return nil, err
	}

	uc.broadcastMediaDownloadUpdated(ctx, downloadID)

	return uc.resolveActualDownloadInfoByDownload(ctx, downloadUpdate)
}
