package infra

import (
	"context"
	"errors"
	"fmt"
	"io"
)

type Infra struct {
	registry map[string]any
}

type HealthCheck interface {
	HealthCheck(ctx context.Context) error
}

func (r *Infra) Set(name string, reg any) {
	if r.registry == nil {
		r.registry = make(map[string]any)
	}
	r.registry[name] = reg
}

func (r *Infra) Get(name string) any {
	if r.registry == nil {
		return nil
	}

	return r.registry[name]
}

func (r *Infra) HealthCheck(ctx context.Context) error {
	if r == nil || r.registry == nil {
		return nil
	}
	var joined error
	for name, reg := range r.registry {
		hc, ok := reg.(HealthCheck)
		if !ok || hc == nil {
			continue
		}
		if err := hc.HealthCheck(ctx); err != nil {
			joined = errors.Join(joined, fmt.Errorf("%s is not healthy: %w", name, err))
		}
	}

	return joined
}

func (r *Infra) Close() {
	if r == nil || r.registry == nil {
		return
	}
	for _, reg := range r.registry {
		closer, ok := reg.(io.Closer)
		if ok && closer != nil {
			_ = closer.Close()
		}
	}
}
