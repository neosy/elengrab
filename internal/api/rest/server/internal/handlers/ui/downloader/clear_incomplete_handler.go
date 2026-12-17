package downloader

import (
	apierrors "github.com/neosy/elengrab/internal/api/errors"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/policy"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/dto"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/helper"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/types"
	"github.com/neosy/elengrab/internal/pkg/errorx"
	"github.com/neosy/elengrab/internal/pkg/errorx/exceptionx"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) ClearIncompleteHandler(ctx *fasthttp.RequestCtx) {
	authCtx, err := policy.EnsureUser(ctx)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	var req dto.ClearIncompleteRequest

	if err := helper.DecodeJSONRequestBody(ctx, &req); err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	err = h.validators.Validate.Struct(req)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, errorx.NewFromError(err, exceptionx.VALIDATE))
		return
	}

	scope := types.ParseClearScopeOrDefault(req.Scope)

	switch scope {
	case types.ClearScopePageUser:
		user, err := h.authWeb.GetByLogin(ctx, req.UserName)
		if err != nil {
			fasthttpx.WriteErrorx(ctx, apierrors.ErrUserNameIsIncorrect.Wrap(err))
			return
		}
		err = h.downloader.ClearUserIncompleteDownloads(ctx, authCtx, user.UserID)
		if err != nil {
			fasthttpx.WriteErrorx(ctx, err)
			return
		}
	case types.ClearScopeAll:
		err := h.downloader.ClearAllIncompleteDownloads(ctx, authCtx)
		if err != nil {
			fasthttpx.WriteErrorx(ctx, err)
			return
		}
	default:
		fasthttpx.WriteErrorx(ctx, errorx.NewHTTPMessage("Invalid incomplete downloads scope", fasthttp.StatusBadRequest))
		return
	}

	fasthttpx.WriteResponse(ctx, nil)
}
