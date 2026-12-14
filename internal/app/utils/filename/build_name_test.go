package filename

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

func TestBuildSafe(t *testing.T) {
	tests := []struct {
		name           string
		fileName       string
		ext            string
		conversionMode dtypes.FilenameConversionMode
		want           string
	}{
		{
			name:           "original",
			fileName:       "hello",
			ext:            ".mp4",
			conversionMode: dtypes.FilenameConversionModeOriginal,
			want:           "hello.mp4",
		},
		{
			name:           "extension without dot",
			fileName:       "hello",
			ext:            "mp4",
			conversionMode: dtypes.FilenameConversionModeOriginal,
			want:           "hello.mp4",
		},
		{
			name:           "transliterate",
			fileName:       "Привет",
			ext:            ".mp4",
			conversionMode: dtypes.FilenameConversionModeTransliterate,
			want:           "Privet.mp4",
		},
		{
			name:           "transliterate",
			fileName:       "Привет All",
			ext:            ".mp4",
			conversionMode: dtypes.FilenameConversionModeTransliterate,
			want:           "Privet All.mp4",
		},
		{
			name:           "ascii conversion",
			fileName:       "Привет",
			ext:            ".mp4",
			conversionMode: dtypes.FilenameConversionModeASCII,
			want:           ".mp4",
		},
		{
			name:           "ascii conversion",
			fileName:       "Привет All",
			ext:            ".mp4",
			conversionMode: dtypes.FilenameConversionModeTransliterateASCII,
			want:           "Privet_All.mp4",
		},
		{
			name:           "empty name",
			fileName:       "",
			ext:            ".mp4",
			conversionMode: dtypes.FilenameConversionModeOriginal,
			want:           ".mp4",
		},
		{
			name:           "none conversion mode",
			fileName:       "hello",
			ext:            ".mp4",
			conversionMode: dtypes.FilenameConversionModeNone,
			want:           "hello.mp4",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildSafe(tt.fileName, tt.ext, tt.conversionMode)

			if got != tt.want {
				t.Errorf("BuildSafe() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBuildSafe_TruncatesName(t *testing.T) {
	name := strings.Repeat("a", MaxFilenamePrefixBytes+100)

	got := BuildSafe(name, ".mp4", dtypes.FilenameConversionModeOriginal)

	if len(strings.TrimSuffix(got, ".mp4")) > MaxFilenamePrefixBytes {
		t.Errorf("BuildSafe() name length = %d, want <= %d", len(strings.TrimSuffix(got, ".mp4")), MaxFilenamePrefixBytes)
	}
}

func TestBuildUniqueSafe(t *testing.T) {
	tests := []struct {
		name           string
		baseName       string
		uniqueSuffix   string
		ext            string
		conversionMode dtypes.FilenameConversionMode
		want           string
	}{
		{
			name:           "with base name",
			baseName:       "hello",
			uniqueSuffix:   "123",
			ext:            ".mp4",
			conversionMode: dtypes.FilenameConversionModeOriginal,
			want:           "hello_123.mp4",
		},
		{
			name:           "extension without dot",
			baseName:       "hello",
			uniqueSuffix:   "123",
			ext:            "mp4",
			conversionMode: dtypes.FilenameConversionModeOriginal,
			want:           "hello_123.mp4",
		},
		{
			name:           "without base name",
			baseName:       "",
			uniqueSuffix:   "123",
			ext:            ".mp4",
			conversionMode: dtypes.FilenameConversionModeOriginal,
			want:           "123.mp4",
		},
		{
			name:           "ascii conversion",
			baseName:       "Привет",
			uniqueSuffix:   "123",
			ext:            ".mp4",
			conversionMode: dtypes.FilenameConversionModeASCII,
			want:           "123.mp4",
		},
		{
			name:           "none conversion mode",
			baseName:       "hello",
			uniqueSuffix:   "123",
			ext:            ".mp4",
			conversionMode: dtypes.FilenameConversionModeNone,
			want:           "hello_123.mp4",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildUniqueSafe(tt.baseName, tt.uniqueSuffix, tt.ext, tt.conversionMode)

			if got != tt.want {
				t.Errorf("BuildUniqueSafe() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBuildUniqueSafe_GeneratesUUID(t *testing.T) {
	got := BuildUniqueSafe("", "", ".mp4", dtypes.FilenameConversionModeOriginal)

	if !strings.HasSuffix(got, ".mp4") {
		t.Fatalf("BuildUniqueSafe() = %q, want .mp4 extension", got)
	}

	uniqueSuffix := strings.TrimSuffix(got, ".mp4")

	if _, err := uuid.Parse(uniqueSuffix); err != nil {
		t.Errorf("BuildUniqueSafe() suffix = %q, want valid UUID: %v", uniqueSuffix, err)
	}
}

func TestBuildUniqueSafe_TruncatesBaseName(t *testing.T) {
	baseName := strings.Repeat("a", MaxFilenamePrefixBytes+100)
	uniqueSuffix := "123"
	ext := ".mp4"

	got := BuildUniqueSafe(baseName, uniqueSuffix, ext, dtypes.FilenameConversionModeOriginal)

	safeBaseName := strings.TrimSuffix(strings.TrimSuffix(got, ext), "_"+uniqueSuffix)

	if len(safeBaseName) > MaxFilenamePrefixBytes {
		t.Errorf("BuildUniqueSafe() base name length = %d, want <= %d", len(safeBaseName), MaxFilenamePrefixBytes)
	}

	if !strings.HasSuffix(got, "_"+uniqueSuffix+ext) {
		t.Errorf("BuildUniqueSafe() = %q, want suffix %q", got, "_"+uniqueSuffix+ext)
	}
}
