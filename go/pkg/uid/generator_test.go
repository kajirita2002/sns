package uid

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerator(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		name string
		fn   func(t *testing.T, g Generator)
	}{
		{
			name: "UUIDV4 generates unique valid UUIDs",
			fn: func(t *testing.T, g Generator) {
				t.Helper()
				// Test regular generation.
				uuid, err := g.UUIDV4()
				require.NoError(t, err)
				assert.NotEmpty(t, uuid)
				assert.Len(t, uuid.String(), 36)

				// Test multiple generations produce different values.
				uuid2, err := g.UUIDV4()
				require.NoError(t, err)
				assert.NotEqual(t, uuid, uuid2)
			},
		},
		{
			name: "UUIDV5 generates deterministic UUIDs",
			fn: func(t *testing.T, g Generator) {
				t.Helper()
				namespace, err := g.UUIDV4()
				require.NoError(t, err)

				// Test that same input produces same output.
				data := []byte("test-data")
				uuid1 := g.UUIDV5(namespace, data)
				uuid2 := g.UUIDV5(namespace, data)
				assert.Equal(t, uuid1, uuid2)

				// Test different data produces different UUID.
				differentData := []byte("different-data")
				uuid3 := g.UUIDV5(namespace, differentData)
				assert.NotEqual(t, uuid1, uuid3)
			},
		},
		{
			name: "UUIDV7 generates unique valid UUIDs",
			fn: func(t *testing.T, g Generator) {
				t.Helper()
				// Test regular generation.
				uuid, err := g.UUIDV7()
				require.NoError(t, err)
				assert.NotEmpty(t, uuid)
				assert.Len(t, uuid.String(), 36)

				// Test multiple generations produce different values.
				uuid2, err := g.UUIDV7()
				require.NoError(t, err)
				assert.NotEqual(t, uuid, uuid2)
			},
		},
		{
			name: "MustUUIDV4 generates valid UUID",
			fn: func(t *testing.T, g Generator) {
				t.Helper()
				uuid := g.MustUUIDV4()
				assert.NotEmpty(t, uuid)
				assert.Len(t, uuid.String(), 36)
			},
		},
		{
			name: "MustUUIDV7 generates valid UUID",
			fn: func(t *testing.T, g Generator) {
				t.Helper()
				uuid := g.MustUUIDV7()
				assert.NotEmpty(t, uuid)
				assert.Len(t, uuid.String(), 36)
			},
		},
		{
			name: "ShortUUID generates unique strings",
			fn: func(t *testing.T, g Generator) {
				t.Helper()
				// Test regular generation.
				short := g.ShortUUID()
				assert.NotEmpty(t, short)

				// Test multiple generations produce different values.
				short2 := g.ShortUUID()
				assert.NotEqual(t, short, short2)
			},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := NewGenerator()
			tc.fn(t, g)
		})
	}
}
