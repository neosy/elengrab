package downloader

import (
	"bytes"
	"html/template"
	"mime"

	"github.com/neosy/elengrab/internal/api/rest/server/internal/clientcap"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/icons"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/menu"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages"
	contenttype "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages/content_type"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/paths"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/helper"
	pagesdata "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/pages_data"
	udto "github.com/neosy/elengrab/internal/app/usecases/dto"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/neosy/elengrab/internal/pkg/humanize"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) renderIndexPage(
	ctx *fasthttp.RequestCtx,
	authCtx dauth.AuthContext,
	query udto.MediaDownloadQuery,
) {
	var rowsBuf bytes.Buffer
	err := h.renderDownloadItemList(ctx, &rowsBuf, authCtx, query)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	cssPaths, err := h.assetPaths.IndexPageCssPaths()
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	caps := clientcap.Detect(string(ctx.UserAgent()))

	jsScripts, err := h.assetPaths.IndexPageJsPaths(caps.IsLegacyWebKit)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	pwaManifestPath, err := h.assetPaths.PwaManifestPath()
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	systemInfo := h.downloader.SystemInfo()

	baseValues := pages.NewBaseValues()
	baseValues.MetaOgItems = pagesdata.BuildMetaOgItems(helper.GetBaseURL(ctx))
	baseValues.SVGSymbolsHTML = icons.IndexPageSVGSymbols.RenderSVGSymbols()
	baseValues.ShowNavigationMenu = true
	baseValues.NavigationMenuItems = menu.NavigationMenuActions(authCtx.Login, h.downloader.CanCreateMediaDownload(authCtx))

	queryFilters := h.mappers.MapQueryFiltersDomainToFilters(query.Filters)

	pagesListValues := pagesdata.BuildPagesListValues(
		authCtx, query, queryFilters,
		pages.BuildContentTypeTabs(
			contenttype.BuildIndexPageContentTypes(authCtx, h.downloader),
			query.ContentType,
		),
		h.downloader,
		h.mappers,
	)
	pagesListValues.ResultNoRows = rowsBuf.Len() == 0
	pagesListValues.ResultRowsHTML = template.HTML(rowsBuf.String())
	pagesListValues.VideoPlayerMinimizeIcon = icons.VideoPlayerMinimizeIcon.SpriteHTML()
	pagesListValues.VideoPlayingIcon = icons.MediaVideoPlayingIcon.SpriteHTML()
	pagesListValues.AudioPlayingIcon = icons.MediaAudioPlayingIcon.SpriteHTML()
	pagesListValues.AudioNoteIcon = icons.MediaAudioNoteIcon.SpriteHTML()
	pagesListValues.PlayIcon = icons.MediaAudioPlayIcon.SpriteHTML()
	pagesListValues.PauseIcon = icons.MediaAudioPauseIcon.SpriteHTML()

	pagesListValues.AboutDialog = h.mappers.MapAboutDialogValues(systemInfo)

	uploadMenu, err := h.renderUploadMenu(authCtx.Login, pagesListValues.HasCreateAccess)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	if uploadMenu != nil {
		pagesListValues.UploadMenuContent = template.HTML(uploadMenu.String())
	}

	pageData := pages.IndexPageData{
		BasePaths:  paths.NewHttpPaths(),
		BaseValues: baseValues,
		BaseIcons:  pages.NewBaseIcons(),
		Paths: pages.PagePaths{
			Css:         cssPaths,
			JsScripts:   jsScripts,
			PwaManifest: pwaManifestPath,
		},
		Values: pages.IndexPageValues{
			PagesListValues: pagesListValues,

			GrabForm: pages.MediaGrabForm{
				InputPlaceholder:   pages.IndexGrabFormInputPlaceholder,
				SettingsButtonIcon: icons.IndexGrabSettingsButtonIcon.HTML(),
				GetButtonTitle:     pages.IndexGrabGetButtonTitle,
				GetButtonIcon:      icons.IndexGrabGetButtonIcon.HTML(),
			},

			DiskFree: humanize.Bytes(int64(systemInfo.DiskFree)),
			DiskUsed: humanize.Bytes(int64(systemInfo.DiskUsed)),
		},
	}

	// Set content type so browser renders HTML properly
	ctx.SetContentType(mime.TypeByExtension(".html"))

	// Execute template with PageTitle
	if err := h.templates.Pages[pages.IndexPage.Key()].ExecuteTemplate(ctx, pages.IndexPage.Key(), pageData); err != nil {
		fasthttpx.WriteErrorx(ctx, helper.ErrTemplateExecution(err))
		return
	}
}
