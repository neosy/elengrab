package downloader

import (
	"bytes"
	"html/template"
	"mime"

	"uuid"

	"github.com/neosy/elengrab/internal/api/rest/server/internal/clientcap"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/icons"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages"
	contenttype "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages/content_type"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/paths"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/helper"
	pagesdata "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/pages_data"
	qkeys "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/query_keys"
	udto "github.com/neosy/elengrab/internal/app/usecases/dto"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/neosy/elengrab/internal/pkg/idcodec"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) renderChannelPage(
	ctx *fasthttp.RequestCtx,
	authCtx dauth.AuthContext,
	channelID uuid.UUID,
	query udto.MediaDownloadQuery,
) {
	var rowsBuf bytes.Buffer
	err := h.renderDownloadItemList(ctx, &rowsBuf, authCtx, query)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	itemsCount, _ := h.downloader.CountChannelDownloads(ctx, authCtx, channelID)

	cssPaths, err := h.assetPaths.ChannelPageCssPaths()
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	caps := clientcap.Detect(string(ctx.UserAgent()))

	jsScripts, err := h.assetPaths.ChannelPageJsPaths(caps.IsLegacyWebKit)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	pwaManifestPath, err := h.assetPaths.PwaManifestPath()
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	queryFilters := h.mappers.MapQueryFiltersDomainToFilters(query.Filters)

	channelHeaderPageData := pages.ChannelHeader{}
	if filterChannelID, exists := queryFilters.Find(qkeys.ChannelIDKey); exists {
		channelID, _ := idcodec.DecodeUUIDBase64URL(filterChannelID.Value)
		if channelID != uuid.Nil() {
			channelHeaderPageData = h.buildChannelHeaderPageData(ctx, channelID)
		}
	}

	systemInfo := h.downloader.SystemInfo()

	baseValues := pages.NewBaseValues()
	baseValues.MetaOgItems = pagesdata.BuildMetaOgItems(helper.GetBaseURL(ctx))
	baseValues.SVGSymbolsHTML = icons.ChannelPageSVGSymbols.RenderSVGSymbols()
	baseValues.Dialogs.About = h.mappers.MapAboutDialogValues(systemInfo)

	pagesListValues := pagesdata.BuildPagesListValues(
		authCtx, query, queryFilters,
		pages.BuildContentTypeTabs(
			contenttype.BuildChannelPageContentTypes(authCtx, h.downloader),
			query.ContentType,
		),
		h.downloader,
		systemInfo,
		h.mappers,
	)
	pagesListValues.ItemsCount = itemsCount
	pagesListValues.ResultNoRows = rowsBuf.Len() == 0
	pagesListValues.ResultRowsHTML = template.HTML(rowsBuf.String())
	pagesListValues.VideoPlayerMinimizeIcon = icons.VideoPlayerMinimizeIcon.SpriteHTML()
	pagesListValues.VideoPlayingIcon = icons.MediaVideoPlayingIcon.SpriteHTML()
	pagesListValues.AudioPlayingIcon = icons.MediaAudioPlayingIcon.SpriteHTML()
	pagesListValues.AudioNoteIcon = icons.MediaAudioNoteIcon.SpriteHTML()
	pagesListValues.PlayIcon = icons.MediaAudioPlayIcon.SpriteHTML()
	pagesListValues.PauseIcon = icons.MediaAudioPauseIcon.SpriteHTML()

	pageData := pages.ChannelPageData{
		BasePaths:  paths.NewHttpPaths(),
		BaseValues: baseValues,
		BaseIcons:  pages.NewBaseIcons(),
		Paths: pages.PagePaths{
			Css:         cssPaths,
			JsScripts:   jsScripts,
			PwaManifest: pwaManifestPath,
		},
		Values: pages.ChannelPageValues{
			PagesListValues: pagesListValues,

			ChannelHeader: channelHeaderPageData,
		},
	}

	// Set content type so browser renders HTML properly
	ctx.SetContentType(mime.TypeByExtension(".html"))

	// Execute template with PageTitle
	if err := h.templates.Pages[pages.ChannelPage.Key()].ExecuteTemplate(ctx, pages.ChannelPage.Key(), pageData); err != nil {
		fasthttpx.WriteErrorx(ctx, helper.ErrTemplateExecution(err))
		return
	}
}
