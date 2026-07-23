package nlp

import (
	"strings"
	"unicode"
)

// ParsedQuery represents a structured search query with boolean semantics.
type ParsedQuery struct {
	Terms       []string   // individual stemmed keywords (implicit AND)
	Phrases     [][]string // exact phrase groups (quoted "...")
	MustNot     []string   // excluded terms (prefixed with - or NOT)
	MustInclude []string   // required terms (prefixed with +)
	RawQuery    string     // original query string
}

// HasPhrases returns true if the query contains exact phrase searches.
func (pq *ParsedQuery) HasPhrases() bool {
	return len(pq.Phrases) > 0
}

// AllTerms returns all positive search terms (Terms + flattened Phrases + MustInclude).
func (pq *ParsedQuery) AllTerms() []string {
	seen := make(map[string]struct{})
	var all []string

	add := func(t string) {
		if _, ok := seen[t]; !ok {
			seen[t] = struct{}{}
			all = append(all, t)
		}
	}

	for _, t := range pq.Terms {
		add(t)
	}
	for _, phrase := range pq.Phrases {
		for _, t := range phrase {
			add(t)
		}
	}
	for _, t := range pq.MustInclude {
		add(t)
	}

	return all
}

// ParseQuery parses a raw query string into a structured ParsedQuery.
//
// Supported syntax:
//   - Regular terms: golang concurrency
//   - Exact phrases: "channel buffering"
//   - Exclude terms: -goroutine or NOT goroutine
//   - Required terms: +golang
//   - Boolean AND/OR: golang AND concurrency (AND is implicit, OR not yet supported)
//
// All terms are processed through the NLP pipeline (lowercase, stop words, stemming).
func ParseQuery(raw string) *ParsedQuery {
	pq := &ParsedQuery{
		RawQuery: raw,
	}

	tokens := tokenizeQuery(raw)

	i := 0
	for i < len(tokens) {
		token := tokens[i]

		switch {
		case token == "AND" || token == "and":
			// AND is implicit between terms, skip it
			i++
			continue

		case token == "OR" || token == "or":
			// OR not fully implemented yet, skip
			i++
			continue

		case (token == "NOT" || token == "not") && i+1 < len(tokens):
			// NOT <term> — exclude the next term
			i++
			excluded := processQueryTerm(tokens[i])
			if excluded != "" {
				pq.MustNot = append(pq.MustNot, excluded)
			}
			i++
			continue

		case strings.HasPrefix(token, "-") && len(token) > 1:
			// -term — exclude
			excluded := processQueryTerm(token[1:])
			if excluded != "" {
				pq.MustNot = append(pq.MustNot, excluded)
			}

		case strings.HasPrefix(token, "+") && len(token) > 1:
			// +term — must include
			required := processQueryTerm(token[1:])
			if required != "" {
				pq.MustInclude = append(pq.MustInclude, required)
			}

		case strings.HasPrefix(token, "\""):
			// Start of a phrase — collect until closing quote
			phrase, end := extractPhrase(tokens, i)
			if len(phrase) > 0 {
				// Process each word in the phrase
				processed := make([]string, 0, len(phrase))
				for _, word := range phrase {
					p := processQueryTerm(word)
					if p != "" {
						processed = append(processed, p)
					}
				}
				if len(processed) > 0 {
					pq.Phrases = append(pq.Phrases, processed)
				}
			}
			i = end
			continue

		default:
			// Regular term
			processed := processQueryTerm(token)
			if processed != "" {
				pq.Terms = append(pq.Terms, processed)
			}
		}

		i++
	}

	return pq
}

// tokenizeQuery splits the raw query into tokens, preserving quoted phrases as groups.
func tokenizeQuery(raw string) []string {
	var tokens []string
	var current strings.Builder
	inQuote := false

	for _, r := range raw {
		switch {
		case r == '"':
			if inQuote {
				// End of quote — add the current token with closing quote
				current.WriteRune('"')
				tokens = append(tokens, current.String())
				current.Reset()
				inQuote = false
			} else {
				// Start of quote
				if current.Len() > 0 {
					tokens = append(tokens, current.String())
					current.Reset()
				}
				current.WriteRune('"')
				inQuote = true
			}

		case unicode.IsSpace(r):
			if inQuote {
				// Inside quote, spaces are preserved
				current.WriteRune(r)
			} else {
				if current.Len() > 0 {
					tokens = append(tokens, current.String())
					current.Reset()
				}
			}

		default:
			current.WriteRune(r)
		}
	}

	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}

	return tokens
}

// extractPhrase extracts words from a quoted phrase token.
// Returns the phrase words and the index to continue from.
func extractPhrase(tokens []string, start int) ([]string, int) {
	token := tokens[start]

	// Remove leading quote
	content := strings.TrimPrefix(token, "\"")
	// Remove trailing quote if present
	content = strings.TrimSuffix(content, "\"")

	if content == "" {
		return nil, start + 1
	}

	words := strings.Fields(content)
	return words, start + 1
}

// processQueryTerm runs a single term through lowercase + stemming.
// Returns empty string if the term is a stop word.
func processQueryTerm(term string) string {
	term = strings.ToLower(strings.TrimSpace(term))
	if term == "" {
		return ""
	}

	// Remove punctuation
	cleaned := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return -1
	}, term)

	if cleaned == "" || len(cleaned) < 2 {
		return ""
	}

	// Check stop words
	if _, ok := StopWords[cleaned]; ok {
		return ""
	}

	// Stem
	stemmed := Stem([]string{cleaned})
	if len(stemmed) > 0 {
		return stemmed[0]
	}

	return cleaned
}
