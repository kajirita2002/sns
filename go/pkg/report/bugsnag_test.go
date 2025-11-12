package report

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bugsnag/bugsnag-go/v2"
	"github.com/stretchr/testify/assert"
)

func TestNewReporter(t *testing.T) {
	t.Parallel()
	type args struct {
		conf *bugsnag.Configuration
	}
	tests := []struct {
		name string
		args args
		want Reporter
	}{
		{
			name: "Should returns noopReporter",
			args: args{
				conf: nil,
			},
			want: &noopReporter{},
		},
		{
			name: "Should returns ReporterImpl",
			args: args{
				conf: &bugsnag.Configuration{},
			},
			want: &BugsnagReporter{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := NewReporter(tt.args.conf)
			assert.IsType(t, tt.want, got)
		})
	}
}

func Test_customHTTPHeader(t *testing.T) {
	t.Parallel()

	type args struct {
		req func() *http.Request
	}
	tests := []struct {
		name string
		args args
		want *http.Request
	}{
		{
			name: "Should returns white list all header in spite of the header out of white list",
			args: args{
				req: func() *http.Request {
					req := httptest.NewRequest(http.MethodGet, "http://example.com/foo", nil)
					req.Header.Set("Accept", "12345")
					req.Header.Set("Accept-Encoding", "12345")
					req.Header.Set("Content-Type", "12345")
					req.Header.Set("User-Agent", "12345")
					req.Header.Set("Host", "12345")
					req.Header.Set("User-Agent", "12345")
					req.Header.Set("If-Modified-Since", "12345")
					req.Header.Set("ETag", "12345")
					req.Header.Set("X-Forwarded-For", "12345")
					return req
				},
			},
			want: &http.Request{
				Header: http.Header{
					"Accept":            []string{"12345"},
					"Accept-Encoding":   []string{"12345"},
					"Content-Type":      []string{"12345"},
					"User-Agent":        []string{"12345"},
					"Host":              []string{"12345"},
					"If-Modified-Since": []string{"12345"},
					"Etag":              []string{"12345"},
				},
				Host: "example.com",
			},
		},
		{
			name: "Should returns white list partial headers",
			args: args{
				req: func() *http.Request {
					req := httptest.NewRequest(http.MethodGet, "http://example.com/foo", nil)
					req.Header.Set("Accept", "12345")
					req.Header.Set("Accept-Encoding", "12345")
					req.Header.Set("Content-Type", "12345")
					req.Header.Set("User-Agent", "12345")
					req.Header.Set("Host", "12345")
					req.Header.Set("User-Agent", "12345")
					req.Host = "host"
					return req
				},
			},
			want: &http.Request{
				Header: http.Header{
					"Accept":          []string{"12345"},
					"Accept-Encoding": []string{"12345"},
					"Content-Type":    []string{"12345"},
					"User-Agent":      []string{"12345"},
					"Host":            []string{"12345"},
				},
				Host: "host",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want.Header, copyHTTPImportantElement(tt.args.req()).Header)
			assert.Equal(t, tt.want.Host, copyHTTPImportantElement(tt.args.req()).Host)
		})
	}
}
