package downloader

import (
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/dto"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/helper"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/neosy/elengrab/internal/pkg/idcodec"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) GetMediaDownloadShortLinkHandler(ctx *fasthttp.RequestCtx) {
	downloadID, err := helper.ExtractDownloadID(ctx)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	url, err := h.shareLink.GetLastShortURL(
		ctx,
		helper.BuildMediaDownloadItemURL(ctx, downloadID),
	)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	url, err = helper.EnsureAbsoluteURL(ctx, url)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	if ctx.IsHead() {
		fasthttpx.WriteJSONHeadResponse(ctx)
		return
	}

	h.downloader.NotifyDownloadUpdated(ctx, downloadID)

	resp := dto.ShareLinkResponse{
		DownloadID: idcodec.EncodeUUIDBase64URL(downloadID),
		URL:        url,
	}

	fasthttpx.WriteResponse(ctx, resp)
}
