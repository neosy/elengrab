package downloader

import (
	"context"
	"time"

	"uuid"

	apperrors "github.com/neosy/elengrab/internal/app/errors"
	"github.com/neosy/elengrab/internal/app/usecases/dto"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	ddownload "github.com/neosy/elengrab/internal/domain/download"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	ierrors "github.com/neosy/elengrab/internal/errors"
	"github.com/neosy/elengrab/internal/pkg/httpx"
)

func (uc *downloader) findActualDownload(
	ctx context.Context,
	downloadID uuid.UUID,
) (*ddownload.MediaDownload, error) {
	var download *ddownload.MediaDownload

	if downloadID == uuid.Nil() {
		uc.logger.Warn("Id for the DownloadID field is not defined")
		return nil, apperrors.ErrDownloadIDIsNil
	}

	state, _ := uc.download.FindState(ctx, downloadID)
	if state != nil && state.Download != nil {
		download = state.Download
	}

	if download == nil {
		var err error
		download, err = uc.download.FindByDownloadID(ctx, downloadID)
		if err != nil {
			return nil, err
		}
	}

	return download, nil
}

func (uc *downloader) getActualDownloadWithViewAccess(
	ctx context.Context,
	authCtx dauth.AuthContext,
	downloadID uuid.UUID,
) (*ddownload.MediaDownload, error) {
	download, err := uc.findActualDownload(ctx, downloadID)
	if err != nil {
		return nil, err
	}

	if download == nil {
		return nil, apperrors.ErrDownloadNotFound
	}

	if !uc.authz.HasMediaDownloadViewAccess(authCtx, download) {
		return nil, ierrors.ErrAccessDenied
	}

	return download, nil
}

// CheckDownloadVisibilityAccess checks whether the user can view the download based on its visibility.
func (uc *downloader) CheckDownloadVisibilityAccess(
	ctx context.Context,
	authCtx dauth.AuthContext,
	downloadID uuid.UUID,
) error {
	_, err := uc.getActualDownloadWithViewAccess(ctx, authCtx, downloadID)

	return err
}

// GetDownloadInfo retrieves download information by download ID for a specific user.
func (uc *downloader) GetDownloadInfo(
	ctx context.Context,
	authCtx dauth.AuthContext,
	downloadID uuid.UUID,
) (*dto.MediaDownloadInfo, error) {
	downloadInfo, err := uc.findActualDownloadInfo(ctx, downloadID, withAuth(authCtx))
	if err != nil {
		uc.logger.Error("Failed get download info", "error", err)
		return nil, err
	}
	if downloadInfo == nil {
		return nil, apperrors.ErrDownloadNotFound
	}

	if !uc.authz.HasMediaDownloadViewAccess(authCtx, downloadInfo.MediaDownload) {
		return nil, ierrors.ErrAccessDenied
	}

	downloadInfo.HasEditAccess = uc.HasDownloadEditAccess(authCtx, downloadInfo.MediaDownload)
	downloadInfo.HasDeleteAccess = uc.HasDownloadDeleteAccess(authCtx, downloadInfo.MediaDownload)

	return downloadInfo, nil
}

func (uc *downloader) GetDownloadInfoUnrestricted(
	ctx context.Context,
	downloadID uuid.UUID,
) (*dto.MediaDownloadInfo, error) {
	resp, err := uc.findActualDownloadInfo(ctx, downloadID)
	if err != nil {
		uc.logger.Error("Failed get media download info", "error", err)
		return nil, err
	}
	if resp == nil {
		return nil, apperrors.ErrDownloadNotFound
	}
	return resp, nil
}

