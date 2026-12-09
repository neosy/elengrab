package dltask

import (
	"context"

	"uuid"

	ddownload "github.com/neosy/elengrab/internal/domain/download"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	"github.com/neosy/elengrab/internal/pkg/errorx"
	"github.com/neosy/elengrab/internal/pkg/errorx/exceptionx"
)

func (uc *DownloadTask) FindByDownloadID(ctx context.Context, downloadID uuid.UUID) (*ddownload.DownloadTask, error) {
	task, err := uc.taskRepo().FindByDownloadID(ctx, downloadID)
	if err != nil {
		uc.logger.Warn("Error finding record", "error", err)
		return nil, err
	}

	return task, err
}

func (uc *DownloadTask) GetByDownloadID(ctx context.Context, downloadID uuid.UUID) (*ddownload.DownloadTask, error) {
	task, err := uc.FindByDownloadID(ctx, downloadID)
	if err != nil {
		return nil, err
	}

	if task == nil {
		uc.logger.Warn("Record not found", "downloadID", downloadID)
		return nil, errorx.Errorf("task not found for downloadID: %s", downloadID, exceptionx.NOT_FOUND)
	}

	return task, err
}

func (uc *DownloadTask) FindByTaskID(ctx context.Context, taskId uuid.UUID) (*ddownload.DownloadTask, error) {
	task, err := uc.taskRepo().FindByTaskID(ctx, taskId)
	if err != nil {
		uc.logger.Warn("Error finding record", "error", err)
		return nil, err
	}

	return task, err
}

func (uc *DownloadTask) GetByTaskID(ctx context.Context, taskId uuid.UUID) (*ddownload.DownloadTask, error) {
	task, err := uc.FindByTaskID(ctx, taskId)
	if err != nil {
		return nil, err
	}

	if task == nil {
		uc.logger.Warn("Record not found", "taskId", taskId)
		return nil, errorx.Errorf("task not found for taskId: %s", taskId, exceptionx.NOT_FOUND)
	}

	return task, err
}

func (uc *DownloadTask) GetUserQueue(ctx context.Context, userID uuid.UUID) ([]*ddownload.DownloadTask, error) {

	taskList := make([]*ddownload.DownloadTask, 0)
	repo := uc.taskRepo().WithUser(userID)
	repo = repo.WithStatus(dtypes.MediaTaskStatusNew, dtypes.MediaTaskStatusPending)

	err := repo.IterateAll(ctx,
		func(task *ddownload.DownloadTask) error {
			if task == nil {
				return nil
			}

			taskList = append(taskList, task)

			return nil
		},
	)
	if err != nil {
		uc.logger.Warn("Failed to get user queue", "userID", userID, "error", err)
		return nil, err
	}

	return taskList, nil
}

func (uc *DownloadTask) GetAllQueues(ctx context.Context) ([]*ddownload.DownloadTask, error) {
	taskList := make([]*ddownload.DownloadTask, 0)

	repo := uc.taskRepo().WithStatus(dtypes.MediaTaskStatusNew, dtypes.MediaTaskStatusPending)

	err := repo.IterateAll(ctx,
		func(task *ddownload.DownloadTask) error {
			if task == nil {
				return nil
			}

			taskList = append(taskList, task)

			return nil
		},
	)
	if err != nil {
		uc.logger.Warn("Failed to get all queues", "error", err)
		return nil, err
	}

	return taskList, nil
}
