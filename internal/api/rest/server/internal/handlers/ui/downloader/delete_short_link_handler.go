package downloader

import (
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/policy"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/dto"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/helper"
	ucdto "github.com/neosy/elengrab/internal/app/usecases/dto"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	nfasthttp "github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/neosy/elengrab/internal/pkg/idcodec"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) DeleteShortLinkHandler(ctx *fasthttp.RequestCtx) {
	authCtx, err := policy.ResolveUserOrFallback(ctx, h.appMode)
	if err != nil {
		nfasthttp.WriteErrorx(ctx, err)
		return
	}

	downloadID, err := helper.ExtractDownloadID(ctx)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	err = h.downloader.ValidateDownloadVisibilityAccess(ctx, authCtx, downloadID)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	err = h.linkWeb.DeleteShortLinkByURL(
		ctx,
		helper.BuildMediaDownloadItemURL(ctx, downloadID),
	)
	if err != nil {
		nfasthttp.WriteErrorx(ctx, err)
		return
	}

	downloadChanged := ucdto.MediaDownloadChanged{
		DownloadID: downloadID,
	}
	downloadChanged.MarkShareLinkChanges()
	h.downloader.NotifyDownloadChanged(ctx, downloadChanged)

	resp := dto.DeleteDownloadShareLinkResponse{
		DownloadID: idcodec.EncodeUUIDBase64URL(downloadID),
	}

	nfasthttp.WriteResponse(ctx, resp)
}
