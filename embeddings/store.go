package embeddings

import (
	"context"
	"fmt"
	"log"

	"github.com/qdrant/go-client/qdrant"
)

// VectorChunk is a chunk of text with its embedding, ready for storage in Qdrant.
type VectorChunk struct {
	ID        uint64
	PageID    int64
	URL       string
	Title     string
	ChunkText string
	Vector    []float32
}

// VectorResult is a search result from Qdrant.
type VectorResult struct {
	PageID    int64
	URL       string
	Title     string
	ChunkText string
	Score     float32
}

// VectorStore manages the Qdrant vector database.
type VectorStore struct {
	client *qdrant.Client
}

// NewVectorStore creates a connection to Qdrant.
func NewVectorStore(host string, port int) (*VectorStore, error) {
	client, err := qdrant.NewClient(&qdrant.Config{
		Host: host,
		Port: port,
	})
	if err != nil {
		return nil, fmt.Errorf("create qdrant client: %w", err)
	}

	log.Printf("[vector-store] Connected to Qdrant at %s:%d", host, port)

	return &VectorStore{client: client}, nil
}

// Ping checks if the Qdrant connection is healthy.
func (vs *VectorStore) Ping(ctx context.Context) error {
	_, err := vs.client.ListCollections(ctx)
	if err != nil {
		return fmt.Errorf("qdrant ping: %w", err)
	}
	return nil
}

// EnsureCollection creates the collection if it doesn't already exist.
func (vs *VectorStore) EnsureCollection(ctx context.Context, name string, vectorSize uint64) error {
	exists, err := vs.client.CollectionExists(ctx, name)
	if err != nil {
		return fmt.Errorf("check collection %q: %w", name, err)
	}
	if exists {
		log.Printf("[vector-store] Collection %q already exists", name)
		return nil
	}

	// Create the collection
	err = vs.client.CreateCollection(ctx, &qdrant.CreateCollection{
		CollectionName: name,
		VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
			Size:     vectorSize,
			Distance: qdrant.Distance_Cosine,
		}),
	})
	if err != nil {
		return fmt.Errorf("create collection %q: %w", name, err)
	}

	log.Printf("[vector-store] Created collection %q (dim=%d)", name, vectorSize)
	return nil
}

// UpsertChunks inserts or updates vector chunks in a collection.
func (vs *VectorStore) UpsertChunks(ctx context.Context, collectionName string, chunks []VectorChunk) error {
	if len(chunks) == 0 {
		return nil
	}

	// Process in batches of 100
	batchSize := 100
	for i := 0; i < len(chunks); i += batchSize {
		end := i + batchSize
		if end > len(chunks) {
			end = len(chunks)
		}

		batch := chunks[i:end]
		points := make([]*qdrant.PointStruct, len(batch))

		for j, chunk := range batch {
			points[j] = &qdrant.PointStruct{
				Id:      qdrant.NewIDNum(chunk.ID),
				Vectors: qdrant.NewVectors(chunk.Vector...),
				Payload: qdrant.NewValueMap(map[string]any{
					"page_id":    chunk.PageID,
					"url":        chunk.URL,
					"title":      chunk.Title,
					"chunk_text": chunk.ChunkText,
				}),
			}
		}

		_, err := vs.client.Upsert(ctx, &qdrant.UpsertPoints{
			CollectionName: collectionName,
			Points:         points,
		})
		if err != nil {
			return fmt.Errorf("upsert batch starting at %d: %w", i, err)
		}
	}

	return nil
}

// Search performs a nearest-neighbor search in the collection using the Query API.
func (vs *VectorStore) Search(ctx context.Context, collectionName string, queryVector []float32, limit uint64) ([]VectorResult, error) {
	searchResult, err := vs.client.Query(ctx, &qdrant.QueryPoints{
		CollectionName: collectionName,
		Query:          qdrant.NewQuery(queryVector...),
		Limit:          &limit,
		WithPayload:    qdrant.NewWithPayload(true),
	})
	if err != nil {
		return nil, fmt.Errorf("qdrant query: %w", err)
	}

	results := make([]VectorResult, 0, len(searchResult))
	for _, pt := range searchResult {
		result := VectorResult{
			Score: pt.Score,
		}

		if payload := pt.Payload; payload != nil {
			if v, ok := payload["page_id"]; ok {
				if iv, ok := v.GetKind().(*qdrant.Value_IntegerValue); ok {
					result.PageID = iv.IntegerValue
				}
			}
			if v, ok := payload["url"]; ok {
				if sv, ok := v.GetKind().(*qdrant.Value_StringValue); ok {
					result.URL = sv.StringValue
				}
			}
			if v, ok := payload["title"]; ok {
				if sv, ok := v.GetKind().(*qdrant.Value_StringValue); ok {
					result.Title = sv.StringValue
				}
			}
			if v, ok := payload["chunk_text"]; ok {
				if sv, ok := v.GetKind().(*qdrant.Value_StringValue); ok {
					result.ChunkText = sv.StringValue
				}
			}
		}

		results = append(results, result)
	}

	return results, nil
}

// DeleteByPageID removes all vectors associated with a page ID.
func (vs *VectorStore) DeleteByPageID(ctx context.Context, collectionName string, pageID int64) error {
	_, err := vs.client.Delete(ctx, &qdrant.DeletePoints{
		CollectionName: collectionName,
		Points: &qdrant.PointsSelector{
			PointsSelectorOneOf: &qdrant.PointsSelector_Filter{
				Filter: &qdrant.Filter{
					Must: []*qdrant.Condition{
						qdrant.NewMatchInt("page_id", pageID),
					},
				},
			},
		},
	})
	if err != nil {
		return fmt.Errorf("delete vectors for page %d: %w", pageID, err)
	}
	return nil
}
