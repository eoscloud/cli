package adapter

import (
	"context"

	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// Ensures that ctxOnlyAdapter[I] implements api.NoInputExecutor[I].
var _ api.NoInputExecutor[any] = (*ctxOnlyAdapter[any])(nil)

// NewCtxOnlyAdapter wraps func(ctx) (*O, error) as api.NoInputExecutor[O], ignoring the id.
type ctxOnlyAdapter[O any] struct {
	fn func(context.Context) (*O, error)
}

func (a *ctxOnlyAdapter[O]) Execute(ctx context.Context, _ *string) (*O, error) {
	return a.fn(ctx)
}

func NewCtxOnlyAdapter[O any](fn func(context.Context) (*O, error)) api.NoInputExecutor[O] {
	return &ctxOnlyAdapter[O]{fn: fn}
}
