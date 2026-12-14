package filename

import (
	"testing"

	anyascii "github.com/anyascii/go"
	"github.com/stretchr/testify/assert"
)

func TestConvertToASCII(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "ASCII characters",
			input:    "Hello_World-123",
			expected: "Hello_World-123",
		},
		{
			name:     "Cyrillic",
			input:    "Привет мир",
			expected: "",
		},
		{
			name:     "Mixed Cyrillic and ASCII",
			input:    "Hello Привет World",
			expected: "Hello_World",
		},
		{
			name:     "Latin diacritics",
			input:    "Café déjà vu",
			expected: "Cafe_deja_vu",
		},
		{
			name:     "German umlauts",
			input:    "Übergröße Straße",
			expected: "Ubergroe_Strae",
		},
		{
			name:     "Mixed scripts",
			input:    "Тестовый video файл",
			expected: "video",
		},
		{
			name:     "Emoji",
			input:    "Video 🎬 2026",
			expected: "Video_2026",
		},
		{
			name:     "Punctuation",
			input:    "Hello, world! (2026).mp4",
			expected: "Hello_world_2026_mp4",
		},
		{
			name:     "Multiple spaces",
			input:    "Hello   World",
			expected: "Hello_World",
		},
		{
			name:     "Leading and trailing separators",
			input:    "!!!Hello World!!!",
			expected: "Hello_World",
		},
		{
			name:     "Only non-ASCII characters",
			input:    "Привет 🎬",
			expected: "",
		},
		{
			name:     "Only punctuation",
			input:    "!!!",
			expected: "",
		},
		{
			name:     "Empty string",
			input:    "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := convertToASCII(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestTransliterate(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "ASCII characters", input: "Hello_World-123", expected: "Hello_World-123"},
		{name: "Russian", input: "Привет мир", expected: "Privet mir"},
		{name: "Russian uppercase", input: "ПРИВЕТ МИР", expected: "PRIVET MIR"},
		{name: "Russian mixed case", input: "ПрИвЕт МиР", expected: "PrIvEt MiR"},
		{name: "Russian with punctuation", input: "Привет, мир! Как дела?", expected: "Privet, mir! Kak dela?"},
		{name: "Ukrainian", input: "Привіт світе", expected: "Privit svite"},
		{name: "Belarusian", input: "Прывітанне свет", expected: "Pryvitanne svet"},
		{name: "Bulgarian", input: "Здравей свят", expected: "Zdravey svyat"},
		{name: "Serbian Cyrillic", input: "Здраво свете", expected: "Zdravo svete"},
		{name: "Mixed Cyrillic and ASCII", input: "Hello Привет World", expected: "Hello Privet World"},
		{name: "Latin diacritics", input: "Café déjà vu", expected: "Cafe deja vu"},
		{name: "German characters", input: "Übergröße Straße", expected: "Ubergrosse Strasse"},
		{name: "Greek", input: "Καλημέρα κόσμε", expected: "Kalimera kosme"},
		{name: "Chinese", input: "你好世界", expected: "NiHaoShiJie"},
		{name: "Japanese", input: "こんにちは世界", expected: "konnichihaShiJie"},
		{name: "Emoji", input: "Video 🎬 2026", expected: "Video :clapper: 2026"},
		{name: "Punctuation", input: "Hello, world! (2026).mp4", expected: "Hello, world! (2026).mp4"},
		{name: "Multiple spaces", input: "Hello   World", expected: "Hello   World"},
		{name: "Empty string", input: "", expected: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := anyascii.Transliterate(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestConvertToASCIIByTransliteration(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "ASCII characters", input: "Hello_World-123", expected: "Hello_World-123"},
		{name: "Russian", input: "Привет мир", expected: "Privet_mir"},
		{name: "Russian uppercase", input: "ПРИВЕТ МИР", expected: "PRIVET_MIR"},
		{name: "Russian mixed case", input: "ПрИвЕт МиР", expected: "PrIvEt_MiR"},
		{name: "Russian with punctuation", input: "Привет, мир! Как дела?", expected: "Privet_mir_Kak_dela"},
		{name: "Ukrainian", input: "Привіт світе", expected: "Privit_svite"},
		{name: "Belarusian", input: "Прывітанне свет", expected: "Pryvitanne_svet"},
		{name: "Bulgarian", input: "Здравей свят", expected: "Zdravey_svyat"},
		{name: "Serbian Cyrillic", input: "Здраво свете", expected: "Zdravo_svete"},
		{name: "Mixed Cyrillic and ASCII", input: "Hello Привет World", expected: "Hello_Privet_World"},
		{name: "Latin diacritics", input: "Café déjà vu", expected: "Cafe_deja_vu"},
		{name: "German characters", input: "Übergröße Straße", expected: "Ubergrosse_Strasse"},
		{name: "Greek", input: "Καλημέρα κόσμε", expected: "Kalimera_kosme"},
		{name: "Chinese", input: "你好世界", expected: "NiHaoShiJie"},
		{name: "Japanese", input: "こんにちは世界", expected: "konnichihaShiJie"},
		{name: "Emoji", input: "Video 🎬 2026", expected: "Video_clapper_2026"},
		{name: "Punctuation", input: "Hello, world! (2026).mp4", expected: "Hello_world_2026_mp4"},
		{name: "Multiple spaces", input: "Hello   World", expected: "Hello_World"},
		{name: "Leading and trailing separators", input: "!!!Hello World!!!", expected: "Hello_World"},
		{name: "Empty string", input: "", expected: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := convertToASCIIByTransliteration(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}
