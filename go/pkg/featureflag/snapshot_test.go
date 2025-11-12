package featureflag

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewSnapshot(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		name           string
		boolFeatures   []Result[bool]
		stringFeatures []Result[string]
		wantBools      map[Feature[bool]]bool
		wantStrings    map[Feature[string]]string
		wantValues     map[string]any
	}{
		{
			name: "empty",
			wantBools: map[Feature[bool]]bool{
				{ID: "non-exist"}: false,
				{ID: "non-exsit-with-default", DefaultValue: true}: true,
			},
			wantStrings: map[Feature[string]]string{
				{ID: "non-exist"}: "",
				{ID: "non-exsit-with-default", DefaultValue: "foo"}: "foo",
			},
			wantValues: map[string]any{},
		},
		{
			name: "has both kinds",
			boolFeatures: []Result[bool]{
				{
					FeatureID:      "b-foo",
					VariationValue: true,
				},
				{
					FeatureID:      "b-bar",
					VariationValue: false,
				},
			},
			stringFeatures: []Result[string]{
				{
					FeatureID:      "s-foo",
					VariationValue: "foo-value",
				},
				{
					FeatureID:      "s-bar",
					VariationValue: "bar-value",
				},
			},
			wantBools: map[Feature[bool]]bool{
				{ID: "b-foo"}:     true,
				{ID: "b-bar"}:     false,
				{ID: "non-exist"}: false,
				{ID: "non-exsit-with-default", DefaultValue: true}: true,
			},
			wantStrings: map[Feature[string]]string{
				{ID: "s-foo"}: "foo-value",
				{ID: "s-bar"}: "bar-value",
				{ID: "non-exsit-with-default", DefaultValue: "foo"}: "foo",
				{ID: "non-exist"}: "",
				{ID: "non-exsit-with-default", DefaultValue: "foo"}: "foo",
			},
			wantValues: map[string]any{
				"b-foo": true,
				"b-bar": false,
				"s-foo": "foo-value",
				"s-bar": "bar-value",
			},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := NewActor("test")

			ss := NewSnapshot(a, tc.boolFeatures, tc.stringFeatures)
			for f, v := range tc.wantBools {
				got := ss.Bool(context.Background(), f)
				assert.Equal(t, v, got, f.ID)
			}
			for f, v := range tc.wantStrings {
				got := ss.String(context.Background(), f)
				assert.Equal(t, v, got, f.ID)
			}
			values := ss.Values()
			assert.Equal(t, tc.wantValues, values, "values")
		})
	}
}

func TestSnapshotWithContext(t *testing.T) {
	t.Parallel()

	// Empty snapshot due to missing from context.
	{
		ctx := context.Background()
		ss := SnapshotFromContext(ctx)
		require.NotNil(t, ss)
		assert.True(t, ss.Bool(context.Background(), Feature[bool]{ID: "foo", DefaultValue: true}))
		assert.Empty(t, ss.Values())
	}

	// Has a snapshot in context.
	{
		a := NewActor("test")
		ss := NewSnapshot(a,
			[]Result[bool]{
				{FeatureID: "b-foo", VariationValue: true},
				{FeatureID: "b-bar", VariationValue: false},
			},
			nil,
		)
		ctx := ContextWithSnapshot(context.Background(), ss)
		extractedCtx := SnapshotFromContext(ctx)
		require.NotNil(t, extractedCtx)
		assert.Equal(t, extractedCtx, ss)
	}
}
