package v2

import (
	"io"

	"go.uber.org/zap/zapcore"

	avro "github.com/kajirita2002/sns/go/pkg/log-schema/v2/accesslog"
)

type AvroAccessLog avro.AccessLog

func (l *AvroAccessLog) ID() string {
	if l.Id == nil {
		return ""
	}
	return l.Id.String
}

func (l *AvroAccessLog) SchemaVersion() string {
	return avro.SchemaVersion
}

func (l *AvroAccessLog) Serialize(w io.Writer) error {
	return (*avro.AccessLog)(l).Serialize(w)
}

func (l *AvroAccessLog) MarshalLogObject(enc zapcore.ObjectEncoder) error {
	addNullLong(enc, "time", l.Time)
	addNullString(enc, "id", l.Id)
	addNullString(enc, "ip", l.Ip)
	addNullString(enc, "method", l.Method)
	addNullString(enc, "path", l.Path)
	addNullString(enc, "query", l.Query)
	addNullString(enc, "route", l.Route)
	addNullString(enc, "agent", l.Agent)
	addNullInt(enc, "size", l.Size)
	addNullInt(enc, "bodySize", l.BodySize)
	addNullInt(enc, "status", l.Status)
	addNullInt(enc, "latency", l.Latency)
	addNullString(enc, "userId", l.UserId)
	addNullString(enc, "deviceId", l.DeviceId)
	addNullString(enc, "os", l.Os)
	addNullString(enc, "version", l.Version)
	addNullString(enc, "via", l.Via)
	addNullString(enc, "xff", l.Xff)
	addNullString(enc, "requestId", l.RequestId)
	addNullString(enc, "accept", l.Accept)
	addNullString(enc, "acceptEncoding", l.AcceptEncoding)
	addNullString(enc, "contentEncoding", l.ContentEncoding)
	return nil
}

func addNullString(enc zapcore.ObjectEncoder, field string, v *avro.UnionNullString) {
	if v != nil {
		enc.AddString(field, v.String)
	}
}

func addNullInt(enc zapcore.ObjectEncoder, field string, v *avro.UnionNullInt) {
	if v != nil {
		enc.AddInt64(field, int64(v.Int))
	}
}

func addNullLong(enc zapcore.ObjectEncoder, field string, v *avro.UnionNullLong) {
	if v != nil {
		enc.AddInt64(field, v.Long)
	}
}
