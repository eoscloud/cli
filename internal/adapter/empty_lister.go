package adapter

import (
	"context"
	"net/url"

	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// Ensures that emptyListerAdapter[T] implements api.Lister[T].
var _ api.Lister[any] = (*emptyListerAdapter[any])(nil)

// NewEmptyListerAdapter implements api.Lister[T] returning an empty page (no-op tab completion).
type emptyListerAdapter[T any] struct{}

func (l *emptyListerAdapter[T]) List(_ context.Context, _ url.Values) (*api.Page[T], error) {
	return &api.Page[T]{}, nil
}

func NewEmptyListerAdapter[T any]() api.Lister[T] {
	return &emptyListerAdapter[T]{}
}
