package accesslog_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	extra "github.com/oxyno-zeta/gomock-extra-matcher"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/kajirita2002/sns/go/pkg/jwt"
	avro "github.com/kajirita2002/sns/go/pkg/log-schema/accesslog"
	"github.com/kajirita2002/sns/go/pkg/middleware/accesslog"
	mock_accesslog "github.com/kajirita2002/sns/go/pkg/middleware/accesslog/mock"
	"github.com/kajirita2002/sns/go/pkg/requestid"
)

func TestAccessLog_Handler(t *testing.T) {
	t.Parallel()
	// dummy handler
	dummyHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Hello World")
	})

	before := func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := jwt.WithUser(r.Context(), jwt.Claims{
				UserID:   "user001",
				DeviceID: "device001",
			})
			ctx = requestid.NewContext(ctx, "request001")
			h.ServeHTTP(w, r.WithContext(ctx))
		})
	}

	tests := []struct {
		name      string
		accesslog func(*mock_accesslog.MockWriter, *mock_accesslog.MockRoutePatterner) *accesslog.AccessLog
		injector  func(*mock_accesslog.MockWriter, *mock_accesslog.MockRoutePatterner)
	}{
		{
			name: "if no error, no log",
			accesslog: func(mw *mock_accesslog.MockWriter, mr *mock_accesslog.MockRoutePatterner) *accesslog.AccessLog {
				return accesslog.NewAccessLog(mw, mr, 1)
			},
			injector: func(mw *mock_accesslog.MockWriter, mr *mock_accesslog.MockRoutePatterner) {
				matcher := extra.StructMatcher().
					Field("Ip", avro.UnionNullString{String: "130.221.1.28", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("Method", avro.UnionNullString{String: "POST", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("Route", avro.UnionNullString{String: "/v1/users/:userId/profile", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("Path", avro.UnionNullString{String: "/v1/users/user001/profile", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("BodySize", avro.UnionNullInt{Int: int32(5), UnionType: avro.UnionNullIntTypeEnumInt}).
					Field("Size", avro.UnionNullInt{Int: int32(11), UnionType: avro.UnionNullIntTypeEnumInt}).
					Field("Query", avro.UnionNullString{String: "bar=baz", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("Status", avro.UnionNullInt{Int: int32(200), UnionType: avro.UnionNullIntTypeEnumInt}).
					Field("Agent", avro.UnionNullString{String: "Mozilla", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("UserId", avro.UnionNullString{String: "user001", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("DeviceId", avro.UnionNullString{String: "device001", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("Xff", avro.UnionNullString{String: "130.221.1.28,35.201.125.39", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("RequestId", avro.UnionNullString{String: "request001", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("Accept", avro.UnionNullString{String: "application/json", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("AcceptEncoding", avro.UnionNullString{String: "gzip, deflate, br", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("ContentEncoding", avro.UnionNullString{String: "gzip", UnionType: avro.UnionNullStringTypeEnumString})
				gomock.InOrder(
					mr.EXPECT().Pattern(gomock.Any()).Return("/v1/users/:userId/profile"),
					mw.EXPECT().Write(gomock.Any(), matcher).Return(nil),
				)
			},
		},
		{
			name: "if set hook, write custom schema",
			accesslog: func(mw *mock_accesslog.MockWriter, mr *mock_accesslog.MockRoutePatterner) *accesslog.AccessLog {
				return accesslog.NewAccessLog(mw, mr, 1, accesslog.WithHook(func(_ context.Context, l *accesslog.AvroAccessLog) accesslog.AvroAccessLogSchema {
					custom := accesslog.NewCustomAccessLog(l)
					custom.AdditionalField = avro.UnionNullString{String: "custom", UnionType: avro.UnionNullStringTypeEnumString}
					return custom
				}))
			},
			injector: func(mw *mock_accesslog.MockWriter, mr *mock_accesslog.MockRoutePatterner) {
				matcher := extra.StructMatcher().
					Field("Ip", avro.UnionNullString{String: "130.221.1.28", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("Method", avro.UnionNullString{String: "POST", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("Route", avro.UnionNullString{String: "/v1/users/:userId/profile", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("Path", avro.UnionNullString{String: "/v1/users/user001/profile", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("BodySize", avro.UnionNullInt{Int: int32(5), UnionType: avro.UnionNullIntTypeEnumInt}).
					Field("Size", avro.UnionNullInt{Int: int32(11), UnionType: avro.UnionNullIntTypeEnumInt}).
					Field("Query", avro.UnionNullString{String: "bar=baz", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("Status", avro.UnionNullInt{Int: int32(200), UnionType: avro.UnionNullIntTypeEnumInt}).
					Field("Agent", avro.UnionNullString{String: "Mozilla", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("UserId", avro.UnionNullString{String: "user001", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("DeviceId", avro.UnionNullString{String: "device001", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("Xff", avro.UnionNullString{String: "130.221.1.28,35.201.125.39", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("RequestId", avro.UnionNullString{String: "request001", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("Accept", avro.UnionNullString{String: "application/json", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("AcceptEncoding", avro.UnionNullString{String: "gzip, deflate, br", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("ContentEncoding", avro.UnionNullString{String: "gzip", UnionType: avro.UnionNullStringTypeEnumString}).
					Field("AdditionalField", avro.UnionNullString{String: "custom", UnionType: avro.UnionNullStringTypeEnumString})
				gomock.InOrder(
					mr.EXPECT().Pattern(gomock.Any()).Return("/v1/users/:userId/profile"),
					mw.EXPECT().Write(gomock.Any(), matcher).Return(nil),
				)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := httptest.NewRecorder()
			body := bytes.NewBufferString("Hello")
			req := httptest.NewRequest(http.MethodPost, "http://example.com/v1/users/user001/profile?bar=baz", body)
			req.Header.Set("X-Forwarded-For", "130.221.1.28, 35.201.125.39, 127.0.0.6")
			req.Header.Set("User-Agent", "Mozilla")
			req.Header.Set("Accept", "application/json")
			req.Header.Set("Accept-Encoding", "gzip, deflate, br")

			ctrl := gomock.NewController(t)
			mw := mock_accesslog.NewMockWriter(ctrl)
			mr := mock_accesslog.NewMockRoutePatterner(ctrl)
			tt.injector(mw, mr)

			h := tt.accesslog(mw, mr)
			before(h.Handler(dummyHandler)).ServeHTTP(rec, req)
			assert.Equal(t, http.StatusOK, rec.Code)
		})
	}
}

func TestSplitAndFilterPrivateIPs(t *testing.T) {
	t.Parallel()
	type args struct {
		x string
	}
	tests := []struct {
		name string
		args args
		want []string
	}{
		{
			name: "Should returns expected, if public ips",
			args: args{
				x: "199.232.210.133",
			},
			want: []string{"199.232.210.133"},
		},
		{
			name: "Should returns empty, if local ip",
			args: args{
				x: "192.168.1.1",
			},
			want: []string{},
		},
		{
			name: "Should returns nil, if parameter is empty",
			args: args{
				x: "",
			},
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equalf(t, tt.want, accesslog.SplitAndFilterPrivateIPs(tt.args.x), "parseIPs(%v)", tt.args.x)
		})
	}
}
