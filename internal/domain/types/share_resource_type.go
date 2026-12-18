package dtypes

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

type ShareResourceType uint8

const (
	ShareResourceTypeNone ShareResourceType = iota
	ShareResourceTypeMediaDownload
)

var (
	shareResourceTypes = map[ShareResourceType]string{
		ShareResourceTypeMediaDownload: "media_download",
	}

	shareResourceTypesByName = map[string]ShareResourceType{
		"media_download": ShareResourceTypeMediaDownload,
	}
)

// String returns the value as a string.
func (v ShareResourceType) String() string {
	return shareResourceTypes[v]
}

// Validate checks that the source type is one of the supported values.
func (v ShareResourceType) Validate() error {
	if !v.Exists() {
		return fmt.Errorf("invalid shareResourceType: %v", v)
	}
	return nil
}

// Ptr returns the pointer.
func (v ShareResourceType) Ptr() *ShareResourceType {
	return &v
}

// Exists returns true if the ShareResourceType is valid.
func (v ShareResourceType) Exists() bool {
	_, exists := shareResourceTypes[v]
	return exists
}

// ParseShareResourceType converting string to ShareResourceType
func ParseShareResourceType(s string) (ShareResourceType, error) {
	shareResourceType, exists := shareResourceTypesByName[strings.ToLower(s)]
	if !exists {
		return ShareResourceTypeNone, fmt.Errorf("invalid value for shareResourceType: %q", s)
	}
	return shareResourceType, nil
}

// ValidateShareResourceType checks if the field value is a valid shareResourceType enum.
func ValidateShareResourceType(fl validator.FieldLevel) bool {
	_, err := ParseShareResourceType(fl.Field().String())
	return err == nil
}
