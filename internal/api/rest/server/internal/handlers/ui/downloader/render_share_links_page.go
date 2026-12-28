package downloader

import (
	"bytes"
	"mime"
	"time"

	"github.com/neosy/elengrab/internal/api/rest/server/internal/clientcap"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/icons"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/paths"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/helper"
	pagesdata "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/pages_data"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) renderShareLinksPage(
	ctx *fasthttp.RequestCtx,
	buf *bytes.Buffer,
	authCtx dauth.AuthContext,
) error {
	shareLinks, err := h.prepareShareLinks(ctx, authCtx)
	if err != nil {
		return err
	}

	cssPaths, err := h.assetPaths.ShareLinksPageCssPaths()
	if err != nil {
		return err
	}

	caps := clientcap.Detect(string(ctx.UserAgent()))

	jsScripts, err := h.assetPaths.ShareLinksPageJsPaths(caps.IsLegacyWebKit)
	if err != nil {
		return err
	}

	pwaManifestPath, err := h.assetPaths.PwaManifestPath()
	if err != nil {
		return err
	}

	systemInfo := h.downloader.SystemInfo()

	baseValues := pages.NewBaseValues()
	baseValues.MetaOgItems = pagesdata.BuildMetaOgItems(helper.GetBaseURL(ctx))
	baseValues.SVGSymbolsHTML = icons.BaseSVGSymbols.RenderSVGSymbols()
	baseValues.Dialogs.About = h.mappers.MapAboutDialogValues(systemInfo)

	pageValues := pages.ShareLinksPageValues{
		BasePageValues: pagesdata.BuildBasePageValues(
			authCtx,
			h.downloader.DemoMode(),
			systemInfo,
			h.downloader.HasCreateMediaDownloadAccess,
			h.downloader.HasWriteAccess,
		),
		Links:           shareLinks,
		ShareLinkDialog: h.mappers.MapShareLinkDialogValues(),
	}

	pageData := pages.ShareLinksPageData{
		BasePaths:  paths.NewHttpPaths(),
		BaseValues: baseValues,
		BaseIcons:  pages.NewBaseIcons(),
		Paths: pages.PagePaths{
			Css:         cssPaths,
			JsScripts:   jsScripts,
			PwaManifest: pwaManifestPath,
		},
		Values: pageValues,
	}

	// Set content type so browser renders HTML properly
	ctx.SetContentType(mime.TypeByExtension(".html"))

	// Execute template with PageTitle
	err = h.templates.Pages[pages.ShareLinksPage.Key()].ExecuteTemplate(buf, pages.ShareLinksPage.Key(), pageData)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, helper.ErrTemplateExecution(err))
		return err
	}

	return nil
}

func (h *DownloaderHandlers) prepareShareLinks(
	ctx *fasthttp.RequestCtx,
	authCtx dauth.AuthContext,
) ([]pages.ShareLinksPageValueLink, error) {
	items, err := h.downloader.GetShareLinks(ctx, authCtx)
	if err != nil {
		return nil, err
	}

	links := make([]pages.ShareLinksPageValueLink, 0, len(items))

	now := time.Now()

	for _, item := range items {
		if item.DownloadInfo == nil {
			continue
		}

		linkURl, err := helper.EnsureAbsoluteURL(ctx, item.LinkURL)
		if err != nil {
			continue
		}

		var userName string
		if item.OwnerID != nil && authCtx.UserID == *item.OwnerID {
			userName = helper.UserDisplayName(
				authCtx.UserID,
				authCtx.Login,
				authCtx.UserType(),
				authCtx.UserID,
			)
		}

		if userName == "" && !authCtx.IsAnonymous() {
			user, _ := h.authWeb.FindByUserID(ctx, authCtx.UserID)
			userName = helper.UserDisplayName(
				user.UserID,
				user.Login,
				user.UserType(),
				user.UserID,
			)
		}

		links = append(links,
			pages.ShareLinksPageValueLink{
				Title: item.DownloadInfo.MediaTitle,

				LinkURL:     linkURl,
				ExpiresText: helper.FormatExpirationText(now, &item.ExpiresAt),
				Expired:     item.Expired,

				ThumbnailURL: helper.BuildMediaDownloadImageURL(item.DownloadInfo),

				TypeLabel: item.ShareType.Label(),
				OwnerName: userName,

				EditIcon:   icons.EditIcon.SpriteHTML(),
				CopyIcon:   icons.CopyIcon.SpriteHTML(),
				CopiedIcon: icons.CheckIcon.SpriteHTML(),
				DeleteIcon: icons.DeleteTrashIcon.SpriteHTML(),

				EditDisabled: item.IsDeterministic,
			},
		)
	}

	return links, nil
}
