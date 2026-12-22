package app

import (
	"fmt"
	"net/url"
	"time"

	"github.com/caarlos0/env"
)

type Config struct {
	Logger   LoggerConfig
	Server   ServerConfig
	Upstream UpstreamConfig
}

type LoggerConfig struct {
	Level string `env:"LOGGER_LEVEL" envDefault:"info"`
}

type ServerConfig struct {
	Host            string `env:"SERVER_HOST"             envDefault:"0.0.0.0"`
	APIPort         int    `env:"SERVER_API_PORT"         envDefault:"8000"`
	HealthcheckPort int    `env:"SERVER_HEALTHCHECK_PORT" envDefault:"8081"`
	MetricsPort     int    `env:"SERVER_METRICS_PORT"     envDefault:"9090"`
}

type UpstreamConfig struct {
	ManagerURL    string        `env:"RAG_MANAGER_URL,required"`
	EmbeddingsURL string        `env:"EMBEDDING_SERVICE_URL,required"`
	QdrantURL     string        `env:"QDRANT_URL,required"`
	QdrantAPIKey  string        `env:"QDRANT_API_KEY"`
	Timeout       time.Duration `env:"UPSTREAM_TIMEOUT"               envDefault:"30s"`
}

func NewConfig() (Config, error) {
	var cfg Config
	for _, group := range []any{&cfg.Logger, &cfg.Server, &cfg.Upstream} {
		if err := env.Parse(group); err != nil {
			return Config{}, err
		}
	}
	for name, value := range map[string]string{
		"RAG_MANAGER_URL":       cfg.Upstream.ManagerURL,
		"EMBEDDING_SERVICE_URL": cfg.Upstream.EmbeddingsURL,
		"QDRANT_URL":            cfg.Upstream.QdrantURL,
	} {
		u, err := url.Parse(value)
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") ||
			u.User != nil ||
			u.RawQuery != "" ||
			u.Fragment != "" {
			return Config{}, fmt.Errorf("%s must be an HTTP or HTTPS base URL", name)
		}
	}
	if cfg.Upstream.Timeout <= 0 {
		return Config{}, fmt.Errorf("UPSTREAM_TIMEOUT must be positive")
	}
	return cfg, nil
}
