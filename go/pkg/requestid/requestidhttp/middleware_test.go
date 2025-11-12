package requestidhttp

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kajirita2002/sns/go/pkg/requestid"
	"github.com/kajirita2002/sns/go/pkg/uid"
)

func TestMiddleware(t *testing.T) {
	t.Parallel()

	fn := func(_ http.ResponseWriter, r *http.Request) {
		assert.NotEmpty(t, requestid.FromContext(r.Context()))
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	md := NewMiddleware(uid.NewGenerator())
	md(http.HandlerFunc(fn)).ServeHTTP(rec, req)
}
