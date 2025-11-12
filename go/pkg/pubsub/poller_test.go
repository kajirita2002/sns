package pubsub

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestWithMaxExtension(t *testing.T) {
	t.Parallel()
	tests := []struct {
		value time.Duration
		in    *pollOptions
		out   *pollOptions
	}{
		{
			value: 1,
			in:    &pollOptions{},
			out:   &pollOptions{maxExtension: 1},
		},
		{
			value: 2,
			in:    &pollOptions{maxOutstandingMessages: 1},
			out:   &pollOptions{maxOutstandingMessages: 1, maxExtension: 2},
		},
	}
	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			t.Parallel()
			WithMaxExtension(tt.value)(tt.in)
			assert.Equal(t, tt.out, tt.in)
		})
	}
}

func TestWithMaxOutstandingMessages(t *testing.T) {
	t.Parallel()
	tests := []struct {
		value int
		in    *pollOptions
		out   *pollOptions
	}{
		{
			value: 1,
			in:    &pollOptions{},
			out:   &pollOptions{maxOutstandingMessages: 1},
		},
		{
			value: 2,
			in:    &pollOptions{maxExtension: 1},
			out:   &pollOptions{maxExtension: 1, maxOutstandingMessages: 2},
		},
	}
	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			t.Parallel()
			WithMaxOutstandingMessages(tt.value)(tt.in)
			assert.Equal(t, tt.out, tt.in)
		})
	}
}

func TestWithSynchronous(t *testing.T) {
	t.Parallel()
	tests := []struct {
		value bool
		in    *pollOptions
		out   *pollOptions
	}{
		{
			value: true,
			in:    &pollOptions{},
			out:   &pollOptions{synchronous: true},
		},
		{
			value: false,
			in:    &pollOptions{},
			out:   &pollOptions{synchronous: false},
		},
	}
	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			t.Parallel()
			if tt.value {
				WithSynchronous()(tt.in)
			}
			assert.Equal(t, tt.out, tt.in)
		})
	}
}

func TestWithNumGoroutines(t *testing.T) {
	t.Parallel()
	tests := []struct {
		value int
		in    *pollOptions
		out   *pollOptions
	}{
		{
			value: 1,
			in:    &pollOptions{},
			out:   &pollOptions{numGoroutines: 1},
		},
		{
			value: 2,
			in:    &pollOptions{},
			out:   &pollOptions{numGoroutines: 2},
		},
	}
	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			t.Parallel()
			WithNumGoroutines(tt.value)(tt.in)
			assert.Equal(t, tt.out, tt.in)
		})
	}
}
