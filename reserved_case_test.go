package is

import (
	"strings"
	"testing"
)

// Reserved words of a case-sensitive language are matched in the case the
// language uses.
func TestReservedWordCase(t *testing.T) {
	for _, tt := range []struct {
		language, name string
		want           bool
	}{
		{"r", "TRUE", false}, {"r", "FALSE", false}, {"r", "NULL", false},
		{"r", "NA", false}, {"r", "NaN", false}, {"r", "Inf", false},
		{"r", "NA_integer_", false}, {"r", "NA_character_", false},
		{"r", "true", true}, {"r", "null", true},
		{"r", "_x", false}, {"r", ".2x", false}, {"r", ".x2", true}, {"r", ".", true},
		{"perl", "BEGIN", false}, {"perl", "__FILE__", false}, {"perl", "begin", true},
		{"ruby", "BEGIN", false}, {"ruby", "END", false}, {"ruby", "__FILE__", false},
		{"ruby", "defined?", false}, {"ruby", "empty?", true}, {"ruby", "@END", true},
		{"swift", "Any", false}, {"swift", "Self", false}, {"swift", "rethrows", false},
	} {
		got, err := VariableNameFor(tt.name, tt.language)
		if err != nil || got != tt.want {
			t.Errorf("VariableNameFor(%q, %q) = %v, %v; want %v", tt.name, tt.language, got, err, tt.want)
		}
	}
}

// The lookup of a case-insensitive language relies on lower-case words.
func TestReservedWordTableCase(t *testing.T) {
	for language, words := range reservedWords {
		if languageConfigs[language].caseSensitive {
			continue
		}
		for word := range words {
			if word != strings.ToLower(word) {
				t.Errorf("%s: %q must be in lower case", language, word)
			}
		}
	}
}
