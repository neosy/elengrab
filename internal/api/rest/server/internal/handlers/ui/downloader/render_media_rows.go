package downloader

import (
	"bytes"
	"html/template"

	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages"
	ptypes "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages/types"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/paths"
	tkeys "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/template_keys"
	qkeys "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/query_keys"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/types"
	udto "github.com/neosy/elengrab/internal/app/usecases/dto"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) renderDownloadRows(
	ctx *fasthttp.RequestCtx,
	authCtx dauth.AuthContext,
	query udto.MediaDownloadQuery,
	actions []ptypes.ActionItem,
	output *bytes.Buffer,
) error {
	var rowsBuf bytes.Buffer
	err := h.renderDownloadItemList(ctx, &rowsBuf, authCtx, query)
	if err != nil {
		return err
	}

	queryFilters := h.mappers.MapQueryFiltersDomainToFilters(query.Filters)

	searchQueryFilters, err := h.prepareSearchQueryFilters(ctx, queryFilters)
	if err != nil {
		return err
	}

	searchParam := types.NewSearchParameters()
	searchParam.AddValues(query.ContentType, query.ViewMode, searchQueryFilters, dtypes.QueryMediaDownloadCursor{})

	searchFilters := searchQueryFilters.FilterByKeys(qkeys.SearchFilterKeys)
	searchParamFilters := searchParam.QueryFilters()

	pageData := pages.RowsFragmentData{
		BasePaths: paths.NewHttpPaths(),
		Values: &pages.RowsFragmentValues{
			HasSearchFilters:     searchFilters.Len() != 0 || searchParamFilters.Len() != 0,
			SearchFiltersJSON:    string(searchFilters.BuildJSON()),
			SearchParametersJSON: string(searchParam.BuildJSON()),
			SearchParameters:     template.HTML(searchParam.EncodeShortQueryValue()),

			Actions: actions,

			ResultNoRows:   rowsBuf.Len() == 0,
			ResultRowsHTML: template.HTML(rowsBuf.String()),
		},
	}

	if err := h.templates.Base.ExecuteTemplate(output, tkeys.ResultRowsKey, pageData); err != nil {
		return err
	}

	return nil
}
