package downloader

import (
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/menu"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/paths"
	tkeys "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/template_keys"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/helper"
	nfasthttp "github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) SettingsMenuHandler(ctx *fasthttp.RequestCtx) {
	extraData := make(map[string]any)
	extraData[tkeys.MenuActionsKey] = menu.SettingsMenuActions()

	pageData := pages.PageFragmentData{
		BasePaths: paths.NewHttpPaths(),
		Extra:     extraData,
	}

	// Execute template
	if err := h.templates.Base.ExecuteTemplate(ctx, tkeys.MenuContentKey, pageData); err != nil {
		nfasthttp.WriteErrorx(ctx, helper.ErrTemplateExecution(err))
		return
	}
}
