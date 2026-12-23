package downloader

import (
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/policy"
	ucdto "github.com/neosy/elengrab/internal/app/usecases/dto"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	ierrors "github.com/neosy/elengrab/internal/errors"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) DeleteShareLinkHandler(ctx *fasthttp.RequestCtx) {
	authCtx, err := policy.ResolveUserOrFallback(ctx, h.appMode)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	if !h.downloader.HasWriteAccess(authCtx) {
		fasthttpx.WriteErrorx(ctx, ierrors.ErrAccessDenied)
		return
	}

	shareLink, err := h.resolveShareLink(ctx, false)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	h.deleteShareLinkHandler(ctx, authCtx, shareLink)
}

func (h *DownloaderHandlers) DeleteShortLinkHandler(ctx *fasthttp.RequestCtx) {
	authCtx, err := policy.ResolveUserOrFallback(ctx, h.appMode)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	if !h.downloader.HasWriteAccess(authCtx) {
		fasthttpx.WriteErrorx(ctx, ierrors.ErrAccessDenied)
		return
	}

	shareLink, err := h.resolveShortLink(ctx, false)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	h.deleteShareLinkHandler(ctx, authCtx, shareLink)
}

func (h *DownloaderHandlers) deleteShareLinkHandler(
	ctx *fasthttp.RequestCtx,
	authCtx dauth.AuthContext,
	shareLink *shareLink,
) {
	downloadInfo, err := h.downloader.GetDownloadInfo(ctx, authCtx, shareLink.ResourceID)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	if err := downloadInfo.ValidateEditAccess(); err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	err = h.shareLink.DeleteByCode(ctx, shareLink.Code)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	downloadChanged := ucdto.MediaDownloadChanged{
		DownloadID: downloadInfo.DownloadID,
	}
	downloadChanged.MarkShareLinkChanges()
	h.downloader.NotifyDownloadChanged(ctx, downloadChanged)

	ctx.SetStatusCode(fasthttp.StatusOK)
}
