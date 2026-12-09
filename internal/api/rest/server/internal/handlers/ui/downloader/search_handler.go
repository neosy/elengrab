package downloader

import (
	"bytes"
	"encoding/json"

	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages/actions"
	ptypes "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages/types"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/policy"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/dto"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/helper"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/types"
	httppaths "github.com/neosy/elengrab/internal/api/rest/server/internal/paths"
	"github.com/neosy/elengrab/internal/pkg/errorx"
	"github.com/neosy/elengrab/internal/pkg/errorx/exceptionx"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	nfasthttp "github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) SearchHandler(ctx *fasthttp.RequestCtx) {
	authCtx := policy.ResolveUserOrAnonym(ctx)

	var (
		searchValues types.SearchValues
		err          error
	)

	if string(ctx.Request.Header.ContentType()) == "application/json" {
		var req dto.SearchRequest

		err := json.Unmarshal(ctx.PostBody(), &req)
		if err != nil {
			fasthttpx.WriteErrorx(ctx, errorx.NewFromError(err, exceptionx.VALIDATE))
			return
		}

		err = h.validators.Validate.Struct(req)
		if err != nil {
			nfasthttp.WriteErrorx(ctx, errorx.NewFromError(err, exceptionx.VALIDATE))
			return
		}

		searchValues, err = h.mappers.MapSearchRequestToSearchValues(req)
		if err != nil {
			nfasthttp.WriteErrorx(ctx, errorx.NewFromError(err, exceptionx.VALIDATE))
			return
		}

	} else {
		searchValues, err = helper.ParseSearchPostRequest(ctx)
		if err != nil {
			nfasthttp.WriteErrorx(ctx, errorx.NewFromError(err, exceptionx.VALIDATE))
			return
		}
	}

	searchValues.Filters, err = h.restoreSearchQueryFilters(ctx, searchValues.Filters)
	if err != nil {
		nfasthttp.WriteErrorx(ctx, err)
		return
	}

	query, err := h.mappers.MapSearchValuesToUsecaseQuery(searchValues)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, errorx.NewFromError(err, exceptionx.VALIDATE))
		return
	}

	var rowsActions []ptypes.ActionItem

	if httppaths.IsUserPagePath(searchValues.PagePath) {
		isCurrentUserPage := authCtx.UserID == searchValues.UserID()
		rowsActions = actions.BuildUserDownloadsPageActions(authCtx, query.ContentType, isCurrentUserPage)
	}

	var bodyBuffer bytes.Buffer
	err = h.renderDownloadRows(ctx, authCtx, query, rowsActions, &bodyBuffer)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	ctx.SetStatusCode(fasthttp.StatusOK)
	ctx.SetBody(bodyBuffer.Bytes())
}
