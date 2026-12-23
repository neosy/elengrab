package downloader

import (
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/policy"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/consts"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/dto"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/helper"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) GetShareLinkDetailsHandler(ctx *fasthttp.RequestCtx) {
	authCtx, err := policy.EnsureUser(ctx)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	if ctx.IsHead() {
		fasthttpx.WriteHTMLHeadResponse(ctx)
		return
	}

	shareLink, downloadID, err := h.resolveShareLinkToDownloadID(ctx, false)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	downloadInfo, err := h.downloader.GetDownloadInfo(ctx, authCtx, downloadID)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	if err := downloadInfo.ValidateEditAccess(); err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	var expiresAt *string
	if !shareLink.ExpiresAt.IsZero() {
		expiresAt = new(shareLink.ExpiresAt.Format(consts.DateFormate))
	}

	linkURL, err := helper.EnsureAbsoluteURL(ctx, shareLink.linkURL)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	shareLinkDetails := dto.ShareLinkDetailsResponse{
		Code:      shareLink.Code,
		LinkURL:   linkURL,
		ExpiresAt: expiresAt,
	}

	fasthttpx.WriteResponse(ctx, shareLinkDetails)
}
