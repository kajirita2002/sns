package v2_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/mock/gomock"

	"github.com/kajirita2002/sns/go/pkg/jwt"
	avro "github.com/kajirita2002/sns/go/pkg/log-schema/v2/accesslog"
	"github.com/kajirita2002/sns/go/pkg/middleware/accesslog"
	mock_accesslog "github.com/kajirita2002/sns/go/pkg/middleware/accesslog/mock"
	v2 "github.com/kajirita2002/sns/go/pkg/middleware/accesslog/v2"
)

func TestAccessLog_Handler(t *testing.T) {
	t.Parallel()

	dummyHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Hello World")
	})

	const traceID = "cb9b2f06671587ac2664a599ed92c019"
	tID, err := trace.TraceIDFromHex(traceID)
	require.NoError(t, err)
	spanContext := trace.NewSpanContext(trace.SpanContextConfig{TraceID: tID})

	tests := []struct {
		name            string
		middleware      func(http.Handler) http.Handler
		accesslog       func(*mock_accesslog.MockWriter, *mock_accesslog.MockRoutePatterner) *v2.AccessLog
		injector        func(*mock_accesslog.MockWriter, *mock_accesslog.MockRoutePatterner)
		hasShadowHeader bool
	}{
		{
			name:       "should write some fields to a log",
			middleware: func(h http.Handler) http.Handler { return h },
			accesslog: func(mw *mock_accesslog.MockWriter, mr *mock_accesslog.MockRoutePatterner) *v2.AccessLog {
				return v2.NewAccessLog(mw, mr, 1)
			},
			injector: func(mw *mock_accesslog.MockWriter, mr *mock_accesslog.MockRoutePatterner) {
				gomock.InOrder(
					mr.EXPECT().Pattern(gomock.Any()).Return("/v1/users/:userId/profile"),
					mw.EXPECT().Write(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, entry *v2.AvroAccessLog) error {
						assert.Equal(t, &avro.UnionNullString{String: "130.221.1.28", UnionType: avro.UnionNullStringTypeEnumString}, entry.Ip)
						assert.Equal(t, &avro.UnionNullString{String: "POST", UnionType: avro.UnionNullStringTypeEnumString}, entry.Method)
						assert.Equal(t, &avro.UnionNullString{String: "/v1/users/user001/profile", UnionType: avro.UnionNullStringTypeEnumString}, entry.Path)
						assert.Equal(t, &avro.UnionNullString{String: "bar=baz", UnionType: avro.UnionNullStringTypeEnumString}, entry.Query)
						assert.Equal(t, &avro.UnionNullString{String: "/v1/users/:userId/profile", UnionType: avro.UnionNullStringTypeEnumString}, entry.Route)
						assert.Equal(t, &avro.UnionNullString{String: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/110.0.0.0 Safari/537.36", UnionType: avro.UnionNullStringTypeEnumString}, entry.Agent)
						assert.Equal(t, &avro.UnionNullInt{Int: int32(11), UnionType: avro.UnionNullIntTypeEnumInt}, entry.Size)
						assert.Equal(t, &avro.UnionNullInt{Int: int32(5), UnionType: avro.UnionNullIntTypeEnumInt}, entry.BodySize)
						assert.Equal(t, &avro.UnionNullInt{Int: int32(200), UnionType: avro.UnionNullIntTypeEnumInt}, entry.Status)
						assert.Equal(t, (*avro.UnionNullString)(nil), entry.UserId)
						assert.Equal(t, (*avro.UnionNullString)(nil), entry.DeviceId)
						assert.Equal(t, &avro.UnionNullString{String: "130.221.1.28,35.201.125.39", UnionType: avro.UnionNullStringTypeEnumString}, entry.Xff)
						assert.Equal(t, (*avro.UnionNullString)(nil), entry.RequestId)
						assert.Equal(t, &avro.UnionNullString{String: "application/json", UnionType: avro.UnionNullStringTypeEnumString}, entry.Accept)
						assert.Equal(t, &avro.UnionNullString{String: "gzip, deflate, br", UnionType: avro.UnionNullStringTypeEnumString}, entry.AcceptEncoding)
						assert.Equal(t, &avro.UnionNullString{String: "gzip", UnionType: avro.UnionNullStringTypeEnumString}, entry.ContentEncoding)
						return nil
					}),
				)
			},
		},
		{
			name: "should write userId, deviceId to a log if they are set in context",
			middleware: func(h http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					ctx := jwt.WithUser(r.Context(), jwt.Claims{
						UserID:   "user001",
						DeviceID: "device001",
					})
					h.ServeHTTP(w, r.WithContext(ctx))
				})
			},
			accesslog: func(mw *mock_accesslog.MockWriter, mr *mock_accesslog.MockRoutePatterner) *v2.AccessLog {
				return v2.NewAccessLog(mw, mr, 1)
			},
			injector: func(mw *mock_accesslog.MockWriter, mr *mock_accesslog.MockRoutePatterner) {
				gomock.InOrder(
					mr.EXPECT().Pattern(gomock.Any()).Return("/v1/users/:userId/profile"),
					mw.EXPECT().Write(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, entry *v2.AvroAccessLog) error {
						assert.Equal(t, &avro.UnionNullString{String: "130.221.1.28", UnionType: avro.UnionNullStringTypeEnumString}, entry.Ip)
						assert.Equal(t, &avro.UnionNullString{String: "POST", UnionType: avro.UnionNullStringTypeEnumString}, entry.Method)
						assert.Equal(t, &avro.UnionNullString{String: "/v1/users/user001/profile", UnionType: avro.UnionNullStringTypeEnumString}, entry.Path)
						assert.Equal(t, &avro.UnionNullString{String: "bar=baz", UnionType: avro.UnionNullStringTypeEnumString}, entry.Query)
						assert.Equal(t, &avro.UnionNullString{String: "/v1/users/:userId/profile", UnionType: avro.UnionNullStringTypeEnumString}, entry.Route)
						assert.Equal(t, &avro.UnionNullString{String: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/110.0.0.0 Safari/537.36", UnionType: avro.UnionNullStringTypeEnumString}, entry.Agent)
						assert.Equal(t, &avro.UnionNullInt{Int: int32(11), UnionType: avro.UnionNullIntTypeEnumInt}, entry.Size)
						assert.Equal(t, &avro.UnionNullInt{Int: int32(5), UnionType: avro.UnionNullIntTypeEnumInt}, entry.BodySize)
						assert.Equal(t, &avro.UnionNullInt{Int: int32(200), UnionType: avro.UnionNullIntTypeEnumInt}, entry.Status)
						assert.Equal(t, &avro.UnionNullString{String: "user001", UnionType: avro.UnionNullStringTypeEnumString}, entry.UserId)
						assert.Equal(t, &avro.UnionNullString{String: "device001", UnionType: avro.UnionNullStringTypeEnumString}, entry.DeviceId)
						assert.Equal(t, &avro.UnionNullString{String: "130.221.1.28,35.201.125.39", UnionType: avro.UnionNullStringTypeEnumString}, entry.Xff)
						assert.Equal(t, (*avro.UnionNullString)(nil), entry.RequestId)
						assert.Equal(t, &avro.UnionNullString{String: "application/json", UnionType: avro.UnionNullStringTypeEnumString}, entry.Accept)
						assert.Equal(t, &avro.UnionNullString{String: "gzip, deflate, br", UnionType: avro.UnionNullStringTypeEnumString}, entry.AcceptEncoding)
						assert.Equal(t, &avro.UnionNullString{String: "gzip", UnionType: avro.UnionNullStringTypeEnumString}, entry.ContentEncoding)
						return nil
					}),
				)
			},
		},
		{
			name: "should write requestId to a log if trace context is set in context",
			middleware: func(h http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					ctx := trace.ContextWithSpanContext(r.Context(), spanContext)
					h.ServeHTTP(w, r.WithContext(ctx))
				})
			},
			accesslog: func(mw *mock_accesslog.MockWriter, mr *mock_accesslog.MockRoutePatterner) *v2.AccessLog {
				return v2.NewAccessLog(mw, mr, 1)
			},
			injector: func(mw *mock_accesslog.MockWriter, mr *mock_accesslog.MockRoutePatterner) {
				gomock.InOrder(
					mr.EXPECT().Pattern(gomock.Any()).Return("/v1/users/:userId/profile"),
					mw.EXPECT().Write(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, entry *v2.AvroAccessLog) error {
						assert.Equal(t, &avro.UnionNullString{String: "130.221.1.28", UnionType: avro.UnionNullStringTypeEnumString}, entry.Ip)
						assert.Equal(t, &avro.UnionNullString{String: "POST", UnionType: avro.UnionNullStringTypeEnumString}, entry.Method)
						assert.Equal(t, &avro.UnionNullString{String: "/v1/users/user001/profile", UnionType: avro.UnionNullStringTypeEnumString}, entry.Path)
						assert.Equal(t, &avro.UnionNullString{String: "bar=baz", UnionType: avro.UnionNullStringTypeEnumString}, entry.Query)
						assert.Equal(t, &avro.UnionNullString{String: "/v1/users/:userId/profile", UnionType: avro.UnionNullStringTypeEnumString}, entry.Route)
						assert.Equal(t, &avro.UnionNullString{String: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/110.0.0.0 Safari/537.36", UnionType: avro.UnionNullStringTypeEnumString}, entry.Agent)
						assert.Equal(t, &avro.UnionNullInt{Int: int32(11), UnionType: avro.UnionNullIntTypeEnumInt}, entry.Size)
						assert.Equal(t, &avro.UnionNullInt{Int: int32(5), UnionType: avro.UnionNullIntTypeEnumInt}, entry.BodySize)
						assert.Equal(t, &avro.UnionNullInt{Int: int32(200), UnionType: avro.UnionNullIntTypeEnumInt}, entry.Status)
						assert.Equal(t, (*avro.UnionNullString)(nil), entry.UserId)
						assert.Equal(t, (*avro.UnionNullString)(nil), entry.DeviceId)
						assert.Equal(t, &avro.UnionNullString{String: "130.221.1.28,35.201.125.39", UnionType: avro.UnionNullStringTypeEnumString}, entry.Xff)
						assert.Equal(t, &avro.UnionNullString{String: traceID, UnionType: avro.UnionNullStringTypeEnumString}, entry.RequestId)
						assert.Equal(t, &avro.UnionNullString{String: "application/json", UnionType: avro.UnionNullStringTypeEnumString}, entry.Accept)
						assert.Equal(t, &avro.UnionNullString{String: "gzip, deflate, br", UnionType: avro.UnionNullStringTypeEnumString}, entry.AcceptEncoding)
						assert.Equal(t, &avro.UnionNullString{String: "gzip", UnionType: avro.UnionNullStringTypeEnumString}, entry.ContentEncoding)
						return nil
					}),
				)
			},
		},
		{
			name:       "should write an additional fields to a log using a custom schema if the hook option is set",
			middleware: func(h http.Handler) http.Handler { return h },
			accesslog: func(mw *mock_accesslog.MockWriter, mr *mock_accesslog.MockRoutePatterner) *v2.AccessLog {
				hook := func(_ context.Context, l *v2.AvroAccessLog) accesslog.AvroAccessLogSchema {
					custom := v2.NewCustomAccessLog(l)
					custom.AdditionalField = &avro.UnionNullString{
						String:    "custom",
						UnionType: avro.UnionNullStringTypeEnumString,
					}
					return custom
				}
				return v2.NewAccessLog(mw, mr, 1, v2.WithHook(hook))
			},
			injector: func(mw *mock_accesslog.MockWriter, mr *mock_accesslog.MockRoutePatterner) {
				gomock.InOrder(
					mr.EXPECT().Pattern(gomock.Any()).Return("/v1/users/:userId/profile"),
					mw.EXPECT().Write(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, entry *v2.CustomAccessLog) error {
						assert.Equal(t, &avro.UnionNullString{String: "130.221.1.28", UnionType: avro.UnionNullStringTypeEnumString}, entry.Ip)
						assert.Equal(t, &avro.UnionNullString{String: "POST", UnionType: avro.UnionNullStringTypeEnumString}, entry.Method)
						assert.Equal(t, &avro.UnionNullString{String: "/v1/users/user001/profile", UnionType: avro.UnionNullStringTypeEnumString}, entry.Path)
						assert.Equal(t, &avro.UnionNullString{String: "bar=baz", UnionType: avro.UnionNullStringTypeEnumString}, entry.Query)
						assert.Equal(t, &avro.UnionNullString{String: "/v1/users/:userId/profile", UnionType: avro.UnionNullStringTypeEnumString}, entry.Route)
						assert.Equal(t, &avro.UnionNullString{String: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/110.0.0.0 Safari/537.36", UnionType: avro.UnionNullStringTypeEnumString}, entry.Agent)
						assert.Equal(t, &avro.UnionNullInt{Int: int32(11), UnionType: avro.UnionNullIntTypeEnumInt}, entry.Size)
						assert.Equal(t, &avro.UnionNullInt{Int: int32(5), UnionType: avro.UnionNullIntTypeEnumInt}, entry.BodySize)
						assert.Equal(t, &avro.UnionNullInt{Int: int32(200), UnionType: avro.UnionNullIntTypeEnumInt}, entry.Status)
						assert.Equal(t, (*avro.UnionNullString)(nil), entry.UserId)
						assert.Equal(t, (*avro.UnionNullString)(nil), entry.DeviceId)
						assert.Equal(t, &avro.UnionNullString{String: "130.221.1.28,35.201.125.39", UnionType: avro.UnionNullStringTypeEnumString}, entry.Xff)
						assert.Equal(t, (*avro.UnionNullString)(nil), entry.RequestId)
						assert.Equal(t, &avro.UnionNullString{String: "application/json", UnionType: avro.UnionNullStringTypeEnumString}, entry.Accept)
						assert.Equal(t, &avro.UnionNullString{String: "gzip, deflate, br", UnionType: avro.UnionNullStringTypeEnumString}, entry.AcceptEncoding)
						assert.Equal(t, &avro.UnionNullString{String: "gzip", UnionType: avro.UnionNullStringTypeEnumString}, entry.ContentEncoding)
						assert.Equal(t, &avro.UnionNullString{String: "custom", UnionType: avro.UnionNullStringTypeEnumString}, entry.AdditionalField)
						return nil
					}),
				)
			},
		},
		{
			name:       "should write id to a log using a custom id generator if the id generator option is set",
			middleware: func(h http.Handler) http.Handler { return h },
			accesslog: func(mw *mock_accesslog.MockWriter, mr *mock_accesslog.MockRoutePatterner) *v2.AccessLog {
				idGenerator := func(context.Context) string { return "xxx" }
				return v2.NewAccessLog(mw, mr, 1, v2.WithIDGenerator(idGenerator))
			},
			injector: func(mw *mock_accesslog.MockWriter, mr *mock_accesslog.MockRoutePatterner) {
				gomock.InOrder(
					mr.EXPECT().Pattern(gomock.Any()).Return("/v1/users/:userId/profile"),
					mw.EXPECT().Write(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, entry *v2.AvroAccessLog) error {
						assert.Equal(t, &avro.UnionNullString{String: "xxx", UnionType: avro.UnionNullStringTypeEnumString}, entry.Id)
						assert.Equal(t, &avro.UnionNullString{String: "130.221.1.28", UnionType: avro.UnionNullStringTypeEnumString}, entry.Ip)
						assert.Equal(t, &avro.UnionNullString{String: "POST", UnionType: avro.UnionNullStringTypeEnumString}, entry.Method)
						assert.Equal(t, &avro.UnionNullString{String: "/v1/users/user001/profile", UnionType: avro.UnionNullStringTypeEnumString}, entry.Path)
						assert.Equal(t, &avro.UnionNullString{String: "bar=baz", UnionType: avro.UnionNullStringTypeEnumString}, entry.Query)
						assert.Equal(t, &avro.UnionNullString{String: "/v1/users/:userId/profile", UnionType: avro.UnionNullStringTypeEnumString}, entry.Route)
						assert.Equal(t, &avro.UnionNullString{String: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/110.0.0.0 Safari/537.36", UnionType: avro.UnionNullStringTypeEnumString}, entry.Agent)
						assert.Equal(t, &avro.UnionNullInt{Int: int32(11), UnionType: avro.UnionNullIntTypeEnumInt}, entry.Size)
						assert.Equal(t, &avro.UnionNullInt{Int: int32(5), UnionType: avro.UnionNullIntTypeEnumInt}, entry.BodySize)
						assert.Equal(t, &avro.UnionNullInt{Int: int32(200), UnionType: avro.UnionNullIntTypeEnumInt}, entry.Status)
						assert.Equal(t, (*avro.UnionNullString)(nil), entry.UserId)
						assert.Equal(t, (*avro.UnionNullString)(nil), entry.DeviceId)
						assert.Equal(t, &avro.UnionNullString{String: "130.221.1.28,35.201.125.39", UnionType: avro.UnionNullStringTypeEnumString}, entry.Xff)
						assert.Equal(t, (*avro.UnionNullString)(nil), entry.RequestId)
						assert.Equal(t, &avro.UnionNullString{String: "application/json", UnionType: avro.UnionNullStringTypeEnumString}, entry.Accept)
						assert.Equal(t, &avro.UnionNullString{String: "gzip, deflate, br", UnionType: avro.UnionNullStringTypeEnumString}, entry.AcceptEncoding)
						assert.Equal(t, &avro.UnionNullString{String: "gzip", UnionType: avro.UnionNullStringTypeEnumString}, entry.ContentEncoding)
						return nil
					}),
				)
			},
		},
		{
			name:       "should write some fields to a log",
			middleware: func(h http.Handler) http.Handler { return h },
			accesslog: func(mw *mock_accesslog.MockWriter, mr *mock_accesslog.MockRoutePatterner) *v2.AccessLog {
				return v2.NewAccessLog(mw, mr, 1)
			},
			injector:        func(_ *mock_accesslog.MockWriter, _ *mock_accesslog.MockRoutePatterner) {},
			hasShadowHeader: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			body := bytes.NewBufferString("Hello")
			req := httptest.NewRequest(http.MethodPost, "http://example.com/v1/users/user001/profile?bar=baz", body)
			req.Header.Set("X-Forwarded-For", "130.221.1.28, 35.201.125.39, 127.0.0.6")
			req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/110.0.0.0 Safari/537.36")
			req.Header.Set("Accept", "application/json")
			req.Header.Set("Accept-Encoding", "gzip, deflate, br")
			if tt.hasShadowHeader {
				req.Header.Set("X-Request-Tenancy", "shadow")
			}

			ctrl := gomock.NewController(t)
			mw := mock_accesslog.NewMockWriter(ctrl)
			mr := mock_accesslog.NewMockRoutePatterner(ctrl)
			tt.injector(mw, mr)

			h := tt.accesslog(mw, mr)
			tt.middleware(h.Handler(dummyHandler)).ServeHTTP(rec, req)
			assert.Equal(t, http.StatusOK, rec.Code)
		})
	}
}
