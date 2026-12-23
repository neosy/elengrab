package downloader

import (
	"context"
	"strings"

	"uuid"

	apperrors "github.com/neosy/elengrab/internal/app/errors"
	"github.com/neosy/elengrab/internal/app/usecases/downloader/internal/helper"
	"github.com/neosy/elengrab/internal/app/usecases/dto"
	"github.com/neosy/elengrab/internal/app/usecases/types"
	wjobs "github.com/neosy/elengrab/internal/app/workers/pool_jobs"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	ddownload "github.com/neosy/elengrab/internal/domain/download"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	"github.com/neosy/elengrab/internal/exceptions"
	"github.com/neosy/elengrab/internal/pkg/errorx"
	uptr "github.com/neosy/elengrab/internal/pkg/utils/pointer"
	"github.com/neosy/elengrab/internal/pkg/workerpool"
	pservices "github.com/neosy/elengrab/internal/ports/services"
)

func (uc *downloader) ScheduleUpload(
	ctx context.Context,
	authCtx dauth.AuthContext,
	upload pservices.UploadedFile,
	req dto.ScheduleUploadRequest,
) (*dto.ScheduleUploadResponse, error) {
	if upload == nil {
		return nil, apperrors.ErrFuncParamNullPointer
	}

	mediaInfo := upload.MediaInfo()

	if mediaInfo == nil {
		return nil, errorx.New("uploaded file has no media info",
			errorx.WithErrorMessage("Could not read information about the uploaded file."))
	}

	if err := uc.validateWriteAccessAndNotify(authCtx, types.BroadcastNotificationModuleUploadFile); err != nil {
		return nil, err
	}

	broadcastError := uc.newErrorBroadcaster(authCtx, types.BroadcastNotificationModuleUploadFile)

	downloadID := uuid.New()

	var mediaDescription *string
	if desc := strings.TrimSpace(req.Description); desc != "" {
		mediaDescription = &desc
	}

	fileSize := helper.FileSize(upload.FilePath())

	err := uc.download.CreateUpload(
		ctx,
		&ddownload.MediaDownload{
			DownloadID:               downloadID,
			SourceType:               dtypes.MediaDownloadSourceTypeUpload,
			UserID:                   &authCtx.UserID,
			Visibility:               req.Visibility,
			MediaTitleOriginal:       req.Title,
			MediaTitle:               req.Title,
			MediaDescriptionOriginal: mediaDescription,
			MediaDescription:         mediaDescription,
			FileExtNoDot:             mediaInfo.Format.ExtNoDot(),
			FileSize:                 uptr.NonZero(fileSize),
			MediaInfo:                mediaInfo,
		},
		upload.FilePath(), nil,
	)
	if err != nil {
		uc.logger.Error("Insert record failed", "error", err)
		return nil, broadcastError(err)
	}

	uc.broadcastInProgressDownloadsCount(ctx, authCtx)

	download, err := uc.download.GetByDownloadIDNoCache(ctx, downloadID)
	if err != nil {
		uc.logger.Error("Failed find download", "error", err)
		return nil, broadcastError(err)
	}
	if download.ProcessingTask == nil {
		download.ProcessingTask, err = uc.processingTask.GetByDownloadID(ctx, downloadID)
		if err != nil {
			uc.logger.Error("Failed find task", "error", err)
			return nil, broadcastError(err)
		}
	}

	downloadUpdated, err := uc.enqueueUploadProcessing(ctx, download)
	if err != nil {
		uc.logger.Error("Failed add to queue", "error", err)
		return nil, broadcastError(err)
	}

	downloadInfo, _ := uc.resolveActualDownloadInfoByDownload(ctx, downloadUpdated)

	uc.broadcastMediaDownloadAdded(ctx, authCtx, downloadInfo, false)

	return &dto.ScheduleUploadResponse{
		DownloadID: download.DownloadID,
		Status:     download.Status,
		MediaTitle: download.MediaTitle,
		MediaInfo:  download.MediaInfo,
	}, nil
}

func (uc *downloader) enqueueUploadProcessing(ctx context.Context, download *ddownload.MediaDownload) (*ddownload.MediaDownload, error) {
	var downloadUpdated *ddownload.MediaDownload

	err := uc.download.Tx(ctx, func(ctx context.Context) error {
		jobID := uuid.New()
		err := uc.uploadStatus.Pending(ctx, download.DownloadID, download.ProcessingTaskID(), jobID)
		if err != nil {
			uc.logger.Warn("Failed update status", "downloadID", download.DownloadID, "error", err)
			return err
		}

		downloadUpdated, err = uc.download.GetByDownloadIDNoCache(ctx, download.DownloadID)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	job := uc.enqueueUploadTask(downloadUpdated.ProcessingTask)
	if job == nil {
		uc.logger.Warn("Task has not been added to the queue", "downloadID", download.DownloadID)

		e := uc.uploadStatus.Failed(ctx, download.DownloadID, nil, "failed to enqueue download task")
		if e != nil {
			uc.logger.Warn("Failed update status", "downloadID", download.DownloadID, "error", e)

			return nil, errorx.Errorf(
				"task has not been added to the queue: %w", e,
				exceptions.QUEUE_PUBLISH_FAILED,
				errorx.WithErrorMessage("We couldn’t process your request"),
			)
		}

		return nil, errorx.Errorf(
			"task has not been added to the queue",
			exceptions.QUEUE_PUBLISH_FAILED,
			errorx.WithErrorMessage("We couldn’t process your request"),
		)
	}

	tmpDownload, err := uc.download.GetByDownloadIDNoCache(ctx, download.DownloadID)
	if err == nil && tmpDownload != nil {
		downloadUpdated = tmpDownload
	}

	return downloadUpdated, nil
}

func (uc *downloader) enqueueUploadTask(task *ddownload.MediaProcessingTask) workerpool.Job {
	job := wjobs.NewUploadJob(uc, task)

	if err := uc.operationDispatcher.AddJob(job); err != nil {
		uc.logger.Warn(
			"Failed to add upload job to dispatcher",
			"jobID", job.ID(),
			"error", err,
		)
		return nil
	}

	return job
}
