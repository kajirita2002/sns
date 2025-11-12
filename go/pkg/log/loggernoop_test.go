package log

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNoopLogger_Panic(t *testing.T) {
	t.Parallel()

	defer func() {
		if r := recover(); r == nil {
			assert.Fail(t, "panic expected")
		}
	}()

	logger := NewNoopLogger()
	logger.Panic(context.Background(), "")
}
