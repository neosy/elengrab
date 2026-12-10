package types

import (
	"errors"
	"strings"

	"github.com/go-playground/validator/v10"
)

type ClearScope string

const (
	ClearScopeEmpty    ClearScope = ""
	ClearScopePageUser ClearScope = "page-user"
	ClearScopeAll      ClearScope = "all"

	ClearScopeDefault = ClearScopePageUser
)

var (
	clearQueueScopes = map[ClearScope]struct{}{
		ClearScopeAll:      {},
		ClearScopePageUser: {},
	}
)

// String returns the value as a string.
func (v ClearScope) String() string {
	return string(v)
}

// Exists returns true if the ClearScope is valid.
func (v ClearScope) Exists() bool {
	_, exists := clearQueueScopes[v]
	return exists
}

// ParseClearScope converting string to ClearScope
func ParseClearScope(s string) (ClearScope, error) {
	scope := ClearScope(strings.ToLower(s))
	if !scope.Exists() {
		return ClearScopeEmpty, errors.New("invalid value for ClearScope")
	}
	return scope, nil
}

// ParseClearScopeOrDefault converting string to ClearScope, returning default if invalid
func ParseClearScopeOrDefault(s string) ClearScope {
	scope, err := ParseClearScope(s)
	if err != nil {
		return ClearScopeDefault
	}
	return scope
}

// ValidateClearScope checks if the field value is a valid ClearScope enum.
func ValidateClearScope(fl validator.FieldLevel) bool {
	return ClearScope(fl.Field().String()).Exists()
}
