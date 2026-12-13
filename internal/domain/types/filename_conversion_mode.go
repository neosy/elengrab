package dtypes

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

type FilenameConversionMode uint

const (
	FilenameConversionModeNone FilenameConversionMode = iota
	FilenameConversionModeOriginal
	FilenameConversionModeASCII
	FilenameConversionModeTransliterate

	DefaultFilenameConversionMode = FilenameConversionModeOriginal
)

var (
	filenameConversionModes = map[FilenameConversionMode]string{
		FilenameConversionModeOriginal:      "original",
		FilenameConversionModeASCII:         "ascii",
		FilenameConversionModeTransliterate: "transliterate",
	}

	filenameConversionModeByName = map[string]FilenameConversionMode{
		"original":      FilenameConversionModeOriginal,
		"ascii":         FilenameConversionModeASCII,
		"transliterate": FilenameConversionModeTransliterate,
	}

	filenameConversionModeNames = []string{
		"original",
		"ascii",
		"transliterate",
	}
)

// String returns the value as a string.
func (v FilenameConversionMode) String() string {
	return filenameConversionModes[v]
}

// Ptr returns the pointer.
func (v FilenameConversionMode) Ptr() *FilenameConversionMode {
	return &v
}

// FilenameConversionModesString returns supported filename conversion modes as a comma-separated string.
func FilenameConversionModesString() string {
	return strings.Join(filenameConversionModeNames, ", ")
}

// Exists returns true if the FilenameConversionMode is valid.
func (v FilenameConversionMode) Exists() bool {
	_, exists := filenameConversionModes[v]
	return exists
}

// ParseFilenameConversionMode converting string to FilenameConversionMode
func ParseFilenameConversionMode(s string) (FilenameConversionMode, error) {
	parsedValue, exists := filenameConversionModeByName[strings.ToLower(s)]
	if !exists {
		return FilenameConversionModeNone, fmt.Errorf("invalid filename conversion mode %q (supported values: %s)", s, FilenameConversionModesString())
	}
	return parsedValue, nil
}

// ParseFilenameConversionModeOrDefault parses a filename conversion mode or returns the default mode if parsing fails.
func ParseFilenameConversionModeOrDefault(s string) FilenameConversionMode {
	filenameConversionMode, err := ParseFilenameConversionMode(s)
	if err != nil {
		return DefaultFilenameConversionMode
	}
	return filenameConversionMode
}

// ValidateFilenameConversionMode checks if the field value is a valid FilenameConversionMode enum.
func ValidateFilenameConversionMode(fl validator.FieldLevel) bool {
	_, err := ParseFilenameConversionMode(fl.Field().String())
	return err == nil
}

// UnmarshalText implements encoding.TextUnmarshaler.
func (v *FilenameConversionMode) UnmarshalText(text []byte) error {
	parsedMode, err := ParseFilenameConversionMode(string(text))
	if err != nil {
		return err
	}

	*v = parsedMode
	return nil
}
