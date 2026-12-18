package downloader

import (
	"time"

	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/policy"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/dto"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/helper"
	ucdto "github.com/neosy/elengrab/internal/app/usecases/dto"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	"github.com/neosy/elengrab/internal/pkg/errorx"
	"github.com/neosy/elengrab/internal/pkg/errorx/exceptionx"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/neosy/elengrab/internal/pkg/idcodec"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) CreateShareLinkHandler(ctx *fasthttp.RequestCtx) {
	authCtx := policy.ResolveUserOrAnonym(ctx)

	downloadID, err := helper.ExtractDownloadID(ctx)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	var receivedReq dto.CreateShareLinkRequest
	if err := helper.DecodeJSONRequestBody(ctx, &receivedReq); err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	if err := h.validators.Validate.Struct(receivedReq); err != nil {
		fasthttpx.WriteErrorx(ctx, errorx.NewFromError(err, exceptionx.VALIDATE))
		return
	}

	// Non-deterministic links are regular shares and can have multiple instances.
	// Deterministic links are shared via the system share dialog and always have a single instance.
	if receivedReq.NonDeterministic {
		err = h.downloader.ValidateDownloadEditAccess(ctx, authCtx, downloadID)
		if err != nil {
			fasthttpx.WriteErrorx(ctx, err)
			return
		}
	} else {
		err = h.downloader.ValidateDownloadVisibilityAccess(ctx, authCtx, downloadID)
		if err != nil {
			fasthttpx.WriteErrorx(ctx, err)
			return
		}
	}

	url, err := h.shareLink.GetOrCreateShareLink(
		ctx,
		ucdto.CreateShareLinkRequest{
			URL:           helper.BuildMediaDownloadItemURL(ctx, downloadID),
			TTL:           time.Duration(receivedReq.TTL_Days) * time.Hour * 24,
			Deterministic: !receivedReq.NonDeterministic,
			ResourceType:  dtypes.ShareResourceTypeMediaDownload,
			ResourceID:    downloadID,
			UserID:        authCtx.UserID,
		},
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

	downloadChanged := ucdto.MediaDownloadChanged{
		DownloadID: downloadID,
	}
	downloadChanged.MarkShareLinkChanges()
	h.downloader.NotifyDownloadChanged(ctx, downloadChanged)

	resp := dto.ShareLinkResponse{
		DownloadID: idcodec.EncodeUUIDBase64URL(downloadID),
		URL:        url,
	}

	fasthttpx.WriteResponse(ctx, resp)
}
