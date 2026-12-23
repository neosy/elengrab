package downloader

import (
	"fmt"
	"mime"
	"strconv"
	"strings"

	"uuid"

	"github.com/neosy/elengrab/internal/api/rest/server/internal/clientcap"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/icons"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/images"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/paths"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/helper"
	httppaths "github.com/neosy/elengrab/internal/api/rest/server/internal/paths"
	"github.com/neosy/elengrab/internal/app/usecases/dto"
	iconfig "github.com/neosy/elengrab/internal/config"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/neosy/elengrab/internal/pkg/httpx"
	"github.com/neosy/elengrab/internal/pkg/humanize"
	"github.com/valyala/fasthttp"
)

type renderWatchPageRequest struct {
	pageURL    string
	downloadID uuid.UUID

	showBackButton bool

	authCtx   dauth.AuthContext
	shareLink *shareLink
}

func (h *DownloaderHandlers) renderMediaItemPage(
	ctx *fasthttp.RequestCtx,
	req renderWatchPageRequest,
) {
	var downloadInfo *dto.MediaDownloadInfo

	if req.shareLink != nil {
		var err error
		downloadInfo, err = h.downloader.GetDownloadInfoUnrestricted(ctx, req.downloadID)
		if err != nil {
			fasthttpx.WriteErrorx(ctx, err)
			return
		}
	}

	if req.shareLink == nil {
		var err error
		downloadInfo, err = h.downloader.GetDownloadInfo(ctx, req.authCtx, req.downloadID)
		if err != nil {
			fasthttpx.WriteErrorx(ctx, err)
			return
		}
	}

	if ctx.IsHead() {
		fasthttpx.WriteHTMLHeadResponse(ctx)
		return
	}

	var (
		format        = "-"
		videoQuality  string
		audioQuality  string
		fileSize      = "-"
		isVideoPlayer = true
		contentType   = "text/html"
	)
	if downloadInfo.MediaInfo != nil {
		ext := downloadInfo.MediaInfo.Format.ExtNoDot()

		isVideoPlayer = downloadInfo.MediaInfo.Format.IsVideo()
		format = strings.ToUpper(ext)

		if videoInfo := downloadInfo.MediaInfo.VideoInfo; videoInfo != nil {
			values := []string{strings.ToUpper(videoInfo.Codec.String())}
			if videoInfo.Resolution != dtypes.VideoResolutionNone {
				values = append(values, videoInfo.Resolution.String())
			}
			values = append(values, videoInfo.ResolutionString())

			videoQuality = strings.Join(values, " • ")

		}
		if audioInfo := downloadInfo.MediaInfo.AudioInfo; audioInfo != nil {
			values := make([]string, 0, 3)
			if audioInfo.Codec.Title() != "" {
				values = append(values, audioInfo.Codec.Title())
			}
			if audioInfo.Bitrate > 0 {
				values = append(values, fmt.Sprintf("%d kbps", audioInfo.Bitrate))
			}
			if audioInfo.SampleRate != nil && *audioInfo.SampleRate > 0 {
				values = append(values, fmt.Sprintf("%d Hz", *audioInfo.SampleRate))
			}
			audioQuality = strings.Join(values, " • ")
		}
	}

	if downloadInfo.FileSize != nil {
		fileSize = humanize.Bytes(*downloadInfo.FileSize)
	}

	description := downloadInfo.MediaDescriptionUI()

	imageData := h.thumbnailImageData(ctx, downloadInfo.MediaInfo)

	if imageData == nil && downloadInfo.Channel != nil {
		if downloadInfo.Channel.HasImage() {
			imageData = downloadInfo.Channel.ImageData()
		}
		if imageData != nil {
			imageData.URL = paths.ChannelImagePath(downloadInfo.Channel.ExternalID, downloadInfo.Channel.Platform)
		}
	}

	if imageData == nil || imageData.Width < 120 {
		imageData = h.thumbnailImageDataWithFallback(ctx, downloadInfo.MediaInfo)
	}

	if imageData == nil {
		imageData = &dtypes.ImageData{
			URL:    paths.ImagePath(images.Elengrab1280ImageJpgFileName),
			Format: dtypes.ImageFormatJPEG,
			Width:  1280,
			Height: 720,
		}
	}

	var (
		streamURLPath string
		titleImageURL string
	)

	if req.shareLink != nil {
		switch req.shareLink.shareType {
		case shareLinkTypeShare:
			streamURLPath = httppaths.BuildShareLinkStreamPath(req.shareLink.code)
			titleImageURL = httppaths.BuildShareLinkImagePath(
				req.shareLink.code,
				downloadInfo.ImageMetaHash(),
				[]dtypes.ImageSource{
					dtypes.ImageSourceChannel,
					dtypes.ImageSourceSite,
				},
			)
		case shareLinkTypeShort:
			streamURLPath = httppaths.BuildShortLinkStreamPath(req.shareLink.prefixPath, req.shareLink.code)
			titleImageURL = httppaths.BuildShortLinkImagePath(
				req.shareLink.prefixPath,
				req.shareLink.code,
				downloadInfo.ImageMetaHash(),
				[]dtypes.ImageSource{
					dtypes.ImageSourceChannel,
					dtypes.ImageSourceSite,
				},
			)
		}

	}

	if req.shareLink == nil {
		streamURLPath = httppaths.BuildMediaItemStreamPath(req.downloadID)

		titleImageURL = httppaths.BuildMediaItemImagePath(
			downloadInfo.DownloadID,
			downloadInfo.ImageMetaHash(),
			[]dtypes.ImageSource{
				dtypes.ImageSourceChannel,
				dtypes.ImageSourceSite,
			},
		)
	}

	metaOgItems := make(pages.MetaOgItems, 0, 20)
	metaOgItems.Add("site_name", iconfig.AppName)
	metaOgItems.Add("url", req.pageURL)
	metaOgItems.Add("title", downloadInfo.MediaTitle)
	metaOgItems.Add("description", description)
	metaOgItems.Add("image", imageData.FullURL(helper.GetBaseURL(ctx)))
	metaOgItems.Add("image:secure_url", imageData.FullURL(helper.GetBaseURL(ctx)))
	metaOgItems.Add("image:type", httpx.ContentTypeByExt(imageData.Format.String()))
	metaOgItems.Add("image:alt", "Elengrab logo")
	if imageData.Width != 0 && imageData.Height != 0 {
		metaOgItems.Add("image:width", strconv.Itoa(imageData.Width))
		metaOgItems.Add("image:height", strconv.Itoa(imageData.Height))
	}
	metaOgItems.Add("type", "article")

	metaNameItems := make(pages.MetaNameItems, 0, 4)
	metaNameItems.Add("title", downloadInfo.MediaTitle)
	metaNameItems.Add("description", description)
	metaNameItems.Add("twitter:card", "summary_large_image")
	metaNameItems.Add("twitter:url", req.pageURL)
	metaNameItems.Add("twitter:title", downloadInfo.MediaTitle)
	metaNameItems.Add("twitter:description", description)
	metaNameItems.Add("twitter:image", imageData.FullURL(helper.GetBaseURL(ctx)))
	metaNameItems.Add("application-title", iconfig.AppName)

	baseValues := pages.NewBaseValues()
	baseValues.Title = downloadInfo.MediaTitle
	baseValues.MetaOgItems = metaOgItems
	baseValues.MetaNameItems = metaNameItems

	cssPaths, err := h.assetPaths.WatchPageCssPaths()
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	caps := clientcap.Detect(string(ctx.UserAgent()))

	jsScripts, err := h.assetPaths.WatchPageJsPaths(caps.IsLegacyWebKit)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	pwaManifestPath, err := h.assetPaths.PwaManifestPath()
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	mediaParameters := make([]pages.MediaParameter, 0, 4)
	mediaParameters = append(mediaParameters, pages.MediaParameter{Name: "Format", Value: format})
	mediaParameters = append(mediaParameters, pages.MediaParameter{Name: "Duration", Value: downloadInfo.MediaInfo.FormatDuration()})
	if videoQuality != "" {
		mediaParameters = append(mediaParameters, pages.MediaParameter{Name: "Video", Value: videoQuality})
	}
	if audioQuality != "" {
		mediaParameters = append(mediaParameters, pages.MediaParameter{Name: "Audio", Value: audioQuality})
	}
	mediaParameters = append(mediaParameters, pages.MediaParameter{Name: "File Size", Value: fileSize})
	if downloadInfo.MediaURL != "" {
		mediaParameters = append(mediaParameters,
			pages.MediaParameter{
				Name:     "Original Source",
				Value:    helper.MediaSourceFromURL(downloadInfo.MediaURL),
				URL:      downloadInfo.MediaURL,
				CopyIcon: icons.CopyURLIcon.SpriteHTML(),
			},
		)
	}

	shortURL, _ := h.shareLink.FindLastShortURL(
		ctx,
		helper.BuildMediaDownloadItemURL(ctx, downloadInfo.DownloadID),
	)
	if shortURL != "" {
		mediaParameters = append(mediaParameters,
			pages.MediaParameter{
				Type:     pages.MediaParameterTypeShareLink,
				Name:     "Share",
				Value:    "Short link",
				URL:      shortURL,
				CopyIcon: icons.CopyURLIcon.SpriteHTML(),
			},
		)
	}

	mediaStartPosition, _ := h.downloader.GetLastWatchPosition(ctx, req.authCtx, req.downloadID)

	systemInfo := h.downloader.SystemInfo()

	pageData := pages.WatchPageData{
		BasePaths:  paths.NewHttpPaths(),
		BaseValues: baseValues,
		BaseIcons:  pages.NewBaseIcons(),
		Paths: pages.PagePaths{
			Css:         cssPaths,
			JsScripts:   jsScripts,
			PwaManifest: pwaManifestPath,
			StreamURL:   streamURLPath,
		},
		Values: pages.WatchPageValues{
			ItemURL:              req.pageURL,
			ShowBackButton:       req.showBackButton,
			IsVideoPlayer:        isVideoPlayer,
			MediaTitle:           downloadInfo.MediaTitle,
			MediaDescription:     downloadInfo.MediaDescription,
			MediaParameters:      mediaParameters,
			ContentType:          contentType,
			MediaTitleImageURL:   titleImageURL,
			MediaStartPositionMs: uint32(mediaStartPosition.Milliseconds()),
			AboutDialog:          h.mappers.MapAboutDialogValues(systemInfo),
		},
	}

	if downloadInfo.MediaInfo != nil {
		pageData.Values.MediaIsAudioOnly = downloadInfo.MediaInfo.IsAudioOnly()
		pageData.Values.MediaIsShort = downloadInfo.MediaInfo.IsShort()
		pageData.Values.MediaLoopPlayback = pageData.Values.MediaIsShort || pageData.Values.MediaIsAudioOnly

		if downloadInfo.MediaInfo.IsVideo() {
			pageData.Values.MediaIsPortrait = downloadInfo.MediaInfo.VideoInfo.IsPortrait()
		}
	}

	// Set content type so browser renders HTML properly
	ctx.SetContentType(mime.TypeByExtension(".html"))

	// Execute template with PageTitle
	if err := h.templates.Pages[pages.WatchPage.Key()].ExecuteTemplate(ctx, pages.WatchPage.Key(), pageData); err != nil {
		fasthttpx.WriteErrorx(ctx, helper.ErrTemplateExecution(err))
		return
	}
}
