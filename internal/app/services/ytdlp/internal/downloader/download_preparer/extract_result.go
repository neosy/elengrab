package downloadpreparer

import (
	"github.com/neosy/elengrab/internal/app/services/ytdlp/internal/downloader/dto"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

type extractResult struct {
	formatQuery string
	args        []string

	fileExtNoDot string

	info        *dto.ExtractInfo
	mediaFormat *dto.ExtractMediaFormat

	videoCodec dtypes.VideoCodec
	audioCodec dtypes.AudioCodec

	selectedFormatIDs []string
}
