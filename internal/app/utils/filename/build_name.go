package filename

import (
	"strings"

	"uuid"

	dtypes "github.com/neosy/elengrab/internal/domain/types"
	"github.com/neosy/elengrab/internal/pkg/filex"
	"github.com/neosy/elengrab/internal/pkg/stringx"
)

const (
	MaxFilenameLength      = 200
	MaxFilenamePrefixBytes = 150
)

// BuildUniqueSafe builds a unique file name: "<baseName>_<uniqueSuffix>.<ext>",
// or "<uniqueSuffix>.<ext>" when baseName is empty. If uniqueSuffix is empty, a UUID is generated.
// The baseName is sanitized and truncated to fit; uniqueSuffix and ext are used as is,
// so the result stays within filex.NameMaxBytes only if they fit on their own.
func BuildUniqueSafe(baseName, uniqueSuffix, ext string, conversionMode dtypes.FilenameConversionMode) string {
	if uniqueSuffix == "" {
		uniqueSuffix = uuid.New().String()
	}

	if ext != "" && !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}

	if !conversionMode.Exists() {
		conversionMode = dtypes.DefaultFilenameConversionMode
	}

	safeName := uniqueSuffix

	if baseName != "" {
		baseNameConverted, err := ConvertName(baseName, conversionMode)
		if err != nil || baseNameConverted == "" {
			return safeName + ext
		}

		safeBaseName := filex.SanitizeHTTPName(baseNameConverted)

		// Bytes available for the base name after accounting for the unique suffix, separator, and extension.
		maxBaseNameBytes := min(
			MaxFilenamePrefixBytes,
			filex.NameMaxBytes-len(uniqueSuffix)-len("_")-len(ext),
		)

		if maxBaseNameBytes > 0 {
			safeBaseName = stringx.TruncateBytesWords(safeBaseName, maxBaseNameBytes)
			if safeBaseName != "" {
				safeName = safeBaseName + "_" + uniqueSuffix
			}
		}
	}

	return safeName + ext
}

// BuildSafe builds a safe file name from name and ext. The name is converted,
// sanitized, and truncated to fit the filename length limit. The extension is
// appended as is, with a leading dot added if missing.
func BuildSafe(name, ext string, conversionMode dtypes.FilenameConversionMode) string {
	if ext != "" && !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}

	if !conversionMode.Exists() {
		conversionMode = dtypes.DefaultFilenameConversionMode
	}

	safeName := ""

	if name != "" {
		nameConverted, err := ConvertName(name, conversionMode)
		if err != nil || nameConverted == "" {
			return safeName + ext
		}

		safeName = filex.SanitizeHTTPName(nameConverted)

		// Limit the name length to fit the filename length limit.
		maxTitleBytes := min(
			MaxFilenameLength,
			filex.NameMaxBytes-len(ext),
		)

		if maxTitleBytes > 0 {
			safeName = stringx.TruncateBytesWords(safeName, maxTitleBytes)
		}
	}

	return safeName + ext
}
