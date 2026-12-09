package types

import (
	"errors"
	"strings"

	"github.com/go-playground/validator/v10"
)

type ClearQueueScope string

const (
	ClearQueueScopeEmpty       ClearQueueScope = ""
	ClearQueueScopeAll         ClearQueueScope = "all"
	ClearQueueScopeCurrentUser ClearQueueScope = "current-user"

	ClearQueueScopeDefault = ClearQueueScopeCurrentUser
)

var (
	clearQueueScopes = map[ClearQueueScope]struct{}{
		ClearQueueScopeAll:         {},
		ClearQueueScopeCurrentUser: {},
	}
)

// String returns the value as a string.
func (v ClearQueueScope) String() string {
	return string(v)
}

// Exists returns true if the ClearQueueScope is valid.
func (v ClearQueueScope) Exists() bool {
	_, exists := clearQueueScopes[v]
	return exists
}

// ParseClearQueueScope converting string to ClearQueueScope
func ParseClearQueueScope(s string) (ClearQueueScope, error) {
	scope := ClearQueueScope(strings.ToLower(s))
	if !scope.Exists() {
		return ClearQueueScopeEmpty, errors.New("invalid value for ClearQueueScope")
	}
	return scope, nil
}

// ParseClearQueueScopeOrDefault converting string to ClearQueueScope, returning default if invalid
func ParseClearQueueScopeOrDefault(s string) ClearQueueScope {
	scope, err := ParseClearQueueScope(s)
	if err != nil {
		return ClearQueueScopeDefault
	}
	return scope
}

// ValidateClearQueueScope checks if the field value is a valid ClearQueueScope enum.
func ValidateClearQueueScope(fl validator.FieldLevel) bool {
	return ClearQueueScope(fl.Field().String()).Exists()
}
