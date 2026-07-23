package nlp

// StopWords is a set of common English stop words to filter out during text processing.
var StopWords = map[string]struct{}{
	"a": {}, "about": {}, "above": {}, "after": {}, "again": {}, "against": {},
	"all": {}, "am": {}, "an": {}, "and": {}, "any": {}, "are": {}, "aren't": {},
	"as": {}, "at": {}, "be": {}, "because": {}, "been": {}, "before": {},
	"being": {}, "below": {}, "between": {}, "both": {}, "but": {}, "by": {},
	"can": {}, "can't": {}, "cannot": {}, "could": {}, "couldn't": {},
	"did": {}, "didn't": {}, "do": {}, "does": {}, "doesn't": {}, "doing": {},
	"don't": {}, "down": {}, "during": {}, "each": {}, "few": {}, "for": {},
	"from": {}, "further": {}, "get": {}, "got": {}, "had": {}, "hadn't": {},
	"has": {}, "hasn't": {}, "have": {}, "haven't": {}, "having": {}, "he": {},
	"her": {}, "here": {}, "hers": {}, "herself": {}, "him": {}, "himself": {},
	"his": {}, "how": {}, "i": {}, "if": {}, "in": {}, "into": {}, "is": {},
	"isn't": {}, "it": {}, "its": {}, "itself": {}, "just": {}, "let's": {},
	"me": {}, "more": {}, "most": {}, "mustn't": {}, "my": {}, "myself": {},
	"no": {}, "nor": {}, "not": {}, "of": {}, "off": {}, "on": {}, "once": {},
	"only": {}, "or": {}, "other": {}, "ought": {}, "our": {}, "ours": {},
	"ourselves": {}, "out": {}, "over": {}, "own": {}, "same": {}, "shan't": {},
	"she": {}, "should": {}, "shouldn't": {}, "so": {}, "some": {}, "such": {},
	"than": {}, "that": {}, "the": {}, "their": {}, "theirs": {}, "them": {},
	"themselves": {}, "then": {}, "there": {}, "these": {}, "they": {},
	"this": {}, "those": {}, "through": {}, "to": {}, "too": {}, "under": {},
	"until": {}, "up": {}, "very": {}, "was": {}, "wasn't": {}, "we": {},
	"were": {}, "weren't": {}, "what": {}, "when": {}, "where": {}, "which": {},
	"while": {}, "who": {}, "whom": {}, "why": {}, "will": {}, "with": {},
	"won't": {}, "would": {}, "wouldn't": {}, "you": {}, "your": {}, "yours": {},
	"yourself": {}, "yourselves": {},
	// Additional common web/technical stop words
	"also": {}, "back": {}, "even": {}, "ever": {}, "every": {}, "go": {},
	"going": {}, "gone": {}, "like": {}, "make": {}, "many": {}, "may": {},
	"might": {}, "much": {}, "must": {}, "new": {}, "now": {}, "old": {},
	"one": {}, "put": {}, "said": {}, "say": {}, "see": {}, "since": {},
	"still": {}, "take": {}, "tell": {}, "thing": {}, "think": {}, "two": {},
	"us": {}, "use": {}, "used": {}, "using": {}, "want": {}, "way": {},
	"well": {},
}

// RemoveStopWords filters out stop words from a slice of tokens.
func RemoveStopWords(tokens []string) []string {
	filtered := make([]string, 0, len(tokens))
	for _, t := range tokens {
		if _, isStop := StopWords[t]; !isStop {
			filtered = append(filtered, t)
		}
	}
	return filtered
}
