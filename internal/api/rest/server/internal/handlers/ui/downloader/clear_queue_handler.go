package downloader

import (
	"encoding/json"

	apierrors "github.com/neosy/elengrab/internal/api/errors"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/policy"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/dto"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/types"
	"github.com/neosy/elengrab/internal/pkg/errorx"
	"github.com/neosy/elengrab/internal/pkg/errorx/exceptionx"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	nfasthttp "github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) ClearQueueHandler(ctx *fasthttp.RequestCtx) {
	authCtx, err := policy.EnsureUser(ctx)
	if err != nil {
		nfasthttp.WriteErrorx(ctx, err)
		return
	}

	var req dto.ClearQueueRequest

	err = json.Unmarshal(ctx.PostBody(), &req)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, errorx.NewFromError(err, exceptionx.VALIDATE))
		return
	}

	err = h.validators.Validate.Struct(req)
	if err != nil {
		nfasthttp.WriteErrorx(ctx, errorx.NewFromError(err, exceptionx.VALIDATE))
		return
	}

	scope := types.ParseClearQueueScopeOrDefault(req.Scope)

	switch scope {
	case types.ClearQueueScopeCurrentUser:
		user, err := h.authWeb.GetByLogin(ctx, req.UserName)
		if err != nil {
			fasthttpx.WriteErrorx(ctx, apierrors.ErrUserNameIsIncorrect.Wrap(err))
			return
		}
		err = h.downloader.ClearUserDownloadQueue(ctx, authCtx, user.UserID)
		if err != nil {
			nfasthttp.WriteErrorx(ctx, err)
			return
		}
	case types.ClearQueueScopeAll:
		err := h.downloader.ClearAllDownloadQueues(ctx, authCtx)
		if err != nil {
			nfasthttp.WriteErrorx(ctx, err)
			return
		}
	default:
		nfasthttp.WriteErrorx(ctx, errorx.NewHTTPMessage("Invalid clear queue scope", fasthttp.StatusBadRequest))
		return
	}

	fasthttpx.WriteResponse(ctx, nil)
}
