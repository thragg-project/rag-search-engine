package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/thragg-project/rag-search-engine/internal/core"
	apperrors "github.com/thragg-project/rag-search-engine/internal/errors"
)

type StorageReader interface {
	GetStorage(ctx context.Context, id int64) (core.Storage, error)
}

type Embedder interface {
	EmbedQuery(ctx context.Context, model, query string) ([]float32, error)
}

type VectorIndex interface {
	Search(
		ctx context.Context,
		collection string,
		vector []float32,
		limit int,
	) ([]core.Match, error)
}

type SearchService struct {
	storages   StorageReader
	embeddings Embedder
	index      VectorIndex
}

func NewSearchService(
	storages StorageReader,
	embeddings Embedder,
	index VectorIndex,
) *SearchService {
	return &SearchService{storages: storages, embeddings: embeddings, index: index}
}

func (s *SearchService) Search(
	ctx context.Context,
	request core.SearchRequest,
) ([]core.StorageResult, error) {
	query := strings.TrimSpace(request.Query)
	if query == "" || len(request.StorageIDs) == 0 || len(request.StorageIDs) > 20 ||
		request.Limit < 1 ||
		request.Limit > 100 {
		return nil, fmt.Errorf(
			"%w: query, 1-20 unique storage IDs and limit 1-100 are required",
			apperrors.ErrInvalidArgument,
		)
	}
	seen := make(map[int64]struct{}, len(request.StorageIDs))
	storages := make([]core.Storage, 0, len(request.StorageIDs))
	for _, id := range request.StorageIDs {
		if _, exists := seen[id]; id <= 0 || exists {
			return nil, fmt.Errorf(
				"%w: storage IDs must be positive and unique",
				apperrors.ErrInvalidArgument,
			)
		}
		seen[id] = struct{}{}
		storage, err := s.storages.GetStorage(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("load storage %d: %w", id, err)
		}
		storages = append(storages, storage)
	}

	vectors := make(map[string][]float32)
	results := make([]core.StorageResult, 0, len(storages))
	for _, storage := range storages {
		vector, ok := vectors[storage.EmbeddingModel]
		if !ok {
			var err error
			vector, err = s.embeddings.EmbedQuery(ctx, storage.EmbeddingModel, query)
			if err != nil {
				return nil, fmt.Errorf("embed query with model %s: %w", storage.EmbeddingModel, err)
			}
			vectors[storage.EmbeddingModel] = vector
		}
		if len(vector) != storage.Dimensions {
			return nil, fmt.Errorf(
				"%w: storage %d expects %d vector dimensions, received %d",
				apperrors.ErrDependency,
				storage.ID,
				storage.Dimensions,
				len(vector),
			)
		}
		matches, err := s.index.Search(ctx, storage.Collection, vector, request.Limit)
		if err != nil {
			return nil, fmt.Errorf("search storage %d: %w", storage.ID, err)
		}
		results = append(results, core.StorageResult{StorageID: storage.ID, Matches: matches})
	}
	return results, nil
}
