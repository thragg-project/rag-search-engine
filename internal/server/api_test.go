package server_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/thragg-project/rag-search-engine/internal/clients"
	"github.com/thragg-project/rag-search-engine/internal/server"
	"github.com/thragg-project/rag-search-engine/internal/server/gen"
	"github.com/thragg-project/rag-search-engine/internal/server/handlers"
	"github.com/thragg-project/rag-search-engine/internal/services"
)

func TestSearchAPI(t *testing.T) {
	var embeddingCalls atomic.Int32
	var qdrantCalls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/storages/1", "/api/v1/storages/2":
			id := strings.TrimPrefix(r.URL.Path, "/api/v1/storages/")
			_, _ = fmt.Fprintf(
				w,
				`{"id":%s,"collection":"collection-%s","embeddingModel":"test-model","dimensions":"3"}`,
				id,
				id,
			)
		case "/api/v1/embeddings/generate":
			embeddingCalls.Add(1)
			var req struct {
				Model     string `json:"model"`
				InputType string `json:"input_type"`
				Input     []struct {
					ID   string `json:"id"`
					Text string `json:"text"`
				} `json:"input"`
			}
			if err := json.NewDecoder(r.Body).
				Decode(&req); err != nil || req.Model != "test-model" || req.InputType != "query" || len(req.Input) != 1 ||
				req.Input[0].Text != "test query" {
				t.Errorf("unexpected embedding request: %+v, err: %v", req, err)
			}
			_, _ = io.WriteString(
				w,
				`{"model":"test-model","dimensions":3,"embeddings":[{"id":"query","vector":[1,0,0]}]}`,
			)
		case "/collections/collection-1/points/query", "/collections/collection-2/points/query":
			qdrantCalls.Add(1)
			var req struct {
				Query       []float32 `json:"query"`
				Limit       int       `json:"limit"`
				WithPayload bool      `json:"with_payload"`
				WithVector  bool      `json:"with_vector"`
				Filter      struct {
					MustNot []struct {
						Key   string `json:"key"`
						Match struct {
							Value bool `json:"value"`
						} `json:"match"`
					} `json:"must_not"`
				} `json:"filter"`
			}
			if err := json.NewDecoder(r.Body).
				Decode(&req); err != nil || len(req.Query) != 3 || req.Query[0] != 1 || req.Limit != 10 || !req.WithPayload || req.WithVector || len(req.Filter.MustNot) != 1 || req.Filter.MustNot[0].Key != "deprecated" ||
				!req.Filter.MustNot[0].Match.Value {
				t.Errorf("unexpected Qdrant request: %+v, err: %v", req, err)
			}
			_, _ = io.WriteString(
				w,
				`{"status":"ok","result":{"points":[{"id":9007199254740993,"score":0.8,"payload":{"text":"a fragment","source_id":"source-1"}}]}}`,
			)
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()
	service := services.NewSearchService(
		clients.NewManager(upstream.URL, upstream.Client()),
		clients.NewEmbeddings(upstream.URL, upstream.Client()),
		clients.NewQdrant(upstream.URL, "", upstream.Client()),
	)
	api := server.NewAPIServer("localhost", 0, slog.New(slog.DiscardHandler))
	if err := api.RegisterHandlers(handlers.NewSearchHandler(service)); err != nil {
		t.Fatal(err)
	}

	resp := searchRequest(api, `{"query":"test query","storage_ids":[1,2]}`)
	if resp.Code != http.StatusOK {
		t.Fatalf("status %d: %s", resp.Code, resp.Body.String())
	}
	var body gen.SearchResponse
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Results) != 2 || body.Results[0].StorageId != 1 || body.Results[1].StorageId != 2 {
		t.Fatalf("unexpected results: %+v", body.Results)
	}
	for _, result := range body.Results {
		if len(result.Matches) != 1 {
			t.Fatalf("wrong matches: %+v", result.Matches)
		}
		match := result.Matches[0]
		if match.PointId != "9007199254740993" || match.Text != "a fragment" ||
			match.Metadata["source_id"] != "source-1" {
			t.Fatalf("wrong match: %+v", match)
		}
	}
	if embeddingCalls.Load() != 1 || qdrantCalls.Load() != 2 {
		t.Fatalf(
			"unexpected upstream call counts: embeddings=%d, Qdrant=%d",
			embeddingCalls.Load(),
			qdrantCalls.Load(),
		)
	}

	for _, tc := range []struct {
		name, body string
		status     int
	}{
		{name: "blank query", body: `{"query":"   ","storage_ids":[1]}`, status: http.StatusBadRequest},
		{name: "duplicate storage", body: `{"query":"test query","storage_ids":[1,1]}`, status: http.StatusBadRequest},
		{name: "unknown storage", body: `{"query":"test query","storage_ids":[3]}`, status: http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := searchRequest(api, tc.body)
			if resp.Code != tc.status {
				t.Fatalf("status %d want %d: %s", resp.Code, tc.status, resp.Body.String())
			}
		})
	}
}

func searchRequest(handler http.Handler, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequestWithContext(
		context.Background(),
		http.MethodPost,
		"/api/v1/search",
		strings.NewReader(body),
	)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
