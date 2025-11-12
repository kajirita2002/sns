package validation

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCell(t *testing.T) {
	t.Log("TestCell")

	expr := "message.max_conn_num > 1 && (message.queue_service.type == 'GCP' || exist(message.bar))"
	ast, err := parseExpression(expr)
	require.NoError(t, err)

	showAST(ast)

	out, err := genGoCodeForAST(ast)
	require.NoError(t, err)

	assert.Equal(t, "foo", out)
}
