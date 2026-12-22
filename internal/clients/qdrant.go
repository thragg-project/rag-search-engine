package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/thragg-project/rag-search-engine/internal/core"
	apperrors "github.com/thragg-project/rag-search-engine/internal/errors"
)

type Qdrant struct{ endpoint }

func NewQdrant(baseURL, apiKey string, client *http.Client) *Qdrant {
	return &Qdrant{newEndpoint(baseURL, client, apiKey)}
}

func (q *Qdrant) Search(
	ctx context.Context,
	collection string,
	vector []float32,
	limit int,
) ([]core.Match, error) {
	request := map[string]any{
		"query":        vector,
		"limit":        limit,
		"with_payload": true,
		"with_vector":  false,
		"filter": map[string]any{
			"must_not": []any{
				map[string]any{"key": "deprecated", "match": map[string]any{"value": true}},
			},
		},
	}
	var response struct {
		Result struct {
			Points []struct {
				ID      json.RawMessage `json:"id"`
				Score   float32         `json:"score"`
				Payload map[string]any  `json:"payload"`
			} `json:"points"`
		} `json:"result"`
		Status string `json:"status"`
	}
	path := "/collections/" + url.PathEscape(collection) + "/points/query"
	if _, err := q.request(ctx, http.MethodPost, path, request, &response); err != nil {
		return nil, err
	}
	if response.Status != "ok" || response.Result.Points == nil {
		return nil, fmt.Errorf("%w: invalid Qdrant query response", apperrors.ErrDependency)
	}
	matches := make([]core.Match, 0, len(response.Result.Points))
	for _, point := range response.Result.Points {
		id, err := pointID(point.ID)
		if err != nil {
			return nil, err
		}
		text, ok := point.Payload["text"].(string)
		if !ok {
			return nil, fmt.Errorf(
				"%w: Qdrant point %s lacks text payload",
				apperrors.ErrDependency,
				id,
			)
		}
		delete(point.Payload, "text")
		matches = append(
			matches,
			core.Match{PointID: id, Score: point.Score, Text: text, Metadata: point.Payload},
		)
	}
	return matches, nil
}

func pointID(raw json.RawMessage) (string, error) {
	var id string
	if err := json.Unmarshal(raw, &id); err == nil && id != "" {
		return id, nil
	}
	var number uint64
	if len(raw) == 0 || string(raw) == "null" || json.Unmarshal(raw, &number) != nil {
		return "", fmt.Errorf("%w: invalid Qdrant point ID", apperrors.ErrDependency)
	}
	return strconv.FormatUint(number, 10), nil
}

func (q *Qdrant) Check(ctx context.Context) error {
	_, err := q.request(ctx, http.MethodGet, "/readyz", nil, nil)
	return err
}
