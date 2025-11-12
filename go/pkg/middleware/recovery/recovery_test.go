package recovery

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/kajirita2002/sns/go/pkg/log"
	mock_report "github.com/kajirita2002/sns/go/pkg/report/mock"
)

func TestHandler(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	reporter := mock_report.NewMockReporter(ctrl)
	reporter.EXPECT().Report(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
	type testResult struct {
		Result string `json:"result"`
	}
	dummyHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := strconv.ParseBool(r.URL.Query().Get("panic"))

		if b {
			panic("panic error")
		}

		marshal, err := json.Marshal(&testResult{Result: "ok"})
		assert.NoError(t, err)
		w.WriteHeader(http.StatusOK)
		w.Header().Set("Content-Type", "application/json")
		w.Write(marshal)
	})
	type args struct {
		method string
		path   string
	}
	type want struct {
		statusCode    int
		contentType   string
		body          string
		contentLength string
	}
	tests := []struct {
		name  string
		args  args
		want  want
		setup func(*http.Request)
	}{
		{
			name: "Should returns 200, with no query",
			args: args{
				method: http.MethodGet,
				path:   "/",
			},
			want: want{
				statusCode:  http.StatusOK,
				contentType: "application/json",
				body:        `{"result":"ok"}`,
			},
			setup: func(_ *http.Request) {
				// no operation
			},
		},
		{
			name: "Should returns 500, with query and json",
			args: args{
				method: http.MethodPost,
				path:   "/?panic=true",
			},
			want: want{
				statusCode:    http.StatusInternalServerError,
				contentType:   "",
				body:          "",
				contentLength: "",
			},
			setup: func(_ *http.Request) {
				// no operation
			},
		},
		{
			name: "Should returns 500, with query and protobuf",
			args: args{
				method: http.MethodPost,
				path:   "/?panic=true",
			},
			want: want{
				statusCode:    http.StatusInternalServerError,
				contentType:   "",
				body:          "",
				contentLength: "",
			},
			setup: func(request *http.Request) {
				request.Header.Set("Accept", "application/protobuf")
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(tt.args.method, tt.args.path, http.NoBody)
			tt.setup(req)
			rec := httptest.NewRecorder()
			handler := NewMiddleware(reporter, log.NewNoopLogger())
			handler.Handler(dummyHandler).ServeHTTP(rec, req)
			assert.Equal(t, tt.want.contentType, rec.Header().Get("Content-Type"))
			assert.Equal(t, tt.want.statusCode, rec.Code)
			assert.Equal(t, tt.want.body, rec.Body.String())
			assert.Equal(t, tt.want.contentLength, rec.Header().Get("Content-Length"))
		})
	}
}
