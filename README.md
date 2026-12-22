# RAG Search Engine

Internal read-only service for vector search over Thragg storages. It resolves storage IDs through `rag-manager`, generates a query embedding using `embedding-service`, and searches the corresponding Qdrant collection. The caller (MCP service) is responsible for authorizing the requested storage IDs before invoking this API.

## Search API

`POST /api/v1/search`

```json
{
  "query": "How do I reset my password?",
  "storage_ids": [1, 2],
  "limit": 10
}
```

The response contains `results`, one group per storage ID, in request order. Each group has `storage_id` and `matches`, containing `point_id`, `score`, `text`, and `metadata`. Scores are ranked within each storage. The limit applies per storage (default 10, maximum 100); up to 20 unique positive storage IDs are accepted. An unknown storage returns HTTP 404. An upstream failure returns HTTP 502. Embeddings are reused within the request for storages with the same model.

For the MVP, each storage maps to a Qdrant collection containing unnamed dense vectors of the size specified by `rag-manager`. Indexed points must have a string `text` in their payload. Other payload fields are returned as metadata. Points with `deprecated: true` are excluded; points without that field are active. The indexing pipeline creates collections and inserts points. Original-file retrieval from S3 will be added separately.

## Configuration

| Environment variable | Description |
| --- | --- |
| `RAG_MANAGER_URL` | Internal rag-manager base URL |
| `EMBEDDING_SERVICE_URL` | Internal embedding-service base URL |
| `QDRANT_URL` | Qdrant HTTP base URL |
| `QDRANT_API_KEY` | Optional Qdrant API key, inject via Secret if required |
| `UPSTREAM_TIMEOUT` | HTTP timeout, default `30s` |
| `SERVER_HOST` | Listen address, default `0.0.0.0` |
| `SERVER_API_PORT` | API port, default `8000` |
| `SERVER_HEALTHCHECK_PORT` | Probe port, default `8081` |
| `LOGGER_LEVEL` | JSON log level, default `info` |

`/readyz` checks the three dependencies; `/livez` checks process liveness. No PostgreSQL or Kafka is required by the search engine.

## Development and deployment

Use Go 1.27. `make gen` regenerates the OpenAPI types and handlers. Run `go test ./...` and `golangci-lint run` before opening a PR. `deploy/` contains the Kubernetes base; set `rag-search-engine-image` to the released image in the cluster-state overlay. The release workflow publishes the Git tag as the Docker Hub tag through BuildKit.
