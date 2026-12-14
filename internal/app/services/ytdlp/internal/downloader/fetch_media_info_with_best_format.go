package downloader

import (
	"context"

	"github.com/neosy/elengrab/internal/app/services/ytdlp/internal/downloader/dto"
	"github.com/neosy/elengrab/internal/app/services/ytdlp/internal/downloader/helper"
	pservices "github.com/neosy/elengrab/internal/ports/services"
)

func (d *Downloader) FetchInfoWithBestFormat(
	ctx context.Context,
	mediaURL string,
	format string,
	options dto.RequestOptions,
) (*pservices.DownloaderMeta, error) {
	var cookieFilePath string
	if options.AllowCookies && d.serviceOptions.AllowCookies {
		cookieFilePath, _ = helper.CookieFilePathFromURL(mediaURL, d.serviceOptions.CookiesDir)
	}

	info, err := d.executor.FetchInfoWithBestFormat(
		ctx,
		mediaURL,
		format,
		dto.WithUseCookies(cookieFilePath),
	)
	if err != nil {
		return nil, err
	}

	return d.mappers.MapExtractInfoToDownloaderMeta(info), nil
}
