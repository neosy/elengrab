package downloader

import (
	"time"

	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/policy"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/dto"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/helper"
	ierrors "github.com/neosy/elengrab/internal/errors"
	"github.com/neosy/elengrab/internal/pkg/errorx"
	"github.com/neosy/elengrab/internal/pkg/errorx/exceptionx"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) PatchShareLinkHandler(ctx *fasthttp.RequestCtx) {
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

	if shareLink.IsDeterministic {
		fasthttpx.WriteErrorx(ctx, errorx.NewMessage("Only personal links can be edited", exceptionx.VALIDATE))
		return
	}

	var receivedReq dto.PatchShareLinkRequest
	if err := helper.DecodeJSONRequestBody(ctx, &receivedReq); err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	if err := h.validators.Validate.Struct(receivedReq); err != nil {
		fasthttpx.WriteErrorx(ctx, errorx.NewFromError(err, exceptionx.VALIDATE))
		return
	}

	now := time.Now()

	if receivedReq.IsExpired(now) {
		fasthttpx.WriteErrorx(ctx, errorx.NewMessage("Expiration date must be in the future", exceptionx.VALIDATE))
		return
	}

	expiresAt := receivedReq.ExpiresAt(now)

	downloadInfo, err := h.downloader.GetDownloadInfo(ctx, authCtx, shareLink.ResourceID)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	if err := downloadInfo.ValidateEditAccess(); err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	err = h.shareLink.UpdateExpiresAt(ctx, shareLink.LinkID, expiresAt)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	resp := dto.PatchShareLinkResponse{
		ExpiresText: helper.FormatExpirationText(now, expiresAt),
	}

	fasthttpx.WriteResponse(ctx, resp)
}
