package featureflag

import (
	"context"
)

type NoopEvaluator struct{}

func NewNoopEvaluator() *NoopEvaluator {
	return &NoopEvaluator{}
}

func (e *NoopEvaluator) Close() {
}

func (e *NoopEvaluator) Name() EvaluatorName {
	return EvaluationNameNoop
}

func (e *NoopEvaluator) BoolWithDetails(_ context.Context, a Actor, f Feature[bool]) Result[bool] {
	return Result[bool]{
		FeatureID:      f.ID,
		FeatureVersion: 0,
		EvaluatorName:  EvaluationNameNoop,
		Actor:          a,
		VariationValue: f.DefaultValue,
		Reason:         ReasonDefault,
	}
}

func (e *NoopEvaluator) Bool(ctx context.Context, a Actor, f Feature[bool]) bool {
	return e.BoolWithDetails(ctx, a, f).VariationValue
}

func (e *NoopEvaluator) StringWithDetails(_ context.Context, a Actor, f Feature[string]) Result[string] {
	return Result[string]{
		FeatureID:      f.ID,
		FeatureVersion: 0,
		EvaluatorName:  EvaluationNameNoop,
		Actor:          a,
		VariationValue: f.DefaultValue,
		Reason:         ReasonDefault,
	}
}

func (e *NoopEvaluator) String(ctx context.Context, a Actor, f Feature[string]) string {
	return e.StringWithDetails(ctx, a, f).VariationValue
}

func (e *NoopEvaluator) Snapshot(_ context.Context, a Actor, _ FeatureList) Snapshot {
	return NewSnapshot(a, nil, nil)
}

var _ Evaluator = (*NoopEvaluator)(nil)
