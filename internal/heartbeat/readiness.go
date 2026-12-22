package heartbeat

import "context"

type Checker interface {
	Check(ctx context.Context) error
}

type ReadinessHeartbeat struct {
	dependencies []Checker
}

func (h ReadinessHeartbeat) Beat(ctx context.Context) error {
	for _, dependency := range h.dependencies {
		if err := dependency.Check(ctx); err != nil {
			return err
		}
	}
	return nil
}
