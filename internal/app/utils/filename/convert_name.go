package filename

import (
	"fmt"

	anyascii "github.com/anyascii/go"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

func ConvertName(name string, conversionMode dtypes.FilenameConversionMode) (string, error) {
	switch conversionMode {
	case dtypes.FilenameConversionModeOriginal:
		return name, nil
	case dtypes.FilenameConversionModeASCII:
		return convertToASCII(name), nil
	case dtypes.FilenameConversionModeTransliterate:
		return anyascii.Transliterate(name), nil
	case dtypes.FilenameConversionModeTransliterateASCII:
		return convertToASCIIByTransliteration(name), nil
	default:
		return "", fmt.Errorf("unsupported filename conversion mode: %d", conversionMode)
	}
}
