package index

import "math"

// ComputeTFIDF calculates the TF-IDF score for a term in a document.
//
// Formula: (1 + log(tf)) * log(N / df)
//   - tf:  term frequency in the document
//   - N:   total number of documents
//   - df:  number of documents containing the term
func ComputeTFIDF(tf, df, totalDocs int) float64 {
	if tf == 0 || df == 0 || totalDocs == 0 {
		return 0
	}

	tfScore := 1.0 + math.Log(float64(tf))
	idfScore := math.Log(float64(totalDocs) / float64(df))

	return tfScore * idfScore
}

// ComputeBM25 calculates the BM25 score for a term in a document.
// This is a more sophisticated ranking function used by modern search engines.
//
// Parameters:
//   - tf:       term frequency in the document
//   - df:       document frequency (how many docs contain this term)
//   - totalDocs: total number of documents in the corpus
//   - docLen:   length (word count) of the current document
//   - avgDocLen: average document length across the corpus
//   - k1:       term frequency saturation parameter (default 1.2)
//   - b:        document length normalization (default 0.75)
func ComputeBM25(tf, df, totalDocs, docLen int, avgDocLen float64, k1, b float64) float64 {
	if tf == 0 || df == 0 || totalDocs == 0 {
		return 0
	}

	idf := math.Log((float64(totalDocs)-float64(df)+0.5) / (float64(df) + 0.5))
	if idf < 0 {
		idf = 0
	}

	tfNorm := (float64(tf) * (k1 + 1)) /
		(float64(tf) + k1*(1-b+b*(float64(docLen)/avgDocLen)))

	return idf * tfNorm
}