func (uc *downloader) GetDownloadInfoForEdit(
	ctx context.Context,
	authCtx dauth.AuthContext,
	downloadID uuid.UUID,
) (*dto.MediaDownloadInfo, error) {
	resp, err := uc.GetDownloadInfo(ctx, authCtx, downloadID)
	if err != nil {
		return nil, err
	}

	err = uc.validateDownloadEditAccess(authCtx, resp.MediaDownload)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// findActualDownloadInfo retrieves the actual download information based on user ID and download ID.
func (uc *downloader) findActualDownloadInfo(
	ctx context.Context,
	downloadID uuid.UUID,
	opts ...callOption,
) (*dto.MediaDownloadInfo, error) {
	download, err := uc.findActualDownload(ctx, downloadID)
	if err != nil {
		return nil, err
	}

	if download == nil {
		return nil, nil
	}

	return uc.resolveActualDownloadInfoByDownload(ctx, download, opts...)
}

// resolveActualDownloadInfoByDownload retrieves the actual download information based on the provided download.
func (uc *downloader) resolveActualDownloadInfoByDownload(
	ctx context.Context,
	download *ddownload.MediaDownload,
	opts ...callOption,
) (*dto.MediaDownloadInfo, error) {
	var (
		dlProgress *dtypes.DownloadProgress
	)

	if download == nil {
		return nil, nil
	}

	state, _ := uc.download.FindState(ctx, download.DownloadID)
	if state != nil && state.Download != nil {
		download = state.Download
		dlProgress = state.Progress
	}

	var externalThumbnailURL string
	if download.DownloadTask != nil {
		externalThumbnailURL = download.DownloadTask.ThumbnailURL
	}

	var (
		userType dtypes.UserType
		login    string
	)
	if download.UserID != nil {
		user, _ := uc.authSrv.FindByUserID(ctx, *download.UserID)
		if user != nil {
			userType = user.UserType()
			login = user.Login.String()
		}
	}

	var channelTitle string
	if download.ChannelID != uuid.Nil() {
		channel, _ := uc.channel.FindByChannelID(ctx, download.ChannelID)
		if channel != nil {
			channelTitle = channel.Title
		}
	}

	var hasSiteIcon bool
	siteLogo, _ := uc.siteIcon.FindBySiteURL(ctx, httpx.BaseURL(download.SourceURL()))
	if siteLogo != nil {
		hasSiteIcon = true
		if channelTitle == "" {
			channelTitle = siteLogo.SiteTitle
		}
	}

	var thumbnailIsPortrait bool
	thumbnail, _ := uc.thumbnail.FindByThumbID(ctx, download.MediaInfo.PreferredThumbnailID())
	if thumbnail != nil {
		thumbnailIsPortrait = thumbnail.IsPortrait()
	}

	viewCount, _ := uc.mediaWatch.GetViews(ctx, download.DownloadID)

	options := buildCallOptions(opts...)

	var authCtx dauth.AuthContext
	if options.authCtx != nil {
		authCtx = *options.authCtx
	}

	var lastWatchPosition time.Duration
	if options.authCtx != nil {
		lastWatchPosition, _ = uc.mediaWatch.GetLastUserWatchPosition(
			ctx, download.DownloadID,
			options.authCtx.UserID, options.authCtx.AnonSessionID,
		)
	}

	var watched bool
	if authCtx.UserID != dauth.AnonymousUserID() {
		watched, _ = uc.mediaWatch.HasUserWatched(ctx, download.DownloadID, authCtx.UserID)
	}

	channel, _ := uc.channel.FindByChannelID(ctx, download.ChannelID)

	mappingData := &dto.MediaDownloadInfoMappingData{
		UserType:  userType,
		UserLogin: login,

		SafeReadableFileName: download.BuildSafeFileName(uc.mediaExportOptions.FilenameConversionMode),

		ViewCount: viewCount,

		ExternalThumbnailURL: externalThumbnailURL,

		UserLastWatchPosition: lastWatchPosition,
		UserWatched:           watched,

		HasSiteIcon:         hasSiteIcon,
		ThumbnailIsPortrait: thumbnailIsPortrait,

		Channel:      channel,
		ChannelTitle: channelTitle,

		Progress: dlProgress,
	}

	return uc.mappers.MapDownloadDomainToDownloadInfoResponse(download, mappingData), nil
}

func (uc *downloader) GetDownloadFilePath(ctx context.Context, downloadID uuid.UUID) (string, error) {
	download, err := uc.download.GetByDownloadIDNoCache(ctx, downloadID)
	if err != nil {
		uc.logger.Error("Failed find download", "error", err)
		return "", err
	}

	return uc.downloadsStorage.Path(download.FileName), nil
}

// GetDownloadFileName retrieves the display file name and extension
// for the given file ID.
//
// Returns:
//
//	filename - the human-readable name of the file
//	err      - an error if the record is not found or a query fails
func (uc *downloader) GetDownloadFileName(
	ctx context.Context,
	authCtx dauth.AuthContext,
	downloadID uuid.UUID,
) (string, error) {
	download, err := uc.download.GetByDownloadIDNoCache(ctx, downloadID)
	if err != nil {
		uc.logger.Error("Failed find download", "error", err)
		return "", err
	}

	if !uc.authz.HasMediaDownloadViewAccess(authCtx, download) {
		return "", ierrors.ErrAccessDenied
	}

	return download.BuildSafeFileName(uc.mediaExportOptions.FilenameConversionMode), nil
}
