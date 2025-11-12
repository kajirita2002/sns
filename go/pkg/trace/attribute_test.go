package trace

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.opentelemetry.io/otel/attribute"
	otelsemconv "go.opentelemetry.io/otel/semconv/v1.24.0"
)

func TestAttrURL(t *testing.T) {
	t.Parallel()
	type args struct {
		url string
	}
	tests := []struct {
		name string
		args args
		want []Attribute
	}{
		{
			name: "success",
			args: args{
				url: "https://example.com/test?aaa=bbb&111=222",
			},
			want: []Attribute{
				{
					Key:   otelsemconv.URLFullKey,
					Value: attribute.StringValue("https://example.com/test?aaa=bbb&111=222"),
				},
				{
					Key:   otelsemconv.URLPathKey,
					Value: attribute.StringValue("/test"),
				},
				{
					Key:   otelsemconv.URLQueryKey,
					Value: attribute.StringValue("aaa=bbb&111=222"),
				},
			},
		},
		{
			name: "nil",
			args: args{
				url: "",
			},
			want: []Attribute{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			u, _ := url.Parse(tt.args.url)
			out := AttrURL(u)
			assert.Equal(t, tt.want, out)
		})
	}
}
