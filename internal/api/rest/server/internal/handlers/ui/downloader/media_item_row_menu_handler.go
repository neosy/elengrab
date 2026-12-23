package downloader

import (
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/menu"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/paths"
	tkeys "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/template_keys"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/policy"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/helper"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/neosy/elengrab/internal/pkg/idcodec"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) MediaItemRowMenuHandler(ctx *fasthttp.RequestCtx) {
	authCtx := policy.ResolveUserOrAnonym(ctx)

	downloadID, err := helper.ExtractDownloadID(ctx)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	downloadInfo, err := h.downloader.GetDownloadInfo(ctx, authCtx, downloadID)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	if ctx.IsHead() {
		fasthttpx.WriteHTMLHeadResponse(ctx)
		return
	}

	var errorMessage string
	if downloadInfo.MediaDownload != nil && downloadInfo.MediaDownload.ErrorMessage != nil {
		errorMessage = *downloadInfo.MediaDownload.ErrorMessage
	}

	shareLink, _ := h.shareLink.ResolveShortLinkByURL(ctx, helper.BuildMediaDownloadItemURL(ctx, downloadInfo.DownloadID))

	extraData := make(map[string]any)
	extraData[tkeys.MenuActionsKey] = menu.RowMenuActions(
		map[string]string{
			menu.RowMenuActionItemIDKey: idcodec.EncodeUUIDBase64URL(downloadID),
			menu.RowMenuActionURLKey:    downloadInfo.MediaURL,
		},
		downloadInfo.Status,
		downloadInfo.MediaDownload.SourceType,
		downloadInfo.HasEditAccess,
		downloadInfo.HasDeleteAccess,
		menu.WithErrorText(errorMessage),
		menu.WithShareLink(shareLink),
		menu.WithMetadata(downloadInfo.MediaInfo != nil),
		menu.WithVisibility(downloadInfo.Visibility),
	)

	pageData := pages.PageFragmentData{
		BasePaths: paths.NewHttpPaths(),
		Extra:     extraData,
	}

	// Execute template
	err = h.templates.Base.ExecuteTemplate(ctx, tkeys.MenuContentKey, pageData)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, helper.ErrTemplateExecution(err))
	}
}
