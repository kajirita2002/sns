//go:generate mockgen -destination=./mock/$GOFILE -package=mock_$GOPACKAGE -source=$GOFILE

package report

import (
	"context"
	"net/http"

	"github.com/bugsnag/bugsnag-go/v2"
	"github.com/bugsnag/bugsnag-go/v2/errors"

	"github.com/kajirita2002/sns/go/pkg/middleware/trafficrouter"
)

const (
	rawDataLength = 4
)

type Reporter interface {
	Report(rs Severity, err error, item Item) error
}

// Item is information sent with crash report.
type Item struct {
	UserID   string
	Request  *http.Request
	metaData map[string]interface{}
}

// AddMeta to item.
func (i *Item) AddMeta(key string, value interface{}) {
	if i.metaData == nil {
		i.metaData = make(map[string]interface{})
	}
	i.metaData[key] = value
}

// BugsnagReporter is a wrapper of bugsnag.
type BugsnagReporter struct {
	cli *bugsnag.Notifier
}

// NewReporter creates a new Reporter.
func NewReporter(conf *bugsnag.Configuration) Reporter {
	if conf == nil {
		return &noopReporter{}
	}
	return &BugsnagReporter{
		cli: bugsnag.New(*conf),
	}
}

// Report for exception monitoring service.
func (r *BugsnagReporter) Report(rs Severity, err error, item Item) error {
	return r.ReportContext(context.Background(), rs, err, item)
}

func (r *BugsnagReporter) ReportContext(ctx context.Context, rs Severity, err error, item Item) error {
	rawData := make([]interface{}, 0, rawDataLength)

	switch rs { //nolint:exhaustive
	case Info:
		rawData = append(rawData, bugsnag.SeverityInfo)
	case Warn:
		rawData = append(rawData, bugsnag.SeverityWarning)
	default:
		rawData = append(rawData, bugsnag.SeverityError)
	}

	if item.UserID != "" {
		rawData = append(rawData, bugsnag.User{Id: item.UserID})
	}

	if item.Request != nil {
		rawData = append(rawData, copyHTTPImportantElement(item.Request))
	}

	header := trafficrouter.GetShadowHeaderFromContext(ctx)
	if header != "" {
		item.AddMeta(trafficrouter.ShadowHeader, header)
	}
	if item.metaData != nil {
		bm := bugsnag.MetaData{}
		for k, v := range item.metaData {
			bm.Add("data", k, v)
		}
		rawData = append(rawData, bm)
	}

	err = errors.New(err, 1)
	return r.cli.Notify(err, rawData...)
}

func copyHTTPImportantElement(req *http.Request) *http.Request {
	// FIXME この変数名はポリティカルにインコレクトなので修正される必要がある
	whiteListReq := &http.Request{
		Header: http.Header{},
	}

	fn := func(key string, whiteListReq, req *http.Request) {
		if value := req.Header.Get(key); value != "" {
			whiteListReq.Header.Set(key, req.Header.Get(key))
		}
	}
	fn("Accept", whiteListReq, req)
	fn("Accept-Encoding", whiteListReq, req)
	fn("Content-Type", whiteListReq, req)
	fn("User-Agent", whiteListReq, req)
	fn("Host", whiteListReq, req)
	fn("If-Modified-Since", whiteListReq, req)
	fn("ETag", whiteListReq, req)
	if value := req.RemoteAddr; value != "" {
		whiteListReq.RemoteAddr = req.RemoteAddr
	}
	whiteListReq.URL = req.URL
	whiteListReq.Method = req.Method
	whiteListReq.Host = req.Host
	whiteListReq.RequestURI = req.RequestURI
	return whiteListReq
}

type noopReporter struct{}

func (r *noopReporter) Report(Severity, error, Item) error {
	return nil
}
