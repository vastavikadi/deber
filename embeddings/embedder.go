package embeddings

import (
	"context"
	"fmt"
	"log"
	"os"

	huggingface "github.com/vastavikadi/huggingface-go"
)

// Embedder wraps the HuggingFace Inference API for text embeddings.
type Embedder struct {
	client *huggingface.Client
	model  string
}

// NewEmbedder creates an Embedder using the HuggingFace Inference API.
func NewEmbedder(model string) (*Embedder, error) {
	token := os.Getenv("HF_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("HF_TOKEN environment variable is not set")
	}

	client := huggingface.NewClient(huggingface.WithToken(token))

	log.Printf("[embedder] Initialized with model: %s", model)

	return &Embedder{
		client: client,
		model:  model,
	}, nil
}

// EmbedBatch generates embeddings for a batch of texts.
// The HuggingFace API returns float64, we convert to float32 for Qdrant.
func (e *Embedder) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}

	resp, err := e.client.Embeddings.EmbedBatch(ctx, huggingface.EmbedBatchRequest{
		Model:  e.model,
		Inputs: texts,
	})
	if err != nil {
		return nil, fmt.Errorf("embed batch (%d texts): %w", len(texts), err)
	}

	// Convert [][]float64 to [][]float32 for Qdrant compatibility
	result := make([][]float32, len(resp))
	for i, vec := range resp {
		f32 := make([]float32, len(vec))
		for j, v := range vec {
			f32[j] = float32(v)
		}
		result[i] = f32
	}

	return result, nil
}

// EmbedQuery generates an embedding for a single query text.
func (e *Embedder) EmbedQuery(ctx context.Context, text string) ([]float32, error) {
	embeddings, err := e.EmbedBatch(ctx, []string{text})
	if err != nil {
		return nil, fmt.Errorf("embed query: %w", err)
	}
	if len(embeddings) == 0 {
		return nil, fmt.Errorf("empty embedding response for query")
	}
	return embeddings[0], nil
}
