package client

import "context"

type Engine interface {
	Execute(context.Context, ...string) error
}
type EngineFunc func(context.Context, ...string) error

func (f EngineFunc) Execute(ctx context.Context, args ...string) error { return f(ctx, args...) }

type Inventory interface {
	Fetch(context.Context, string) ([]byte, error)
}
