package accesslog

import (
	"io"

	"go.uber.org/zap/zapcore"

	avro "github.com/kajirita2002/sns/go/pkg/log-schema/accesslog"
)

type AvroAccessLogSchema interface {
	ID() string
	SchemaVersion() string
	Serialize(w io.Writer) error
	MarshalLogObject(enc zapcore.ObjectEncoder) error
}

type AvroAccessLog avro.AccessLog

func (l *AvroAccessLog) ID() string {
	return l.Id.String
}

func (l *AvroAccessLog) SchemaVersion() string {
	return avro.SchemaVersion
}

func (l *AvroAccessLog) Serialize(w io.Writer) error {
	return (*avro.AccessLog)(l).Serialize(w)
}

func (l *AvroAccessLog) MarshalLogObject(enc zapcore.ObjectEncoder) error {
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
	return nil
}
