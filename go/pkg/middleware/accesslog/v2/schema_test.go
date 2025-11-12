package v2

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap/zapcore"

	avro "github.com/kajirita2002/sns/go/pkg/log-schema/v2/accesslog"
)

type customAccessLogSchema struct {
	Time            *avro.UnionNullLong
	Id              *avro.UnionNullString //nolint:stylecheck,revive
	Ip              *avro.UnionNullString //nolint:stylecheck,revive
	Method          *avro.UnionNullString
	Path            *avro.UnionNullString
	Query           *avro.UnionNullString
	Route           *avro.UnionNullString
	Agent           *avro.UnionNullString
	Size            *avro.UnionNullInt
	BodySize        *avro.UnionNullInt
	Status          *avro.UnionNullInt
	Latency         *avro.UnionNullInt
	UserId          *avro.UnionNullString //nolint:stylecheck,revive
	DeviceId        *avro.UnionNullString //nolint:stylecheck,revive
	Os              *avro.UnionNullString
	Version         *avro.UnionNullString
	Via             *avro.UnionNullString
	Xff             *avro.UnionNullString
	RequestId       *avro.UnionNullString //nolint:stylecheck,revive
	Accept          *avro.UnionNullString
	AcceptEncoding  *avro.UnionNullString
	ContentEncoding *avro.UnionNullString
	AdditionalField *avro.UnionNullString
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
	addNullString(enc, "id", l.Id)
	addNullString(enc, "ip", l.Ip)
	addNullLong(enc, "time", l.Time)
	addNullString(enc, "method", l.Method)
	addNullString(enc, "path", l.Path)
	addNullInt(enc, "bodySize", l.BodySize)
	addNullString(enc, "route", l.Route)
	addNullInt(enc, "size", l.Size)
	addNullInt(enc, "status", l.Status)
	addNullString(enc, "agent", l.Agent)
	addNullString(enc, "userId", l.UserId)
	addNullString(enc, "deviceId", l.DeviceId)
	addNullString(enc, "osName", l.Os)
	addNullString(enc, "appVersion", l.Version)
	addNullInt(enc, "latency", l.Latency)
	addNullString(enc, "xff", l.Xff)
	addNullString(enc, "requestId", l.RequestId)
	addNullString(enc, "accept", l.Accept)
	addNullString(enc, "acceptEncoding", l.AcceptEncoding)
	addNullString(enc, "contentEncoding", l.ContentEncoding)
	addNullString(enc, "additionalField", l.AdditionalField)
	return nil
}

func TestAvroAccessLog_ID(t *testing.T) {
	t.Parallel()
	const logID = "114eca91-0989-43d9-b43a-bcae4272c24c"
	tests := []struct {
		name string
		log  *AvroAccessLog
		want string
	}{
		{
			name: "should return empty string if ID is nil",
			log:  &AvroAccessLog{},
			want: "",
		},
		{
			name: "should return non-empty string if ID is filled",
			log: &AvroAccessLog{
				Id: &avro.UnionNullString{String: logID, UnionType: avro.UnionNullStringTypeEnumString},
			},
			want: logID,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := tt.log.ID()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestAvroAccessLog_SchemaVersion(t *testing.T) {
	t.Parallel()
	assert.Equal(t, avro.SchemaVersion, (&AvroAccessLog{}).SchemaVersion())
}
