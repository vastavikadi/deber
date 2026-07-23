package nlp

import (
	"strings"
	"unicode"
)

// Tokenize splits text into lowercase words, stripping punctuation.
// Only keeps tokens that contain at least one letter and are >= 2 characters.
func Tokenize(text string) []string {
	text = strings.ToLower(text)

	// Split on any non-letter, non-digit character
	words := strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})

	tokens := make([]string, 0, len(words))
	for _, w := range words {
		w = strings.TrimSpace(w)
		if len(w) < 2 {
			continue
		}
		if !containsLetter(w) {
			continue
		}
		tokens = append(tokens, w)
	}

	return tokens
}

// containsLetter checks if a string has at least one Unicode letter.
func containsLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}
