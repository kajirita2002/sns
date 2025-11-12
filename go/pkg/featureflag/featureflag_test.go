package featureflag

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Usage
// var (
// 	EnableFoo = Feature[bool]{ID: "EnableFoo", DefaultValue: false}
// 	EnableBar = Feature[bool]{ID: "EnableBar", DefaultValue: true}
// )

// var (
// 	BarAlgorithmType = Feature[string]{ID: "BarAlgorithmType", DefaultValue: "AI"}
// )

// var AllFeatureList = FeatureList{
// 	BoolFeatures: []Feature[bool]{
// 		EnableFoo,
// 		EnableBar,
// 	},
// 	StringFeatures: []Feature[string]{
// 		BarAlgorithmType,
// 	},
// }

//nolint:paralleltest
func TestUsage(t *testing.T) {
	var (
		EnableFoo = Feature[bool]{ID: "EnableFoo", DefaultValue: false}
		EnableBar = Feature[bool]{ID: "EnableBar", DefaultValue: true}
	)

	BarAlgorithmType := Feature[string]{ID: "BarAlgorithmType", DefaultValue: "AI"}

	AllFeatureList := FeatureList{
		BoolFeatures: []Feature[bool]{
			EnableFoo,
			EnableBar,
		},
		StringFeatures: []Feature[string]{
			BarAlgorithmType,
		},
	}

	assert.NotEmpty(t, AllFeatureList.BoolFeatures)
	assert.NotEmpty(t, AllFeatureList.StringFeatures)

	s := NewSnapshot(NewActor("test"), nil, nil)
	r := s.Bool(context.Background(), EnableBar)
	assert.True(t, r)
}

func TestResult_StringVariationValue_string(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		result   Result[string]
		expected string
	}{
		{
			name: "string value",
			result: Result[string]{
				FeatureID:         "test-feature",
				FeatureVersion:    1,
				EvaluatorName:     EvaluationNameLocal,
				Actor:             NewActor("test-actor"),
				VariationID:       "var-3",
				VariationName:     "algorithm",
				VariationValue:    "AI",
				Reason:            ReasonDefault,
				ReasonDescription: "default value",
			},
			expected: "AI",
		},
		{
			name: "empty string value",
			result: Result[string]{
				FeatureID:         "test-feature",
				FeatureVersion:    1,
				EvaluatorName:     EvaluationNameLocal,
				Actor:             NewActor("test-actor"),
				VariationID:       "var-4",
				VariationName:     "empty",
				VariationValue:    "",
				Reason:            ReasonDefault,
				ReasonDescription: "default value",
			},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := tt.result.StringVariationValue()
			require.Equal(t, tt.expected, got)
		})
	}
}

func TestResult_StringVariationValue_bool(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		result   Result[bool]
		expected string
	}{
		{
			name: "bool true value",
			result: Result[bool]{
				FeatureID:         "test-feature",
				FeatureVersion:    1,
				EvaluatorName:     EvaluationNameLocal,
				Actor:             NewActor("test-actor"),
				VariationID:       "var-1",
				VariationName:     "enabled",
				VariationValue:    true,
				Reason:            ReasonDefault,
				ReasonDescription: "default value",
			},
			expected: "true",
		},
		{
			name: "bool false value",
			result: Result[bool]{
				FeatureID:         "test-feature",
				FeatureVersion:    1,
				EvaluatorName:     EvaluationNameLocal,
				Actor:             NewActor("test-actor"),
				VariationID:       "var-2",
				VariationName:     "disabled",
				VariationValue:    false,
				Reason:            ReasonDefault,
				ReasonDescription: "default value",
			},
			expected: "false",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := tt.result.StringVariationValue()
			require.Equal(t, tt.expected, got)
		})
	}
}
