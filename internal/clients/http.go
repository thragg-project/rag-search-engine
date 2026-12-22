package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	apperrors "github.com/thragg-project/rag-search-engine/internal/errors"
)

type endpoint struct {
	baseURL string
	http    *http.Client
	apiKey  string
}

func newEndpoint(baseURL string, httpClient *http.Client, apiKey string) endpoint {
	return endpoint{baseURL: strings.TrimRight(baseURL, "/"), http: httpClient, apiKey: apiKey}
}

func (e endpoint) request(
	ctx context.Context,
	method, path string,
	input, output any,
) (int, error) {
	var body io.Reader
	if input != nil {
		data, err := json.Marshal(input)
		if err != nil {
			return 0, err
		}
		body = bytes.NewReader(data)
	}
	request, err := http.NewRequestWithContext(ctx, method, e.baseURL+path, body)
	if err != nil {
		return 0, fmt.Errorf("%w: create upstream request: %w", apperrors.ErrDependency, err)
	}
	request.Header.Set("Accept", "application/json")
	if input != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if e.apiKey != "" {
		request.Header.Set("api-key", e.apiKey)
	}
	response, err := e.http.Do(request)
	if err != nil {
		return 0, fmt.Errorf("%w: upstream request: %w", apperrors.ErrDependency, err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return response.StatusCode, fmt.Errorf(
			"%w: upstream returned HTTP %d",
			apperrors.ErrDependency,
			response.StatusCode,
		)
	}
	if output != nil {
		if err := json.NewDecoder(response.Body).Decode(output); err != nil {
			return response.StatusCode, fmt.Errorf(
				"%w: decode upstream response: %w",
				apperrors.ErrDependency,
				err,
			)
		}
	} else if _, err := io.Copy(io.Discard, response.Body); err != nil {
		return response.StatusCode, fmt.Errorf(
			"%w: read upstream response: %w",
			apperrors.ErrDependency,
			err,
		)
	}
	return response.StatusCode, nil
}
