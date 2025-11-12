package featureflag

import (
	"context"
	"strconv"
)

type EvaluatorName string

const (
	EvaluationNameEnvVar    EvaluatorName = "ENV_VAR"
	EvaluationNameBucketeer EvaluatorName = "BUCKETEER"
	EvaluationNameMulti     EvaluatorName = "MULTI"
	EvaluationNameLocal     EvaluatorName = "LOCAL"
	EvaluationNameNoop      EvaluatorName = "NOOP"
	EvaluationNameFake      EvaluatorName = "FAKE"
)

type Evaluator interface {
	Name() EvaluatorName

	// Evaluate the given feature and return evaluation result as bool.
	Bool(ctx context.Context, a Actor, f Feature[bool]) bool
	// Evaluate the given feature and return evaluation result in details.
	BoolWithDetails(ctx context.Context, a Actor, f Feature[bool]) Result[bool]

	// Evaluate the given feature and return evaluation result as string.
	String(ctx context.Context, a Actor, f Feature[string]) string
	// Evaluate the given feature and return evaluation result in details.
	StringWithDetails(ctx context.Context, a Actor, f Feature[string]) Result[string]

	// Captures and returns a snapshot of the feature list at the time this method is called.
	Snapshot(ctx context.Context, a Actor, fs FeatureList) Snapshot
}

type EvaluatorCloser interface {
	Evaluator
	Close()
}

// Feature.

type Feature[T Value] struct {
	ID           string
	DefaultValue T
}

type FeatureList struct {
	BoolFeatures   []Feature[bool]
	StringFeatures []Feature[string]
}

// Evaluation Result.

type Result[T Value] struct {
	FeatureID      string
	FeatureVersion int32
	EvaluatorName  EvaluatorName
	Actor          Actor

	VariationID       string
	VariationName     string
	VariationValue    T
	Reason            Reason
	ReasonDescription string
}

func (r Result[T]) StringVariationValue() string {
	switch v := any(r.VariationValue).(type) {
	case string:
		return v
	case bool:
		return strconv.FormatBool(v)
	default:
		return ""
	}
}

// Supported value types.
type Value interface {
	bool | string
}

// Evaluation Reason.
type Reason string

const (
	ReasonTarget       Reason = "TARGET"
	ReasonRule         Reason = "RULE"
	ReasonClient       Reason = "CLIENT"
	ReasonOffVariation Reason = "OFF_VARIATION"
	ReasonPrerequisite Reason = "PREREQUISITE"
	ReasonDefault      Reason = "DEFAULT"
	ReasonEnvVar       Reason = "ENV_VAR"
)

// The Actor represents the entity used to evaluate the feature.
// An Actor can be a specific user, machine, or server instance.
// Each Actor must have an ID and an optional list of labels.
type Actor struct {
	ID       string
	Metadata map[string]string
}

func NewActor(id string) Actor {
	return Actor{ID: id}
}

func NewActorWithMetadata(id string, md map[string]string) Actor {
	return Actor{
		ID:       id,
		Metadata: md,
	}
}
