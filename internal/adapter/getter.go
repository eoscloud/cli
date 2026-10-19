package adapter

import (
	"context"
	"net/url"

	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// Ensures that getterAdapter[D] implements api.Getter[D].
var _ api.Getter[any] = (*getterAdapter[any])(nil)

// NewGetterAdapter wraps func(ctx, id) (*D, error) as api.Getter[D]. It lets
// an underlying client method that doesn't accept url.Values (e.g. because
// its resource has no such query options) be adapted to the api.Getter
// interface expected by the generic get command.
type getterAdapter[D any] struct {
	fn func(context.Context, string) (*D, error)
}

func (a *getterAdapter[D]) Get(ctx context.Context, id string, _ url.Values) (*D, error) {
	return a.fn(ctx, id)
}

func NewGetterAdapter[D any](fn func(context.Context, string) (*D, error)) api.Getter[D] {
	return &getterAdapter[D]{fn: fn}
}
