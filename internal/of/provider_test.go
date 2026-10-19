package of

import (
	"context"
	"testing"

	"github.com/open-feature/go-sdk/openfeature"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

func newProvider(kv map[string]any) *ViperFeatureProvider {
	v := viper.New()
	for k, val := range kv {
		v.Set(k, val)
	}
	return NewViperFeatureProvider(v)
}

var ctx = context.Background()
var evalCtx = openfeature.FlattenedContext{}

func TestMetadata(t *testing.T) {
	p := newProvider(nil)
	assert.Equal(t, "viper-provider", p.Metadata().Name)
}

func TestHooks(t *testing.T) {
	p := newProvider(nil)
	assert.Empty(t, p.Hooks())
}

func TestBooleanEvaluation(t *testing.T) {
	t.Run("returns value when completion is set", func(t *testing.T) {
		p := newProvider(map[string]any{"feature.enabled": true})
		res := p.BooleanEvaluation(ctx, "feature.enabled", false, evalCtx)
		assert.True(t, res.Value)
		assert.Equal(t, openfeature.StaticReason, res.Reason)
		assert.Equal(t, openfeature.ResolutionError{}, res.ResolutionError)
	})

	t.Run("returns default when completion is not set", func(t *testing.T) {
		p := newProvider(nil)
		res := p.BooleanEvaluation(ctx, "missing", true, evalCtx)
		assert.True(t, res.Value)
		assert.Equal(t, openfeature.ErrorReason, res.Reason)
		assert.Equal(t, openfeature.NewFlagNotFoundResolutionError("completion 'missing' not found"), res.ResolutionError)
	})
}

func TestStringEvaluation(t *testing.T) {
	t.Run("returns value when completion is set", func(t *testing.T) {
		p := newProvider(map[string]any{"tier": "pro"})
		res := p.StringEvaluation(ctx, "tier", "free", evalCtx)
		assert.Equal(t, "pro", res.Value)
		assert.Equal(t, openfeature.StaticReason, res.Reason)
		assert.Equal(t, openfeature.ResolutionError{}, res.ResolutionError)
	})

	t.Run("returns default when completion is not set", func(t *testing.T) {
		p := newProvider(nil)
		res := p.StringEvaluation(ctx, "missing", "default", evalCtx)
		assert.Equal(t, "default", res.Value)
		assert.Equal(t, openfeature.ErrorReason, res.Reason)
		assert.Equal(t, openfeature.NewFlagNotFoundResolutionError("completion 'missing' not found"), res.ResolutionError)
	})
}

func TestFloatEvaluation(t *testing.T) {
	t.Run("returns value when completion is set", func(t *testing.T) {
		p := newProvider(map[string]any{"rate": 0.75})
		res := p.FloatEvaluation(ctx, "rate", 0.0, evalCtx)
		assert.InDelta(t, 0.75, res.Value, 1e-9)
		assert.Equal(t, openfeature.StaticReason, res.Reason)
		assert.Equal(t, openfeature.ResolutionError{}, res.ResolutionError)
	})

	t.Run("returns default when completion is not set", func(t *testing.T) {
		p := newProvider(nil)
		res := p.FloatEvaluation(ctx, "missing", 1.5, evalCtx)
		assert.InDelta(t, 1.5, res.Value, 1e-9)
		assert.Equal(t, openfeature.ErrorReason, res.Reason)
		assert.Equal(t, openfeature.NewFlagNotFoundResolutionError(""), res.ResolutionError)
	})
}

func TestIntEvaluation(t *testing.T) {
	t.Run("returns value when completion is set", func(t *testing.T) {
		p := newProvider(map[string]any{"limit": 42})
		res := p.IntEvaluation(ctx, "limit", 0, evalCtx)
		assert.Equal(t, int64(42), res.Value)
		assert.Equal(t, openfeature.StaticReason, res.Reason)
		assert.Equal(t, openfeature.ResolutionError{}, res.ResolutionError)
	})

	t.Run("returns default when completion is not set", func(t *testing.T) {
		p := newProvider(nil)
		res := p.IntEvaluation(ctx, "missing", int64(99), evalCtx)
		assert.Equal(t, int64(99), res.Value)
		assert.Equal(t, openfeature.ErrorReason, res.Reason)
		assert.Equal(t, openfeature.NewFlagNotFoundResolutionError(""), res.ResolutionError)
	})
}

func TestObjectEvaluation(t *testing.T) {
	t.Run("returns value when completion is set", func(t *testing.T) {
		p := newProvider(map[string]any{"config": map[string]any{"key": "val"}})
		res := p.ObjectEvaluation(ctx, "config", nil, evalCtx)
		assert.NotNil(t, res.Value)
		assert.Equal(t, openfeature.StaticReason, res.Reason)
		assert.Equal(t, openfeature.ResolutionError{}, res.ResolutionError)
	})

	t.Run("returns default when completion is not set", func(t *testing.T) {
		p := newProvider(nil)
		sentinel := struct{ X int }{X: 1}
		res := p.ObjectEvaluation(ctx, "missing", sentinel, evalCtx)
		assert.Equal(t, sentinel, res.Value)
		assert.Equal(t, openfeature.ErrorReason, res.Reason)
		assert.Equal(t, openfeature.NewFlagNotFoundResolutionError(""), res.ResolutionError)
	})
}
