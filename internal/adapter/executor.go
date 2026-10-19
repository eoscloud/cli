package adapter

import (
	"context"

	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// Ensures that ioExecutorAdapter[I, O] implements api.Executor[I, O].
var _ api.Executor[any, any] = (*ioExecutorAdapter[any, any])(nil)

// NewIOExecutorAdapter wraps func(ctx, *string, *I) (*O, error) as api.Executor[I, O].
type ioExecutorAdapter[I, O any] struct {
	fn func(context.Context, *string, *I) (*O, error)
}

func (a *ioExecutorAdapter[I, O]) Execute(ctx context.Context, id *string, input *I) (*O, error) {
	return a.fn(ctx, id, input)
}

func NewIOExecutorAdapter[I, O any](fn func(context.Context, *string, *I) (*O, error)) api.Executor[I, O] {
	return &ioExecutorAdapter[I, O]{fn: fn}
}
