package clients

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/thragg-project/rag-search-engine/internal/core"
	apperrors "github.com/thragg-project/rag-search-engine/internal/errors"
)

type Manager struct{ endpoint }

func NewManager(baseURL string, client *http.Client) *Manager {
	return &Manager{newEndpoint(baseURL, client, "")}
}

func (m *Manager) GetStorage(ctx context.Context, id int64) (core.Storage, error) {
	var response struct {
		ID             int64  `json:"id"`
		Collection     string `json:"collection"`
		EmbeddingModel string `json:"embeddingModel"`
		Dimensions     string `json:"dimensions"`
	}
	status, err := m.request(
		ctx,
		http.MethodGet,
		"/api/v1/storages/"+strconv.FormatInt(id, 10),
		nil,
		&response,
	)
	if status == http.StatusNotFound {
		return core.Storage{}, fmt.Errorf("%w: storage %d", apperrors.ErrNotFound, id)
	}
	if err != nil {
		return core.Storage{}, err
	}
	dimensions, err := strconv.Atoi(response.Dimensions)
	if err != nil || dimensions <= 0 || response.ID != id ||
		strings.TrimSpace(response.Collection) == "" ||
		strings.TrimSpace(response.EmbeddingModel) == "" {
		return core.Storage{}, fmt.Errorf(
			"%w: invalid configuration for storage %d",
			apperrors.ErrDependency,
			id,
		)
	}
	return core.Storage{
		ID:             response.ID,
		Collection:     response.Collection,
		EmbeddingModel: response.EmbeddingModel,
		Dimensions:     dimensions,
	}, nil
}

func (m *Manager) Check(ctx context.Context) error {
	_, err := m.request(ctx, http.MethodGet, "/api/v1/storages", nil, nil)
	return err
}
