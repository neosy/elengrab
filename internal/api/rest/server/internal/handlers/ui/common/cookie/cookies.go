package cookie

import (
	"fmt"

	"github.com/valyala/fasthttp"
)

type cookieKey string

// MakeCookie creates a new cookie
func (k cookieKey) MakeCookie(value any, path string, maxAgeSec int) *fasthttp.Cookie {
	var cookie fasthttp.Cookie

	cookie.SetKey(string(k))
	cookie.SetValue(fmt.Sprint(value))
	cookie.SetPath(path)
	cookie.SetMaxAge(maxAgeSec)

	return &cookie
}

// CompareValue compares the cookie value with the given value
func (k cookieKey) CompareValue(ctx *fasthttp.RequestCtx, value any) bool {
	v := string(ctx.Request.Header.Cookie(string(k)))
	return v == fmt.Sprint(value)
}
