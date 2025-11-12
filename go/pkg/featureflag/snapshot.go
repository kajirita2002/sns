package featureflag

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

// A Snapshot is a copy of the state of all variations for
// a given feature list at a specific point in time.
// All feature flags are evaluated when the snapshot is created.
// Any evaluation of a specific feature will return the same result,
// even if its actual state changes afterward.
type Snapshot interface {
	Bool(ctx context.Context, f Feature[bool]) bool
	BoolWithDetails(ctx context.Context, f Feature[bool]) Result[bool]

	String(ctx context.Context, f Feature[string]) string
	StringWithDetails(ctx context.Context, f Feature[string]) Result[string]

	Values() map[string]any
}

type snapshotContextKey struct{}

var ctxEmptyActor = Actor{ID: "no-snapshot-in-context"} //nolint:gochecknoglobals

func ContextWithSnapshot(ctx context.Context, s Snapshot) context.Context {
	return context.WithValue(ctx, snapshotContextKey{}, s)
}

func SnapshotFromContext(ctx context.Context) Snapshot {
	s, ok := ctx.Value(snapshotContextKey{}).(Snapshot)
	if ok && s != nil {
		return s
	}

	return NewSnapshot(ctxEmptyActor, nil, nil)
}

type snapshot struct {
	actor   Actor
	bools   map[string]Result[bool]
	strings map[string]Result[string]
	all     map[string]any
	tracer  trace.Tracer
}

type SnapshotOption func(*snapshotOptions)

type snapshotOptions struct {
	tracer trace.Tracer
}

func defaultSnapshotOptions() snapshotOptions {
	return snapshotOptions{
		tracer: noop.NewTracerProvider().Tracer("github.com/kajirita2002/sns/go/pkg/featureflag"),
	}
}

// WithTracer sets whether to enable tracing or not. (Default: noop tracer)
func WithTracer(tracer trace.Tracer) SnapshotOption {
	return func(opts *snapshotOptions) {
		opts.tracer = tracer
	}
}

func NewSnapshot(a Actor, bools []Result[bool], strings []Result[string], opts ...SnapshotOption) Snapshot {
	o := defaultSnapshotOptions()
	for _, opt := range opts {
		opt(&o)
	}
	s := snapshot{
		actor:   a,
		bools:   make(map[string]Result[bool], len(bools)),
		strings: make(map[string]Result[string], len(strings)),
		all:     make(map[string]any, len(bools)+len(strings)),
		tracer:  o.tracer,
	}

	for _, r := range bools {
		s.bools[r.FeatureID] = r
		s.all[r.FeatureID] = r.VariationValue
	}
	for _, r := range strings {
		s.strings[r.FeatureID] = r
		s.all[r.FeatureID] = r.VariationValue
	}

	return &s
}

func (s *snapshot) BoolWithDetails(ctx context.Context, f Feature[bool]) Result[bool] {
	_, span := s.tracer.Start(ctx, "Snapshot.BoolWithDetails")
	defer span.End()

	if v, ok := s.bools[f.ID]; ok {
		span.SetAttributes(
			attribute.String("feature_flag.user_id", s.actor.ID),
			semconv.FeatureFlagKey(v.FeatureID),
			semconv.FeatureFlagVariantKey.Bool(v.VariationValue),
		)
		return v
	}

	span.SetAttributes(
		attribute.String("feature_flag.user_id", s.actor.ID),
		semconv.FeatureFlagKey(f.ID),
		semconv.FeatureFlagVariantKey.Bool(f.DefaultValue),
	)
	return Result[bool]{
		FeatureID:         f.ID,
		EvaluatorName:     EvaluationNameLocal,
		Actor:             s.actor,
		VariationValue:    f.DefaultValue,
		Reason:            ReasonDefault,
		ReasonDescription: "missing in snapshot",
	}
}

func (s *snapshot) Bool(ctx context.Context, f Feature[bool]) bool {
	return s.BoolWithDetails(ctx, f).VariationValue
}

func (s *snapshot) StringWithDetails(ctx context.Context, f Feature[string]) Result[string] {
	_, span := s.tracer.Start(ctx, "Snapshot.StringWithDetails")
	defer span.End()

	if v, ok := s.strings[f.ID]; ok {
		span.SetAttributes(
			attribute.String("feature_flag.user_id", s.actor.ID),
			semconv.FeatureFlagKey(v.FeatureID),
			semconv.FeatureFlagVariantKey.String(v.VariationValue),
		)
		return v
	}

	span.SetAttributes(
		attribute.String("feature_flag.user_id", s.actor.ID),
		semconv.FeatureFlagKey(f.ID),
		semconv.FeatureFlagVariantKey.String(f.DefaultValue),
	)
	return Result[string]{
		FeatureID:         f.ID,
		EvaluatorName:     EvaluationNameLocal,
		Actor:             s.actor,
		VariationValue:    f.DefaultValue,
		Reason:            ReasonDefault,
		ReasonDescription: "missing in snapshot",
	}
}

func (s *snapshot) String(ctx context.Context, f Feature[string]) string {
	return s.StringWithDetails(ctx, f).VariationValue
}

func (s *snapshot) Values() map[string]any {
	return s.all
}
