package adapter

import (
	"context"
	"net/url"

	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// Ensures that listerAdapter[O] implements api.Lister[O].
var _ api.Lister[any] = (*listerAdapter[any])(nil)

// NewListerAdapter wraps func(ctx, url.Values) (*api.Page[O], error) as
// api.Lister[O]. It lets a list call be intercepted, e.g. to inject a default
// filter, without needing a bespoke type per resource.
type listerAdapter[O any] struct {
	fn func(context.Context, url.Values) (*api.Page[O], error)
}

func (a *listerAdapter[O]) List(ctx context.Context, filter url.Values) (*api.Page[O], error) {
	return a.fn(ctx, filter)
}

func NewListerAdapter[O any](fn func(context.Context, url.Values) (*api.Page[O], error)) api.Lister[O] {
	return &listerAdapter[O]{fn: fn}
}
