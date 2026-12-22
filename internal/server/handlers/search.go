package handlers

import (
	"context"
	"fmt"

	"github.com/thragg-project/rag-search-engine/internal/core"
	apperrors "github.com/thragg-project/rag-search-engine/internal/errors"
	"github.com/thragg-project/rag-search-engine/internal/server/gen"
)

type SearchService interface {
	Search(ctx context.Context, request core.SearchRequest) ([]core.StorageResult, error)
}

type SearchHandler struct{ service SearchService }

func NewSearchHandler(
	service SearchService,
) *SearchHandler {
	return &SearchHandler{service: service}
}

func (h *SearchHandler) Search(
	ctx context.Context,
	request gen.SearchRequestObject,
) (gen.SearchResponseObject, error) {
	if request.Body == nil {
		return nil, fmt.Errorf("%w: request body is required", apperrors.ErrInvalidArgument)
	}
	limit := 10
	if request.Body.Limit != nil {
		limit = *request.Body.Limit
	}
	results, err := h.service.Search(
		ctx,
		core.SearchRequest{
			Query:      request.Body.Query,
			StorageIDs: request.Body.StorageIds,
			Limit:      limit,
		},
	)
	if err != nil {
		return nil, err
	}
	response := gen.SearchResponse{Results: make([]gen.StorageResult, 0, len(results))}
	for _, result := range results {
		matches := make([]gen.Match, 0, len(result.Matches))
		for _, match := range result.Matches {
			matches = append(
				matches,
				gen.Match{
					PointId:  match.PointID,
					Score:    match.Score,
					Text:     match.Text,
					Metadata: match.Metadata,
				},
			)
		}
		response.Results = append(
			response.Results,
			gen.StorageResult{StorageId: result.StorageID, Matches: matches},
		)
	}
	return gen.Search200JSONResponse(response), nil
}
