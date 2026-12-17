package downloader

import (
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/icons"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/menu"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/paths"
	tkeys "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/template_keys"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/policy"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/helper"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/neosy/elengrab/internal/pkg/stringx"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) AccountMenuHandler(ctx *fasthttp.RequestCtx) {
	authCtx, err := policy.EnsureUser(ctx)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	if ctx.IsHead() {
		fasthttpx.WriteHTMLHeadResponse(ctx)
		return
	}

	extraData := make(map[string]any)
	extraData[tkeys.UserLoginKey] = stringx.Capitalize(authCtx.Login)
	extraData[tkeys.UserEmailKey] = authCtx.Email
	extraData[tkeys.MenuActionsKey] = menu.NewAccountMenuActions(authCtx)

	type pageFragmentData struct {
		pages.PageFragmentData
		pages.UserAvatar
	}

	pageData := pageFragmentData{
		BasePaths: paths.NewHttpPaths(),
		Extra:     extraData,

		UserAvatar: pages.UserAvatar{
			Icon: icons.UserAvatarIconByType(authCtx.UserType()).FileHTML(),
		},
	}

	// Execute template
	if err := h.templates.Base.ExecuteTemplate(ctx, tkeys.AccountMenuContentKey, pageData); err != nil {
		fasthttpx.WriteErrorx(ctx, helper.ErrTemplateExecution(err))
		return
	}
}
