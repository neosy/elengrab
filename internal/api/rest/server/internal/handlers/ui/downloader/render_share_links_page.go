package downloader

import (
	"bytes"

	dauth "github.com/neosy/elengrab/internal/domain/auth"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) renderShareLinksPage(
	ctx *fasthttp.RequestCtx,
	buf *bytes.Buffer,
	authCtx dauth.AuthContext,
) error {
	return nil
}
