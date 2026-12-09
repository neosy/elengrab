package admin

import (
	"bytes"
	"mime"

	apierrors "github.com/neosy/elengrab/internal/api/errors"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages"
	tkeys "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/template_keys"
	ucdto "github.com/neosy/elengrab/internal/app/usecases/admin/dto"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/neosy/elengrab/internal/pkg/idcodec"
	"github.com/valyala/fasthttp"
)

func (h *AdminHandlers) UserTableRowHandler(ctx *fasthttp.RequestCtx) {
	userIDStr, ok := ctx.UserValue(userIDKey).(string)
	if !ok || userIDStr == "" {
		fasthttpx.WriteErrorx(ctx, apierrors.ErrUserIDIsRequired)
		return
	}

	userID, err := idcodec.DecodeUUIDBase64URL(userIDStr)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, apierrors.ErrUserIDIsIncorrect.Wrap(err))
		return
	}

	userInfo, err := h.usecases.admin.GetUserInfo(ctx, userID)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	if ctx.IsHead() {
		fasthttpx.WriteHTMLHeadResponse(ctx)
		return
	}

	h.renderUserTableRow(ctx, userInfo)
}

func (h *AdminHandlers) renderUserTableRow(ctx *fasthttp.RequestCtx, userInfo *ucdto.UserInfoResponse) {
	data := h.mappers.UserToUserOnPage(&userInfo.User, pages.NewAdminUserIcons())

	var buf bytes.Buffer
	err := h.templates.Base.ExecuteTemplate(&buf, tkeys.AdminUsersPanelUserTableRowKey, data)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, errTemplateInternal(err))
		return
	}

	ctx.SetContentType(mime.TypeByExtension(".html"))
	ctx.SetBody(buf.Bytes())
	ctx.SetStatusCode(fasthttp.StatusOK)
}
