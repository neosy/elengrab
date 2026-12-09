package types

import (
	"uuid"

	qkeys "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/query_keys"
	"github.com/neosy/elengrab/internal/pkg/idcodec"
)

type SearchValues struct {
	QueryText  string
	PagePath   string
	Filters    *QueryFilters
	Parameters SearchParameterValues
}

func NewSearchValues() SearchValues {
	return SearchValues{
		Parameters: NewSearchParameterValues(),
	}
}

func (v *SearchValues) IsZero() bool {
	if v == nil {
		return true
	}

	return v.QueryText == "" &&
		v.Filters.Len() == 0 &&
		v.Parameters.IsZero()
}

func (v *SearchValues) UserID() uuid.UUID {
	if v == nil || v.Filters == nil {
		return uuid.Nil()
	}

	userIDFilter, exists := v.Filters.Find(qkeys.UserIDKey)
	if !exists || userIDFilter.Value == "" {
		return uuid.Nil()
	}

	userID, _ := idcodec.DecodeUUIDBase64URL(userIDFilter.Value)

	return userID
}
