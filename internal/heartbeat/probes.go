package heartbeat

import (
	"time"

	"github.com/thragg-project/rag-search-engine/pkg/probes"
)

func NewProbes(dependencies ...Checker) *probes.Probes {
	appProbes := probes.NewProbes()
	appProbes.SetReadinessHeartbeat(
		ReadinessHeartbeat{dependencies: dependencies},
		5*time.Second,
		3*time.Second,
	)
	return appProbes
}
