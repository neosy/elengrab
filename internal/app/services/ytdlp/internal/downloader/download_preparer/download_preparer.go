package downloadpreparer

import (
	"context"

	"github.com/neosy/elengrab/internal/app/services/ytdlp/internal/downloader/dto"
)

type DownloadPreparer struct {
	getExtractInfo func(
		ctx context.Context,
		url string, formatQuery string,
		opts ...dto.ExecutorOption,
	) (*dto.ExtractInfo, error)
}

func NewDownloadPreparer(
	getExtractInfo func(
		ctx context.Context,
		url string, formatQuery string,
		opts ...dto.ExecutorOption,
	) (*dto.ExtractInfo, error),
) *DownloadPreparer {
	return &DownloadPreparer{
		getExtractInfo: getExtractInfo,
	}
}
