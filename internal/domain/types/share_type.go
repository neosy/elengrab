package dtypes

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

type ShareType uint8

const (
	ShareTypeNone ShareType = iota
	ShareTypeDeterministic
	ShareTypeRandom
	ShareTypeShortDeterministic
	ShareTypeShortRandom
)

var (
	shareTypes = map[ShareType]string{
		ShareTypeDeterministic:      "deterministic",
		ShareTypeRandom:             "random",
		ShareTypeShortDeterministic: "short_deterministic",
		ShareTypeShortRandom:        "short_random",
	}

	// Reverse lookup built from shareTypes
	shareTypesByName = reverseEnumMap(shareTypes)

	shareTypeLabels = map[ShareType]string{
		ShareTypeDeterministic:      "Shared link",
		ShareTypeRandom:             "Personal link",
		ShareTypeShortDeterministic: "Short link",
		ShareTypeShortRandom:        "Personal short link",
	}
)

// NewShareType builds a share type from the stored flags
func NewShareType(isShort, isDeterministic bool) ShareType {
	switch {
	case isShort && isDeterministic:
		return ShareTypeShortDeterministic
	case isShort:
		return ShareTypeShortRandom
	case isDeterministic:
		return ShareTypeDeterministic
	default:
		return ShareTypeRandom
	}
}

// String returns the value as a string.
func (v ShareType) String() string {
	return shareTypes[v]
}

// Label returns the human-readable label for the share type.
func (v ShareType) Label() string {
	return shareTypeLabels[v]
}

// Validate checks that the source type is one of the supported values.
func (v ShareType) Validate() error {
	if !v.Exists() {
		return fmt.Errorf("invalid shareType: %v", v)
	}
	return nil
}

// Ptr returns the pointer.
func (v ShareType) Ptr() *ShareType {
	return &v
}

// Exists returns true if the ShareType is valid.
func (v ShareType) Exists() bool {
	_, exists := shareTypes[v]
	return exists
}

// ParseShareType converting string to ShareType
func ParseShareType(s string) (ShareType, error) {
	shareType, exists := shareTypesByName[strings.ToLower(s)]
	if !exists {
		return ShareTypeNone, fmt.Errorf("invalid value for shareType: %q", s)
	}
	return shareType, nil
}

// ValidateShareType checks if the field value is a valid shareType enum.
func ValidateShareType(fl validator.FieldLevel) bool {
	_, err := ParseShareType(fl.Field().String())
	return err == nil
}
