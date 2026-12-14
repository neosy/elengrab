package helper

import (
	"github.com/neosy/elengrab/internal/app/services/ytdlp/internal/consts"
	dto "github.com/neosy/elengrab/internal/app/services/ytdlp/internal/downloader/dto"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	"github.com/neosy/elengrab/internal/pkg/filex"
	pservices "github.com/neosy/elengrab/internal/ports/services"
)

// PrepareDownloadOptions prepare download options with defaults and user overrides
// return dlOptions, downloadDir, fileName, includeTitleInFilename
func PrepareDownloadOptions(
	url string,
	serviceOptions dto.ServiceOptions,
	options *pservices.DownloadOptions,
) dto.DLOptions {
	// Set default values
	dlOptions := dto.DLOptions{
		FormatType:          defaultFormatType,
		VideoFormat:         videoFormatDefault,
		VideoCodec:          videoCodecDefault,
		VideoResolution:     videoResolutionDefault,
		AudioFormat:         audioFormatDefault,
		ConcurrentFragments: serviceOptions.ConcurrentFragments,
		MediaStorage:        options.MediaStorage,
	}

	if serviceOptions.AllowCookies {
		dlOptions.CookieFilePath, _ = CookieFilePathFromURL(url, serviceOptions.CookiesDir)
	}

	// If no options provided, return defaults
	if options == nil {
		return dlOptions
	}

	if dlOptions.ConcurrentFragments == 0 || dlOptions.ConcurrentFragments > 20 {
		dlOptions.ConcurrentFragments = consts.ConcurrentFragmentsDefault
	}

	// Override format type if provided
	if options.FormatType != dtypes.FormatTypeNone {
		dlOptions.FormatType = options.FormatType
	}

	// Override video format if provided
	if options.VideoFormat != dtypes.VideoFormatNone {
		dlOptions.VideoFormat = options.VideoFormat
	}

	// Override video codec if provided
	if options.VideoCodec != dtypes.VideoCodecNone {
		dlOptions.VideoCodec = options.VideoCodec
	}

	// Override video codec if provided
	if options.VideoResolution != dtypes.VideoResolutionNone {
		dlOptions.VideoResolution = options.VideoResolution
	}

	// Override audio format if provided
	if options.AudioFormat != dtypes.AudioFormatNone {
		dlOptions.AudioFormat = options.AudioFormat
	}

	// Override file name if provided
	if options.UniqueFileNameNoExt != nil {
		dlOptions.UniqueFileNameNoExt = filex.FileNameWithoutExt(*options.UniqueFileNameNoExt)
	}

	return dlOptions
}
