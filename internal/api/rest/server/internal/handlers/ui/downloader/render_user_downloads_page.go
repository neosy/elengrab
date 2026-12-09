package downloader

import (
	"bytes"
	"fmt"
	"html/template"
	"mime"

	"github.com/neosy/elengrab/internal/api/rest/server/internal/clientcap"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/icons"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages/actions"
	contenttype "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages/content_type"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/paths"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/helper"
	pagesdata "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/pages_data"
	"github.com/neosy/elengrab/internal/app/usecases/dto"
	udto "github.com/neosy/elengrab/internal/app/usecases/dto"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/neosy/elengrab/internal/pkg/humanize"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) renderUserDownloadsPage(
	ctx *fasthttp.RequestCtx,
	authCtx dauth.AuthContext,
	pageUser dto.AuthUserResponse,
	query udto.MediaDownloadQuery,
) {
	var rowsBuf bytes.Buffer
	err := h.renderDownloadItemList(ctx, &rowsBuf, authCtx, query)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	itemsCount, _ := h.downloader.CountUserDownloads(ctx, authCtx, pageUser.UserID)

	cssPaths, err := h.assetPaths.UserDownloadsPageCssPaths()
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	caps := clientcap.Detect(string(ctx.UserAgent()))

	jsScripts, err := h.assetPaths.UserDownloadsPageJsPaths(caps.IsLegacyWebKit)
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

	queryFilters, err = h.prepareSearchQueryFilters(ctx, queryFilters)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	userDisplayName := helper.UserDisplayName(
		pageUser.UserID,
		pageUser.Login,
		pageUser.UserType(),
		authCtx.UserID,
	)

	isCurrentUserPage := authCtx.UserID == pageUser.UserID

	userHeaderPageData := helper.BuildUserDownloadsHeaderPageData(ctx, pageUser.Login, userDisplayName, isCurrentUserPage)

	systemInfo := h.downloader.SystemInfo()

	baseValues := pages.NewBaseValues()
	baseValues.Title = fmt.Sprintf("%s - %s", userDisplayName, pages.AppName)
	baseValues.MetaOgItems = pagesdata.BuildMetaOgItems(helper.GetBaseURL(ctx))

	pagesListValues := pagesdata.BuildPagesListValues(
		authCtx, query, queryFilters,
		pages.BuildContentTypeTabs(
			contenttype.BuildUserDownloadsPageContentTypes(authCtx, h.downloader, isCurrentUserPage),
			query.ContentType,
		),
		h.downloader,
	)
	pagesListValues.Actions = actions.BuildUserDownloadsPageActions(authCtx, query.ContentType, isCurrentUserPage)
	pagesListValues.ItemsCount = itemsCount
	pagesListValues.HasCreateAccess = isCurrentUserPage && pagesListValues.HasCreateAccess
	pagesListValues.ResultNoRows = rowsBuf.Len() == 0
	pagesListValues.ResultRowsHTML = template.HTML(rowsBuf.String())
	pagesListValues.VideoPlayerMinimizeIcon = icons.VideoPlayerMinimizeIcon.FileRaw()
	pagesListValues.VideoPlayingIcon = icons.MediaVideoPlayingIcon.FileRaw()
	pagesListValues.AudioPlayingIcon = icons.MediaAudioPlayingIcon.FileRaw()
	pagesListValues.AudioNoteIcon = icons.MediaAudioNoteIcon.FileRaw()
	pagesListValues.PlayIcon = icons.MediaAudioPlayIcon.FileRaw()
	pagesListValues.PauseIcon = icons.MediaAudioPauseIcon.FileRaw()

	pagesListValues.AboutDialog = h.mappers.MapAboutDialogValues(systemInfo)
	pagesListValues.UploadFileDialog = h.mappers.MapUploadFileDialogValues()
	pagesListValues.DownloadListDialog = h.mappers.MapDownloadListDialogValues()

	if pagesListValues.HasCreateAccess {
		uploadMenu, err := h.renderUploadMenu(authCtx.Login, true)
		if err != nil {
			fasthttpx.WriteErrorx(ctx, err)
			return
		}

		if uploadMenu != nil {
			pagesListValues.UploadMenuContent = template.HTML(uploadMenu.String())
		}
	}

	pageData := pages.UserDownloadsPageData{
		BasePaths:  paths.NewHttpPaths(),
		BaseValues: baseValues,
		Paths: pages.PagePaths{
			Css:         cssPaths,
			JsScripts:   jsScripts,
			PwaManifest: pwaManifestPath,
		},
		Values: pages.UserDownloadsPageValues{
			PagesListValues: pagesListValues,

			GrabForm: pages.MediaGrabForm{
				InputPlaceholder:   pages.IndexGrabFormInputPlaceholder,
				SettingsButtonIcon: icons.IndexGrabSettingsButtonIcon.FileRaw(),
				GetButtonTitle:     pages.IndexGrabGetButtonTitle,
				GetButtonIcon:      icons.IndexGrabGetButtonIcon.FileRaw(),
			},

			UserHeader: userHeaderPageData,

			DiskFree: humanize.Bytes(int64(systemInfo.DiskFree)),
			DiskUsed: humanize.Bytes(int64(systemInfo.DiskUsed)),
		},
	}

	// Set content type so browser renders HTML properly
	ctx.SetContentType(mime.TypeByExtension(".html"))

	// Execute template with PageTitle
	if err := h.templates.Pages[pages.UserDownloadsPage.Key()].ExecuteTemplate(ctx, pages.UserDownloadsPage.Key(), pageData); err != nil {
		fasthttpx.WriteErrorx(ctx, helper.ErrTemplateExecution(err))
		return
	}
}
