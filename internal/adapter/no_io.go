package adapter

import (
	"context"

	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// Ensures that noIOAdapter implements api.NoIOExecutor.
var _ api.NoIOExecutor = (*noIOAdapter)(nil)

// NewNoIOExecutorAdapter wraps func(ctx, *string) error as api.NoIOExecutor.
type noIOAdapter struct {
	fn func(context.Context, *string) error
}

func (a *noIOAdapter) Execute(ctx context.Context, id *string) error {
	return a.fn(ctx, id)
}

func NewNoIOExecutorAdapter(fn func(context.Context, *string) error) api.NoIOExecutor {
	return &noIOAdapter{fn: fn}
}
