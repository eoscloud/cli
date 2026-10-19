package adapter

import (
	"context"

	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// Ensures that creatorAdapter[C, D] implements api.Creator[C, D].
var _ api.Creator[any, any] = (*creatorAdapter[any, any])(nil)

// NewCreatorAdapter wraps func(ctx, *C) (*D, error) as api.Creator[C, D]. It
// lets a CLI-only input type C (e.g. one that omits a field implied by the
// current scope) be adapted to the wire request type expected by the
// underlying client method.
type creatorAdapter[C, D any] struct {
	fn func(context.Context, *C) (*D, error)
}

func (a *creatorAdapter[C, D]) Create(ctx context.Context, object *C) (*D, error) {
	return a.fn(ctx, object)
}

func NewCreatorAdapter[C, D any](fn func(context.Context, *C) (*D, error)) api.Creator[C, D] {
	return &creatorAdapter[C, D]{fn: fn}
}
