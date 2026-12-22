package app

import (
	"net/http"

	"github.com/thragg-project/rag-search-engine/internal/clients"
	"github.com/thragg-project/rag-search-engine/internal/heartbeat"
	"github.com/thragg-project/rag-search-engine/internal/services"
	"github.com/thragg-project/rag-search-engine/pkg/probes"
)

type Container struct {
	Probes        *probes.Probes
	SearchService *services.SearchService
	httpClient    *http.Client
}

func NewContainer(cfg Config) Container {
	client := &http.Client{Timeout: cfg.Upstream.Timeout}
	manager := clients.NewManager(cfg.Upstream.ManagerURL, client)
	embeddings := clients.NewEmbeddings(cfg.Upstream.EmbeddingsURL, client)
	qdrant := clients.NewQdrant(cfg.Upstream.QdrantURL, cfg.Upstream.QdrantAPIKey, client)
	return Container{
		Probes:        heartbeat.NewProbes(manager, embeddings, qdrant),
		SearchService: services.NewSearchService(manager, embeddings, qdrant),
		httpClient:    client,
	}
}

func (c Container) Close() {
	c.httpClient.CloseIdleConnections()
}
