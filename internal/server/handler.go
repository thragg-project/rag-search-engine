package server

import (
	"context"

	"github.com/thragg-project/rag-search-engine/internal/server/gen"
)

type SearchHandler interface {
	Search(ctx context.Context, request gen.SearchRequestObject) (gen.SearchResponseObject, error)
}

type APIHandler struct{ searchHandler SearchHandler }

func NewAPIHandler(searchHandler SearchHandler) *APIHandler {
	return &APIHandler{searchHandler: searchHandler}
}

var _ gen.StrictServerInterface = (*APIHandler)(nil)

func (h *APIHandler) Search(
	ctx context.Context,
	request gen.SearchRequestObject,
) (gen.SearchResponseObject, error) {
	return h.searchHandler.Search(ctx, request)
}
