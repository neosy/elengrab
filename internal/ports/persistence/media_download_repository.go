package persistence

import (
	"context"
	"time"

	"uuid"

	ddownload "github.com/neosy/elengrab/internal/domain/download"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	"github.com/neosy/elengrab/internal/pkg/cache/memory"
	memsimple "github.com/neosy/elengrab/internal/pkg/cache/memory/simple"
)

type MediaDownloadRepositoryFactory func() MediaDownloadRepository

type MediaDownloadRepository interface {
	Transactional
	Insert(ctx context.Context, download *ddownload.MediaDownload) error
	Update(ctx context.Context, download *ddownload.MediaDownload) error
	SoftDelete(ctx context.Context, DownloadID uuid.UUID) error
	HardDelete(ctx context.Context, DownloadID uuid.UUID) error
	Restore(ctx context.Context, DownloadID uuid.UUID) error

	// UpdateStatus updates all jobs with status [Working or Pending to New], [Refreshing to Donw].
	UpdateStatus(
		ctx context.Context,
		fromStatuses []dtypes.MediaDownloadStatus,
		newStatus dtypes.MediaDownloadStatus,
	) error
	UpdateOwner(ctx context.Context, fromID, toID uuid.UUID) error
	UpdateChannelID(ctx context.Context, oldChannelID string, newChannelID uuid.UUID) error

	FindByDownloadID(ctx context.Context, downloadID uuid.UUID) (*ddownload.MediaDownload, error)
	ExistsByDownloadID(ctx context.Context, downloadID uuid.UUID) (bool, error)
	FindByDownloadCode(ctx context.Context, downloadCode string) (*ddownload.MediaDownload, error)
	ExistsByDownloadCode(ctx context.Context, downloadCode string) (bool, error)

	IterateAll(ctx context.Context, fn func(*ddownload.MediaDownload) error) error
	IterateFileNames(ctx context.Context, includeDeleted bool, fn func(string) error) error
	GetAllFileNames(ctx context.Context, includeDeleted bool) (map[string]struct{}, error)
	GetAllIDs(ctx context.Context) ([]uuid.UUID, error)

	IterateByIDs(ctx context.Context, ids []uuid.UUID, fn func(*ddownload.MediaDownload) error) error
	GetByIDs(ctx context.Context, ids []uuid.UUID) ([]*ddownload.MediaDownload, error)

	GetByStatus(ctx context.Context, status dtypes.MediaDownloadStatus) ([]*ddownload.MediaDownload, error)
	GetByStatuses(ctx context.Context, statuses []dtypes.MediaDownloadStatus) ([]*ddownload.MediaDownload, error)

	GetByPartialHash(ctx context.Context, hash string) ([]*ddownload.MediaDownload, error)
	GetWithoutPartialHash(ctx context.Context) ([]*ddownload.MediaDownload, error)
	GetDuplicateHashes(ctx context.Context, scope dtypes.UniquenessScope) ([]ddownload.DuplicateHashRow, error)
	GetDeleted(ctx context.Context, from, to *time.Time) ([]*ddownload.MediaDownload, error)

	WithOptions(options dtypes.QueryMediaOptions) MediaDownloadRepository
	WithStatus(statuses ...dtypes.MediaDownloadStatus) MediaDownloadRepository
	WithUser(userID uuid.UUID) MediaDownloadRepository
	WithDeleted() MediaDownloadRepository
	WithFilters(filters ...dtypes.QueryFilter) MediaDownloadRepository
	WithOrderBy(orderBys ...dtypes.QueryOrderBy) MediaDownloadRepository
}

type MediaDownloadCacheRepository interface {
	memory.CacheRepository

	Save(ctx context.Context, media *ddownload.MediaDownload) error
	SaveNegative(ctx context.Context, downloadID uuid.UUID, downloadCode string) error
	SaveNegativeByCode(ctx context.Context, downloadCode string) error
	Delete(ctx context.Context, downloadID uuid.UUID) error

	FindByDownloadID(ctx context.Context, downloadID uuid.UUID) (*ddownload.MediaDownload, memsimple.CacheStatus, error)
	ExistsByDownloadID(ctx context.Context, downloadID uuid.UUID) (bool, error)
	FindByDownloadCode(ctx context.Context, downloadCode string) (*ddownload.MediaDownload, memsimple.CacheStatus, error)
	ExistsByDownloadCode(ctx context.Context, downloadCode string) (bool, error)

	CleanExpired(context.Context) error
}
