package downloader

import (
	"bytes"

	tkeys "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/template_keys"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/helper"
	ucdto "github.com/neosy/elengrab/internal/app/usecases/dto"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	nfasthttp "github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) renderMediaItemRowPlaceholder(
	ctx *fasthttp.RequestCtx,
	authCtx dauth.AuthContext,
	downloadInfo *ucdto.MediaDownloadInfo,
) (*bytes.Buffer, error) {
	row := h.renderMediaItemRow(ctx, renderMediaItemRowParams{
		downloadInfo:   downloadInfo,
		lazyLoadImages: false,
		ResultRowFade:  "fade-in",
	})

	if row.err != nil {
		nfasthttp.WriteErrorx(ctx, row.err)
		return nil, row.err
	}
	if row.httpStatus == fasthttp.StatusNoContent {
		ctx.SetStatusCode(row.httpStatus)
		ctx.Response.Header.Set("HX-Trigger", "no-op")
		return nil, nil
	}

	var buf bytes.Buffer
	err := h.templates.Base.ExecuteTemplate(&buf, tkeys.ResultNewRowKey, row.data)
	if err != nil {
		nfasthttp.WriteErrorx(ctx, helper.ErrTemplateExecution(err))
		return nil, err
	}

	return &buf, err
}
