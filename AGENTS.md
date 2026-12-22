# Repository instructions

RAG Search Engine is a stateless Go HTTP service. It reads storage configuration from rag-manager, obtains query embeddings from embedding-service, and queries Qdrant. Authorization of storage IDs belongs to the MCP caller and rag-manager.

## Structure

- `cmd/server`: process entrypoint and graceful shutdown.
- `internal/app`: configuration and dependency wiring.
- `internal/core`: domain types, independent of generated API and HTTP clients.
- `internal/services`: search use case and dependency interfaces.
- `internal/clients`: upstream HTTP adapters.
- `internal/server/handlers`: OpenAPI request/response mapping.
- `internal/server/gen`: generated code; never edit directly.
- `internal/heartbeat`, `pkg/probes`: liveness and dependency readiness.
- `deploy`: Kubernetes base manifests.

## API and configuration

Change `api/openapi.yml` before changing API types or operations; run `make gen` (or `go generate ./gen.go`) to regenerate them. Keep HTTP DTOs at the HTTP boundary. Add environment settings in `internal/app/config.go` and document them in `.env.template` and README.

Use `internal/errors` for application error categories, and map HTTP statuses centrally in `internal/server/api.go`. Use context-aware HTTP requests and preserve upstream error causes. Keep logs JSON using the existing logger; never log credentials or request payloads.

## Before finishing

Run `go test ./...` and `golangci-lint run`. Keep tests focused on API behavior, service orchestration and upstream request/response contracts. Render Kubernetes manifests with `kubectl kustomize deploy` when changed.
