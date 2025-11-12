package v2

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.opentelemetry.io/otel/trace"

	"github.com/kajirita2002/sns/go/pkg/jwt"
	"github.com/kajirita2002/sns/go/pkg/log"
	avro "github.com/kajirita2002/sns/go/pkg/log-schema/v2/accesslog"
	"github.com/kajirita2002/sns/go/pkg/middleware/accesslog"
	"github.com/kajirita2002/sns/go/pkg/middleware/trafficrouter"
)

// AccessLog is a middleware that logs access log.
type AccessLog struct {
	writer          accesslog.Writer
	route           accesslog.RoutePatterner
	numTrustedProxy int
	timeNow         func() time.Time
	hook            func(context.Context, *AvroAccessLog) accesslog.AvroAccessLogSchema
	idGenerator     func(context.Context) string
	logger          log.Logger
}

// NewAccessLog returns a new AccessLog.
func NewAccessLog(w accesslog.Writer, r accesslog.RoutePatterner, ntp int, opts ...Option) *AccessLog {
	l := &AccessLog{
		writer:          w,
		route:           r,
		numTrustedProxy: ntp,
		timeNow:         time.Now,
		idGenerator:     defaultIDGenerator,
		logger:          log.New(),
	}
	for _, opt := range opts {
		opt.apply(l)
	}
	return l
}

// Handler returns a handler that logs access log.
func (l *AccessLog) Handler(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := l.timeNow()
		ww := accesslog.NewWrapResponseWriter(w)

		// NOTE: リクエストヘッダーにシャドーリクエストに関する情報が含まれている場合はアクセスログを出力しません。 ノイズになるためです。
		// 今後シャドーリクエストでもアクセスログを見れる必要になった時に、ログとして区別できるようにします。
		xsd := r.Header.Get(trafficrouter.ShadowHeader)
		if xsd != "" {
			h.ServeHTTP(ww, r)
			return
		}

		defer func() { //nolint:contextcheck
			ctx := r.Context()
			end := l.timeNow()

			x := r.Header.Get("X-Forwarded-For")
			ips := accesslog.SplitAndFilterPrivateIPs(x)
			clientIP := accesslog.FilterTrustedProxy(ips, l.numTrustedProxy)
			xffStr := strings.Join(ips, ",")

			accept := r.Header.Get("Accept")
			acceptEncoding := r.Header.Get("Accept-Encoding")
			contentEncoding := ww.Header().Get("Content-Encoding")

			logEntry := &AvroAccessLog{
				Id:              &avro.UnionNullString{String: l.idGenerator(ctx), UnionType: avro.UnionNullStringTypeEnumString},
				Ip:              &avro.UnionNullString{String: clientIP, UnionType: avro.UnionNullStringTypeEnumString},
				Time:            &avro.UnionNullLong{Long: start.UnixMicro(), UnionType: avro.UnionNullLongTypeEnumLong},
				Method:          &avro.UnionNullString{String: r.Method, UnionType: avro.UnionNullStringTypeEnumString},
				Route:           &avro.UnionNullString{String: l.route.Pattern(ctx), UnionType: avro.UnionNullStringTypeEnumString},
				Path:            &avro.UnionNullString{String: strings.ToValidUTF8(r.URL.Path, ""), UnionType: avro.UnionNullStringTypeEnumString},
				Query:           &avro.UnionNullString{String: r.URL.RawQuery, UnionType: avro.UnionNullStringTypeEnumString},
				BodySize:        &avro.UnionNullInt{Int: int32(r.ContentLength), UnionType: avro.UnionNullIntTypeEnumInt}, //nolint:gosec
				Size:            &avro.UnionNullInt{Int: int32(ww.Size()), UnionType: avro.UnionNullIntTypeEnumInt},       //nolint:gosec
				Status:          &avro.UnionNullInt{Int: int32(ww.StatusCode()), UnionType: avro.UnionNullIntTypeEnumInt}, //nolint:gosec
				Agent:           &avro.UnionNullString{String: strings.ToValidUTF8(r.UserAgent(), ""), UnionType: avro.UnionNullStringTypeEnumString},
				UserId:          nil,
				DeviceId:        nil,
				Latency:         &avro.UnionNullInt{Int: int32(end.Sub(start).Milliseconds()), UnionType: avro.UnionNullIntTypeEnumInt}, //nolint:gosec
				Xff:             &avro.UnionNullString{String: xffStr, UnionType: avro.UnionNullStringTypeEnumString},
				RequestId:       nil,
				Accept:          &avro.UnionNullString{String: strings.ToValidUTF8(accept, ""), UnionType: avro.UnionNullStringTypeEnumString},
				AcceptEncoding:  &avro.UnionNullString{String: strings.ToValidUTF8(acceptEncoding, ""), UnionType: avro.UnionNullStringTypeEnumString},
				ContentEncoding: &avro.UnionNullString{String: contentEncoding, UnionType: avro.UnionNullStringTypeEnumString},
			}
			if u := jwt.FromContext(ctx); u.UserID != "" && u.DeviceID != "" {
				logEntry.UserId = &avro.UnionNullString{
					String:    u.UserID,
					UnionType: avro.UnionNullStringTypeEnumString,
				}
				logEntry.DeviceId = &avro.UnionNullString{
					String:    u.DeviceID,
					UnionType: avro.UnionNullStringTypeEnumString,
				}
			}
			if sc := trace.SpanContextFromContext(ctx); sc.HasTraceID() {
				logEntry.RequestId = &avro.UnionNullString{
					String:    sc.TraceID().String(),
					UnionType: avro.UnionNullStringTypeEnumString,
				}
			}
			var entry accesslog.AvroAccessLogSchema = logEntry
			if l.hook != nil {
				entry = l.hook(ctx, logEntry)
			}
			if err := l.writer.Write(ctx, entry); err != nil {
				l.logger.Error(ctx, "accesslog: failed to publish access log to the topic",
					log.Error(err),
					log.Any("entry", entry),
				)
				return
			}
		}()
		h.ServeHTTP(ww, r)
	})
}
