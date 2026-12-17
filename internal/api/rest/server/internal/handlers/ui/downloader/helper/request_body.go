package helper

import (
	"encoding/json"

	apierrors "github.com/neosy/elengrab/internal/api/errors"
	"github.com/valyala/fasthttp"
)

// DecodeJSONRequestBody decodes the JSON request body into the destination.
func DecodeJSONRequestBody(ctx *fasthttp.RequestCtx, v any) error {
	if err := json.NewDecoder(ctx.Request.BodyStream()).Decode(v); err != nil {
		return apierrors.ErrInvalidJSONRequestBody.Wrap(err)
	}

	return nil
}
