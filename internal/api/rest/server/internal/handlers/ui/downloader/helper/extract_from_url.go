package helper

import (
	"uuid"

	"github.com/neosy/elengrab/internal/pkg/errorx"
	"github.com/neosy/elengrab/internal/pkg/errorx/exceptionx"
)

func ExtractUUIDFromURL(url string) (uuid.UUID, error) {
	extractedUUID := StripUUIDFromIDPath(url)
	if extractedUUID == uuid.Nil() {
		return uuid.Nil(), errorx.Errorf(
			"UUID not found in URL: %v", url,
			errorx.WithErrorMessage("Link is invalid."),
			exceptionx.WRONG_DATA,
		)
	}

	return extractedUUID, nil
}
