package downloader

import (
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/policy"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/dto"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/helper"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) PatchMediaByDownloadIDHandler(ctx *fasthttp.RequestCtx) {
	authCtx, err := policy.ResolveUserOrFallback(ctx, h.appMode)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	downloadID, err := helper.ExtractDownloadID(ctx)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	var receivedReq dto.PatchMediaByDownloadIDRequest
	if err := helper.DecodeJSONRequestBody(ctx, &receivedReq); err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	req, err := h.mappers.MapPatchMediaRequestToUsecase(downloadID, receivedReq)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	err = h.downloader.PatchMediaDownload(ctx, authCtx, req)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	fasthttpx.WriteResponse(ctx, nil)
}
