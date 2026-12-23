package downloader

import (
	"fmt"
	"html/template"
	"mime"
	"strings"

	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/paths"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/helper"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/valyala/fasthttp"
)

type renderErrorPageRequest struct {
	statusCode            int
	errorText, statusText string
	debugErrorData        []byte
	errorxResp            fasthttpx.WriteErrorxResponse
}

func (h *DownloaderHandlers) renderErrorPage(
	ctx *fasthttp.RequestCtx,
	req renderErrorPageRequest,
) {
	cssStyleRaw, _ := paths.ErrorCssFileName.Raw(ctx, h.assets)

	baseURL := helper.GetBaseURL(ctx)
	if baseURL == "" {
		baseURL = "/"
	}

	pageData := pages.ErrorPageData{
		BasePaths:  paths.NewHttpPaths(),
		BaseValues: pages.NewBaseValues(),
		BaseIcons:  pages.NewBaseIcons(),
		Values: pages.ErrorPageValues{
			Title:          fmt.Sprintf("Error %v (%s)!!!", req.statusCode, req.statusText),
			Header:         pages.Header,
			BaseURL:        baseURL,
			CssStyle:       template.HTML("<style>" + string(cssStyleRaw) + "</style>"),
			ErrorCode:      req.statusCode,
			ErrorTitle:     req.statusText,
			ErrorText:      req.errorText,
			DebugErrorText: req.errorxResp.Errors,
			DebugData:      template.HTML(strings.ReplaceAll(string(req.debugErrorData), "\n", "<br>")),
		},
	}

	body := ctx.Response.Body()
	ctx.Response.SetBody(nil)

	// Execute template with PageTitle
	if err := h.templates.Pages[pages.ErrorPage.Key()].ExecuteTemplate(ctx, pages.ErrorPage.Key(), pageData); err != nil {
		ctx.Response.SetBody(body)
		h.logger.Error("Failed to execute template", "error", err)
		return
	}

	// Set content type so browser renders HTML properly
	ctx.SetContentType(mime.TypeByExtension(".html"))
}
