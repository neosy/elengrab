package downloader

import (
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) ResolveShareLinkHandler(ctx *fasthttp.RequestCtx) {
	shareLink, downloadID, err := h.resolveShareLinkToDownloadID(ctx, true)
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
