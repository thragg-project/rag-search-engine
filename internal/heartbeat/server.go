package heartbeat

import (
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/thragg-project/rag-search-engine/pkg/probes"
)

type ProbesServer struct{ *http.Server }

func NewProbesServer(host string, port int, appProbes *probes.Probes) ProbesServer {
	return ProbesServer{Server: &http.Server{
		Addr:              net.JoinHostPort(host, strconv.Itoa(port)),
		Handler:           appProbes.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}}
}

func (s ProbesServer) Start() error { return s.ListenAndServe() }
