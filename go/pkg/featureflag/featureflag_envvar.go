package featureflag

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/kajirita2002/sns/go/pkg/log"
)

const defaultEnvNamePrefix = "ABM_FEATURE_FLAG_"

type EnvVarEvaluator struct {
	prefix string
	envs   map[string]string
	logger log.Logger
}

func newEnvVarEvaluator(ctx context.Context, envNamePrefix string, logger log.Logger) *EnvVarEvaluator {
	e := &EnvVarEvaluator{
		prefix: envNamePrefix,
		envs:   parseEnvs(os.Environ(), envNamePrefix),
		logger: logger.NewChildWithName("featureflag-envvar"),
	}
	e.logger.Info(ctx, "Starting feature flag envvar evaluator...")

	return e
}

func parseEnvs(vs []string, prefix string) map[string]string {
	const partCount = 2
	envs := make(map[string]string)

	for _, v := range vs {
		pair := strings.SplitN(v, "=", partCount)
		if len(pair) != partCount {
			continue
		}
		if !strings.HasPrefix(pair[0], prefix) {
			continue
		}
		key := strings.TrimPrefix(pair[0], prefix)
		envs[key] = pair[1]
	}
	return envs
}

func (e *EnvVarEvaluator) Name() EvaluatorName {
	return EvaluationNameEnvVar
}

func (e *EnvVarEvaluator) BoolWithDetails(_ context.Context, a Actor, f Feature[bool]) Result[bool] {
	v, ok := e.envs[f.ID]
	if !ok {
		return Result[bool]{
			FeatureID:         f.ID,
			EvaluatorName:     EvaluationNameEnvVar,
			Actor:             a,
			VariationValue:    f.DefaultValue,
			Reason:            ReasonDefault,
			ReasonDescription: fmt.Sprintf("no ENV for %s%s", e.prefix, f.ID),
		}
	}

	bv, err := strconv.ParseBool(v)
	if err != nil {
		return Result[bool]{
			FeatureID:         f.ID,
			EvaluatorName:     EvaluationNameEnvVar,
			Actor:             a,
			VariationValue:    f.DefaultValue,
			Reason:            ReasonDefault,
			ReasonDescription: fmt.Sprintf("unable to parse bool value for %s%s: %v", e.prefix, f.ID, err),
		}
	}

	return Result[bool]{
		FeatureID:      f.ID,
		EvaluatorName:  EvaluationNameEnvVar,
		Actor:          a,
		VariationValue: bv,
		Reason:         ReasonEnvVar,
	}
}

func (e *EnvVarEvaluator) Bool(ctx context.Context, a Actor, f Feature[bool]) bool {
	return e.BoolWithDetails(ctx, a, f).VariationValue
}

func (e *EnvVarEvaluator) StringWithDetails(_ context.Context, a Actor, f Feature[string]) Result[string] {
	v, ok := e.envs[f.ID]
	if !ok {
		return Result[string]{
			FeatureID:         f.ID,
			EvaluatorName:     EvaluationNameEnvVar,
			Actor:             a,
			VariationValue:    f.DefaultValue,
			Reason:            ReasonDefault,
			ReasonDescription: fmt.Sprintf("no ENV for %s", f.ID), //nolint:perfsprint
		}
	}

	return Result[string]{
		FeatureID:      f.ID,
		EvaluatorName:  EvaluationNameEnvVar,
		Actor:          a,
		VariationValue: v,
		Reason:         ReasonEnvVar,
	}
}

func (e *EnvVarEvaluator) String(ctx context.Context, a Actor, f Feature[string]) string {
	return e.StringWithDetails(ctx, a, f).VariationValue
}

func (e *EnvVarEvaluator) Close() {
}

func (e *EnvVarEvaluator) Snapshot(ctx context.Context, a Actor, fs FeatureList) Snapshot {
	bools := make([]Result[bool], 0, len(fs.BoolFeatures))
	for _, f := range fs.BoolFeatures {
		r := e.BoolWithDetails(ctx, a, f)
		bools = append(bools, r)
	}

	strings := make([]Result[string], 0, len(fs.StringFeatures))
	for _, f := range fs.StringFeatures {
		r := e.StringWithDetails(ctx, a, f)
		strings = append(strings, r)
	}

	return NewSnapshot(a, bools, strings)
}

var _ Evaluator = (*EnvVarEvaluator)(nil)
