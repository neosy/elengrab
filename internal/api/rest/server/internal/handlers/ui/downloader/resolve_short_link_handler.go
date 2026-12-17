package downloader

import (
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) ResolveShortLinkHandler(ctx *fasthttp.RequestCtx) {
	shareLink, downloadID, err := h.resolveShortLinkToDownloadID(ctx, true)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	h.renderMediaItemPage(ctx,
		renderWatchPageRequest{
			pageURL:    shareLink.linkURL,
			downloadID: downloadID,

			showBackButton: false,

			shareLink: shareLink,
		},
	)
}
