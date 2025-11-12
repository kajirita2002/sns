package featureflag

import (
	"context"

	"github.com/kajirita2002/sns/go/pkg/log"
	"github.com/kajirita2002/sns/go/pkg/trace"
)

type MultiEvaluator struct {
	cfg        *Config
	evaluators []EvaluatorCloser
	logger     log.Logger
}

func newMultiEvaluator(ctx context.Context, cfg Config, tracer trace.Tracer, logger log.Logger) *MultiEvaluator {
	e := &MultiEvaluator{
		cfg:    &cfg,
		logger: logger.NewChildWithName("featureflag-multi"),
	}

	e.logger.Info(ctx, "Preparing multi feature flagger...", log.Any("config", cfg.FeatureFlagConfig))

	// We initialize the envvar evaluator first to make sure that it has the highest priority.
	if cfg.envVarEnabled {
		e.evaluators = append(e.evaluators, newEnvVarEvaluator(
			ctx,
			defaultEnvNamePrefix,
			e.logger,
		))
	}

	// Bucketeer will be the second priority.
	if cfg.bucketeerEnabled {
		e.evaluators = append(e.evaluators, newBucketeerEvaluator(
			ctx,
			*cfg.Bucketeer,
			tracer,
			e.logger,
		))
	}

	return e
}

func (e *MultiEvaluator) Name() EvaluatorName {
	return EvaluationNameMulti
}

func (e *MultiEvaluator) BoolWithDetails(ctx context.Context, a Actor, f Feature[bool]) Result[bool] {
	var result Result[bool]

	for _, eval := range e.evaluators {
		result = eval.BoolWithDetails(ctx, a, f)
		if result.Reason != ReasonDefault { // TODO: Find a better way to detect if the evaluator could not find the feature flag.
			return result
		}
	}

	return result
}

func (e *MultiEvaluator) Bool(ctx context.Context, a Actor, f Feature[bool]) bool {
	return e.BoolWithDetails(ctx, a, f).VariationValue
}

func (e *MultiEvaluator) StringWithDetails(ctx context.Context, a Actor, f Feature[string]) Result[string] {
	var result Result[string]

	for _, eval := range e.evaluators {
		result = eval.StringWithDetails(ctx, a, f)
		if result.Reason != ReasonDefault { // TODO: Find a better way to detect if the evaluator could not find the feature flag.
			return result
		}
	}

	return result
}

func (e *MultiEvaluator) String(ctx context.Context, a Actor, f Feature[string]) string {
	return e.StringWithDetails(ctx, a, f).VariationValue
}

func (e *MultiEvaluator) Snapshot(ctx context.Context, a Actor, fs FeatureList) Snapshot {
	s := &MultiSnapshot{}
	for _, eval := range e.evaluators {
		s.snapshots = append(s.snapshots, eval.Snapshot(ctx, a, fs))
	}
	return s
}

func (e *MultiEvaluator) Close() {
	for _, eval := range e.evaluators {
		eval.Close()
	}
}

type MultiSnapshot struct {
	snapshots []Snapshot
}

func (s *MultiSnapshot) BoolWithDetails(ctx context.Context, f Feature[bool]) Result[bool] {
	var result Result[bool]
	for _, snapshot := range s.snapshots {
		result = snapshot.BoolWithDetails(ctx, f)
		if result.Reason != ReasonDefault {
			return result
		}
	}
	return result
}

func (s *MultiSnapshot) Bool(ctx context.Context, f Feature[bool]) bool {
	return s.BoolWithDetails(ctx, f).VariationValue
}

func (s *MultiSnapshot) StringWithDetails(ctx context.Context, f Feature[string]) Result[string] {
	var result Result[string]
	for _, snapshot := range s.snapshots {
		result = snapshot.StringWithDetails(ctx, f)
		if result.Reason != ReasonDefault {
			return result
		}
	}
	return result
}

func (s *MultiSnapshot) String(ctx context.Context, f Feature[string]) string {
	return s.StringWithDetails(ctx, f).VariationValue
}

func (s *MultiSnapshot) Values() map[string]interface{} {
	values := make(map[string]interface{})
	for i := len(s.snapshots) - 1; i >= 0; i-- {
		for k, v := range s.snapshots[i].Values() {
			values[k] = v
		}
	}
	return values
}

var _ Evaluator = (*MultiEvaluator)(nil)
