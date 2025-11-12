//go:generate mockgen -destination=./mock/$GOFILE -package=mock_$GOPACKAGE -source=$GOFILE

package accesslog

import (
	"context"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/gofrs/uuid"
	"github.com/sebest/xff"

	"github.com/kajirita2002/sns/go/pkg/jwt"
	"github.com/kajirita2002/sns/go/pkg/log"
	avro "github.com/kajirita2002/sns/go/pkg/log-schema/accesslog"
	"github.com/kajirita2002/sns/go/pkg/requestid"
)

// AccessLog is a middleware that logs access log.
type AccessLog struct {
	writer          Writer
	route           RoutePatterner
	numTrustedProxy int
	timeNow         func() time.Time
	hook            func(context.Context, *AvroAccessLog) AvroAccessLogSchema
	logger          log.Logger
}

// Writer is an interface to write log.
type Writer interface {
	Write(ctx context.Context, entry AvroAccessLogSchema) error
}

// NoopWriter is a log writer that does nothing.
type NoopWriter struct{}

func (NoopWriter) Write(context.Context, AvroAccessLogSchema) error { return nil }

type localWriterV2 struct {
	logFunc func(context.Context, string, ...log.Field)
}

func (w *localWriterV2) Write(ctx context.Context, entry AvroAccessLogSchema) error {
	w.logFunc(ctx, "accesslog: local writer writes access log", log.String("role", "accesslog"), log.Any("entry", entry))
	return nil
}

// NewLocalWriter returns Writer from log function.
func NewLocalWriterV2(f func(context.Context, string, ...log.Field)) Writer {
	return &localWriterV2{logFunc: f}
}

// RoutePatterner is an interface to create route pattern for log.
type RoutePatterner interface {
	Pattern(ctx context.Context) string
}

type routePatterner func(context.Context) string

func (f routePatterner) Pattern(ctx context.Context) string { return f(ctx) }

// RoutePatternerFunc returns RoutePatterner from pattern function.
func RoutePatternerFunc(f func(context.Context) string) RoutePatterner {
	return routePatterner(f)
}

// NewAccessLog returns a new AccessLog.
func NewAccessLog(w Writer, r RoutePatterner, ntp int, opts ...Option) *AccessLog {
	l := &AccessLog{
		writer:          w,
		route:           r,
		numTrustedProxy: ntp,
		timeNow:         time.Now,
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
		ww := NewWrapResponseWriter(w)

		defer func() { //nolint:contextcheck
			ctx := r.Context()
			end := l.timeNow()
			u := jwt.FromContext(ctx)

			x := r.Header.Get("X-Forwarded-For")
			ips := SplitAndFilterPrivateIPs(x)
			clientIP := FilterTrustedProxy(ips, l.numTrustedProxy)
			xffStr := strings.Join(ips, ",")

			requestID := requestid.FromContext(ctx)
			accept := r.Header.Get("Accept")
			acceptEncoding := r.Header.Get("Accept-Encoding")
			contentEncoding := ww.Header().Get("Content-Encoding")

			logID := uuid.Must(uuid.NewV4()).String()
			logEntry := &AvroAccessLog{
				Id:              avro.UnionNullString{String: logID, UnionType: avro.UnionNullStringTypeEnumString},
				Ip:              avro.UnionNullString{String: clientIP, UnionType: avro.UnionNullStringTypeEnumString},
				Time:            avro.UnionNullLong{Long: start.Unix() * 1000, UnionType: avro.UnionNullLongTypeEnumLong}, //nolint:mnd
				Method:          avro.UnionNullString{String: r.Method, UnionType: avro.UnionNullStringTypeEnumString},
				Route:           avro.UnionNullString{String: l.route.Pattern(ctx), UnionType: avro.UnionNullStringTypeEnumString},
				Path:            avro.UnionNullString{String: r.URL.Path, UnionType: avro.UnionNullStringTypeEnumString},
				Query:           avro.UnionNullString{String: r.URL.RawQuery, UnionType: avro.UnionNullStringTypeEnumString},
				BodySize:        avro.UnionNullInt{Int: int32(r.ContentLength), UnionType: avro.UnionNullIntTypeEnumInt}, //nolint:gosec
				Size:            avro.UnionNullInt{Int: int32(ww.Size()), UnionType: avro.UnionNullIntTypeEnumInt},       //nolint:gosec
				Status:          avro.UnionNullInt{Int: int32(ww.StatusCode()), UnionType: avro.UnionNullIntTypeEnumInt}, //nolint:gosec
				Agent:           avro.UnionNullString{String: r.UserAgent(), UnionType: avro.UnionNullStringTypeEnumString},
				UserId:          avro.UnionNullString{String: u.UserID, UnionType: avro.UnionNullStringTypeEnumString},
				DeviceId:        avro.UnionNullString{String: u.DeviceID, UnionType: avro.UnionNullStringTypeEnumString},
				Latency:         avro.UnionNullInt{Int: int32(end.Sub(start).Milliseconds()), UnionType: avro.UnionNullIntTypeEnumInt}, //nolint:gosec
				Xff:             avro.UnionNullString{String: xffStr, UnionType: avro.UnionNullStringTypeEnumString},
				RequestId:       avro.UnionNullString{String: requestID, UnionType: avro.UnionNullStringTypeEnumString},
				Accept:          avro.UnionNullString{String: accept, UnionType: avro.UnionNullStringTypeEnumString},
				AcceptEncoding:  avro.UnionNullString{String: acceptEncoding, UnionType: avro.UnionNullStringTypeEnumString},
				ContentEncoding: avro.UnionNullString{String: contentEncoding, UnionType: avro.UnionNullStringTypeEnumString},
			}
			var entry AvroAccessLogSchema = logEntry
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

func FilterTrustedProxy(ips []string, numTrustedProxy int) string {
	var ip string
	if len(ips) > numTrustedProxy {
		ip = strings.TrimSpace(ips[len(ips)-numTrustedProxy-1])
	}
	return ip
}

// SplitAndFilterPrivateIPs parses the value of the X-Forwarded-For Header and returns the IP list.
func SplitAndFilterPrivateIPs(x string) []string {
	if x == "" {
		return nil
	}
	ips := strings.Split(x, ",")
	ret := make([]string, 0, len(ips))
	for _, ip := range ips {
		ip = strings.TrimSpace(ip)
		if v := net.ParseIP(ip); v != nil && xff.IsPublicIP(v) {
			ret = append(ret, ip)
		}
	}
	return ret
}
