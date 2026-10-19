package adapter

import (
	"context"

	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// Ensures that noInputAdapter[I] implements api.NoInputExecutor[I].
var _ api.NoInputExecutor[any] = (*noInputAdapter[any])(nil)

// NewNoInputAdapter wraps func(ctx, *string) (*O, error) as api.NoInputExecutor[O].
type noInputAdapter[O any] struct {
	fn func(context.Context, *string) (*O, error)
}

func (a *noInputAdapter[O]) Execute(ctx context.Context, id *string) (*O, error) {
	return a.fn(ctx, id)
}

func NewNoInputAdapter[O any](fn func(context.Context, *string) (*O, error)) api.NoInputExecutor[O] {
	return &noInputAdapter[O]{fn: fn}
}
