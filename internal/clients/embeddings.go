package clients

import (
	"context"
	"fmt"
	"net/http"

	apperrors "github.com/thragg-project/rag-search-engine/internal/errors"
)

type Embeddings struct{ endpoint }

func NewEmbeddings(baseURL string, client *http.Client) *Embeddings {
	return &Embeddings{newEndpoint(baseURL, client, "")}
}

func (e *Embeddings) EmbedQuery(ctx context.Context, model, query string) ([]float32, error) {
	input := struct {
		Model     string           `json:"model"`
		InputType string           `json:"input_type"`
		Input     []embeddingInput `json:"input"`
	}{Model: model, InputType: "query", Input: []embeddingInput{{ID: "query", Text: query}}}
	var response struct {
		Model      string `json:"model"`
		Dimensions int    `json:"dimensions"`
		Embeddings []struct {
			ID     string    `json:"id"`
			Vector []float32 `json:"vector"`
		} `json:"embeddings"`
	}
	if _, err := e.request(
		ctx,
		http.MethodPost,
		"/api/v1/embeddings/generate",
		input,
		&response,
	); err != nil {
		return nil, err
	}
	if response.Model != model || response.Dimensions <= 0 || len(response.Embeddings) != 1 ||
		response.Embeddings[0].ID != "query" ||
		len(response.Embeddings[0].Vector) != response.Dimensions {
		return nil, fmt.Errorf(
			"%w: invalid response from embedding-service",
			apperrors.ErrDependency,
		)
	}
	return response.Embeddings[0].Vector, nil
}

type embeddingInput struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

func (e *Embeddings) Check(ctx context.Context) error {
	_, err := e.request(ctx, http.MethodGet, "/api/v1/embeddings/models", nil, nil)
	return err
}
