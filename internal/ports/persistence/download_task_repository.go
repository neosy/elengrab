package persistence

import (
	"context"

	"uuid"

	ddownload "github.com/neosy/elengrab/internal/domain/download"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

type DownloadTaskRepositoryFactory func() DownloadTaskRepository

type DownloadTaskRepository interface {
	Insert(ctx context.Context, task *ddownload.DownloadTask) error
	Update(ctx context.Context, task *ddownload.DownloadTask) error

	// UpdateStatusToNew updates all jobs with status Working or Pending to New.
	UpdateStatusToNew(ctx context.Context) error

	Delete(ctx context.Context, taskId uuid.UUID) error
	DeleteByDownloadID(ctx context.Context, downloadID uuid.UUID) error
	DeleteByStatus(ctx context.Context, status dtypes.MediaTaskStatus) error

	FindByTaskID(ctx context.Context, taskId uuid.UUID) (*ddownload.DownloadTask, error)
	FindByDownloadID(ctx context.Context, downloadID uuid.UUID) (*ddownload.DownloadTask, error)
	IterateAll(ctx context.Context, fn func(*ddownload.DownloadTask) error) error

	WithUser(userID uuid.UUID) DownloadTaskRepository
	WithStatus(statuses ...dtypes.MediaTaskStatus) DownloadTaskRepository
}
