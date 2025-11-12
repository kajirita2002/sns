package accesslog

import (
	"io"

	"go.uber.org/zap/zapcore"

	avro "github.com/kajirita2002/sns/go/pkg/log-schema/accesslog"
)

// 本来は abema-log-schema で管理されている自動生成されたコード
type customAccessLogSchema struct {
	Time            avro.UnionNullLong
	Id              avro.UnionNullString //nolint:stylecheck,revive
	Ip              avro.UnionNullString //nolint:stylecheck,revive
	Method          avro.UnionNullString
	Path            avro.UnionNullString
	Query           avro.UnionNullString
	Route           avro.UnionNullString
	Agent           avro.UnionNullString
	Size            avro.UnionNullInt
	BodySize        avro.UnionNullInt
	Status          avro.UnionNullInt
	Latency         avro.UnionNullInt
	Country         avro.UnionNullString
	City            avro.UnionNullString
	UserId          avro.UnionNullString //nolint:stylecheck,revive
	DeviceId        avro.UnionNullString //nolint:stylecheck,revive
	Os              avro.UnionNullString
	Version         avro.UnionNullString
	Via             avro.UnionNullString
	Xff             avro.UnionNullString
	RequestId       avro.UnionNullString //nolint:stylecheck,revive
	Accept          avro.UnionNullString
	AcceptEncoding  avro.UnionNullString
	ContentEncoding avro.UnionNullString
	AdditionalField avro.UnionNullString
}

type CustomAccessLog customAccessLogSchema

func NewCustomAccessLog(l *AvroAccessLog) *CustomAccessLog {
	return &CustomAccessLog{
		Id:              l.Id,
		Ip:              l.Ip,
		Time:            l.Time,
		Method:          l.Method,
		Route:           l.Route,
		Path:            l.Path,
		Query:           l.Query,
		BodySize:        l.BodySize,
		Size:            l.Size,
		Status:          l.Status,
		Agent:           l.Agent,
		UserId:          l.UserId,
		DeviceId:        l.DeviceId,
		Latency:         l.Latency,
		Xff:             l.Xff,
		RequestId:       l.RequestId,
		Accept:          l.Accept,
		AcceptEncoding:  l.AcceptEncoding,
		ContentEncoding: l.ContentEncoding,
	}
}

func (l *CustomAccessLog) ID() string {
	return l.Id.String
}

func (l *CustomAccessLog) SchemaVersion() string {
	return avro.SchemaVersion
}

func (l *CustomAccessLog) Serialize(_ io.Writer) error {
	// 実際には Serialize method を呼び出す
	return nil
}

func (l *CustomAccessLog) MarshalLogObject(enc zapcore.ObjectEncoder) error {
	enc.AddString("id", l.Id.String)
	enc.AddString("ip", l.Ip.String)
	enc.AddInt64("time", l.Time.Long)
	enc.AddString("method", l.Method.String)
	enc.AddString("path", l.Path.String)
	enc.AddInt64("bodySize", int64(l.BodySize.Int))
	enc.AddString("route", l.Route.String)
	enc.AddInt64("size", int64(l.Size.Int))
	enc.AddInt64("status", int64(l.Status.Int))
	enc.AddString("agent", l.Agent.String)
	enc.AddString("userId", l.UserId.String)
	enc.AddString("deviceId", l.DeviceId.String)
	enc.AddString("osName", l.Os.String)
	enc.AddString("appVersion", l.Version.String)
	enc.AddInt64("latency", int64(l.Latency.Int))
	enc.AddString("xff", l.Xff.String)
	enc.AddString("requestId", l.RequestId.String)
	enc.AddString("accept", l.Accept.String)
	enc.AddString("acceptEncoding", l.AcceptEncoding.String)
	enc.AddString("contentEncoding", l.ContentEncoding.String)
	enc.AddString("additionalField", l.AdditionalField.String)
	return nil
}
