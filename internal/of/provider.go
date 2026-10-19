package of

import (
	"context"
	"fmt"

	"github.com/open-feature/go-sdk/openfeature"
	"github.com/spf13/viper"
)

type ViperFeatureProvider struct {
	v *viper.Viper
}

func NewViperFeatureProvider(v *viper.Viper) *ViperFeatureProvider {
	return &ViperFeatureProvider{v: v}
}

func (p *ViperFeatureProvider) Metadata() openfeature.Metadata {
	return openfeature.Metadata{Name: "viper-provider"}
}

func (p *ViperFeatureProvider) Hooks() []openfeature.Hook {
	return []openfeature.Hook{}
}

func (p *ViperFeatureProvider) BooleanEvaluation(ctx context.Context, flag string, defaultValue bool, evalCtx openfeature.FlattenedContext) openfeature.BoolResolutionDetail {
	if !p.v.IsSet(flag) {
		return openfeature.BoolResolutionDetail{
			Value: defaultValue,
			ProviderResolutionDetail: openfeature.ProviderResolutionDetail{
				ResolutionError: openfeature.NewFlagNotFoundResolutionError(fmt.Sprintf("completion '%s' not found", flag)),
				Reason:          openfeature.ErrorReason,
			},
		}
	}
	return openfeature.BoolResolutionDetail{
		Value: p.v.GetBool(flag),
		ProviderResolutionDetail: openfeature.ProviderResolutionDetail{
			Reason: openfeature.StaticReason,
		},
	}
}

func (p *ViperFeatureProvider) StringEvaluation(ctx context.Context, flag string, defaultValue string, evalCtx openfeature.FlattenedContext) openfeature.StringResolutionDetail {
	if !p.v.IsSet(flag) {
		return openfeature.StringResolutionDetail{
			Value: defaultValue,
			ProviderResolutionDetail: openfeature.ProviderResolutionDetail{
				ResolutionError: openfeature.NewFlagNotFoundResolutionError(fmt.Sprintf("completion '%s' not found", flag)),
				Reason:          openfeature.ErrorReason,
			},
		}
	}
	return openfeature.StringResolutionDetail{
		Value:                    p.v.GetString(flag),
		ProviderResolutionDetail: openfeature.ProviderResolutionDetail{Reason: openfeature.StaticReason},
	}
}

func (p *ViperFeatureProvider) FloatEvaluation(ctx context.Context, flag string, defaultValue float64, evalCtx openfeature.FlattenedContext) openfeature.FloatResolutionDetail {
	if !p.v.IsSet(flag) {
		return openfeature.FloatResolutionDetail{Value: defaultValue, ProviderResolutionDetail: openfeature.ProviderResolutionDetail{ResolutionError: openfeature.NewFlagNotFoundResolutionError(""), Reason: openfeature.ErrorReason}}
	}
	return openfeature.FloatResolutionDetail{Value: p.v.GetFloat64(flag), ProviderResolutionDetail: openfeature.ProviderResolutionDetail{Reason: openfeature.StaticReason}}
}

func (p *ViperFeatureProvider) IntEvaluation(ctx context.Context, flag string, defaultValue int64, evalCtx openfeature.FlattenedContext) openfeature.IntResolutionDetail {
	if !p.v.IsSet(flag) {
		return openfeature.IntResolutionDetail{Value: defaultValue, ProviderResolutionDetail: openfeature.ProviderResolutionDetail{ResolutionError: openfeature.NewFlagNotFoundResolutionError(""), Reason: openfeature.ErrorReason}}
	}
	return openfeature.IntResolutionDetail{Value: p.v.GetInt64(flag), ProviderResolutionDetail: openfeature.ProviderResolutionDetail{Reason: openfeature.StaticReason}}
}

func (p *ViperFeatureProvider) ObjectEvaluation(ctx context.Context, flag string, defaultValue interface{}, evalCtx openfeature.FlattenedContext) openfeature.InterfaceResolutionDetail {
	if !p.v.IsSet(flag) {
		return openfeature.InterfaceResolutionDetail{Value: defaultValue, ProviderResolutionDetail: openfeature.ProviderResolutionDetail{ResolutionError: openfeature.NewFlagNotFoundResolutionError(""), Reason: openfeature.ErrorReason}}
	}
	return openfeature.InterfaceResolutionDetail{Value: p.v.Get(flag), ProviderResolutionDetail: openfeature.ProviderResolutionDetail{Reason: openfeature.StaticReason}}
}
