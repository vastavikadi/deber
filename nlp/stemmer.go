package nlp

import (
	"github.com/kljensen/snowball"
)

// Stem reduces each token to its root form using the Snowball stemmer.
func Stem(tokens []string) []string {
	stemmed := make([]string, 0, len(tokens))
	for _, t := range tokens {
		s, err := snowball.Stem(t, "english", true)
		if err != nil {
			// If stemming fails for a word, keep the original
			stemmed = append(stemmed, t)
			continue
		}
		if s != "" {
			stemmed = append(stemmed, s)
		}
	}
	return stemmed
}

// Process runs the full NLP pipeline: tokenize → remove stop words → stem.
func Process(text string) []string {
	tokens := Tokenize(text)
	tokens = RemoveStopWords(tokens)
	tokens = Stem(tokens)
	return tokens
}
