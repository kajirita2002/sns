package featureflag

import (
	"context"
)

type FakeEvaluator struct {
	bools   map[string]bool
	strings map[string]string
}

type FakeOption func(*FakeEvaluator)

func WithFakeBools(bools map[string]bool) FakeOption {
	return func(e *FakeEvaluator) {
		e.bools = bools
	}
}

func WithFakeStrings(strings map[string]string) FakeOption {
	return func(e *FakeEvaluator) {
		e.strings = strings
	}
}

func NewFakeEvaluator(opts ...FakeOption) *FakeEvaluator {
	e := &FakeEvaluator{
		bools:   make(map[string]bool),
		strings: make(map[string]string),
	}

	for _, opt := range opts {
		opt(e)
	}

	return e
}

func (e *FakeEvaluator) Close() {
}

func (e *FakeEvaluator) Name() EvaluatorName {
	return EvaluationNameFake
}

func (e *FakeEvaluator) BoolWithDetails(_ context.Context, a Actor, f Feature[bool]) Result[bool] {
	v, ok := e.bools[f.ID]
	if !ok {
		v = f.DefaultValue
	}

	return Result[bool]{
		FeatureID:      f.ID,
		FeatureVersion: 0,
		EvaluatorName:  EvaluationNameFake,
		Actor:          a,
		VariationValue: v,
		Reason:         ReasonDefault,
	}
}

func (e *FakeEvaluator) Bool(ctx context.Context, a Actor, f Feature[bool]) bool {
	return e.BoolWithDetails(ctx, a, f).VariationValue
}

func (e *FakeEvaluator) StringWithDetails(_ context.Context, a Actor, f Feature[string]) Result[string] {
	v, ok := e.strings[f.ID]
	if !ok {
		v = f.DefaultValue
	}

	return Result[string]{
		FeatureID:      f.ID,
		FeatureVersion: 0,
		EvaluatorName:  EvaluationNameFake,
		Actor:          a,
		VariationValue: v,
		Reason:         ReasonDefault,
	}
}

func (e *FakeEvaluator) String(ctx context.Context, a Actor, f Feature[string]) string {
	return e.StringWithDetails(ctx, a, f).VariationValue
}

func (e *FakeEvaluator) Snapshot(_ context.Context, a Actor, _ FeatureList) Snapshot {
	return NewSnapshot(a, nil, nil)
}

var _ Evaluator = (*FakeEvaluator)(nil)
