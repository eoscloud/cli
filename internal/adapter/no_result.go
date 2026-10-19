package adapter

import (
	"context"

	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// Ensures that noResultAdapter[I] implements api.NoResultExecutor[I].
var _ api.NoResultExecutor[any] = (*noResultAdapter[any])(nil)

// NewNoResultAdapter wraps func(ctx, *string, *I) error as api.NoResultExecutor[I].
type noResultAdapter[I any] struct {
	fn func(context.Context, *string, *I) error
}

func (a *noResultAdapter[I]) Execute(ctx context.Context, id *string, input *I) error {
	return a.fn(ctx, id, input)
}

func NewNoResultAdapter[I any](fn func(context.Context, *string, *I) error) api.NoResultExecutor[I] {
	return &noResultAdapter[I]{fn: fn}
}
