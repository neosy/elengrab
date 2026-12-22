package downloader

import (
	"bytes"

	apierrors "github.com/neosy/elengrab/internal/api/errors"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/policy"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/helper"
	qkeys "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/query_keys"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/types"
	"github.com/neosy/elengrab/internal/pkg/errorx"
	"github.com/neosy/elengrab/internal/pkg/errorx/exceptionx"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/neosy/elengrab/internal/pkg/idcodec"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) UserDownloadsPageHandler(ctx *fasthttp.RequestCtx) {
	if h.redirectIfAuthRequired(ctx) {
		return
	}

	authCtx := policy.ResolveUserOrAnonym(ctx)

	login, ok := ctx.UserValue(qkeys.UserLoginKey.String()).(string)
	if !ok || login == "" {
		fasthttpx.WriteErrorx(ctx, apierrors.ErrUserNameIsRequired)
		return
	}

	user, err := h.authWeb.GetByLogin(ctx, login)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, apierrors.ErrUserNameIsIncorrect.Wrap(err))
		return
	}

	searchValues, err := helper.ParseSearchGetRequest(ctx)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, errorx.NewFromError(err, exceptionx.VALIDATE))
		return
	}

	if searchValues.Parameters.Filters == nil {
		searchValues.Parameters.Filters = types.NewQueryFilters()
	}

	searchValues.Parameters.Filters.Add(qkeys.UserIDKey, idcodec.EncodeUUIDBase64URL(user.UserID))

	query, err := h.mappers.MapSearchValuesToUsecaseQuery(searchValues)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, errorx.NewFromError(err, exceptionx.VALIDATE))
		return
	}

	if ctx.IsHead() {
		fasthttpx.WriteHTMLHeadResponse(ctx)
		return
	}

	var bodyBuffer bytes.Buffer
	err = h.renderUserDownloadsPage(ctx, &bodyBuffer, authCtx, *user, query)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	ctx.SetStatusCode(fasthttp.StatusOK)
	ctx.SetBody(bodyBuffer.Bytes())
}
