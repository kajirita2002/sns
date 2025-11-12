package errorreport

import (
	"context"
	"fmt"

	bugsnag "github.com/bugsnag/bugsnag-go/v2"

	"github.com/kajirita2002/sns/go/pkg/log"
)

const ErrorReportBackendBugsnag = "bugsnag"

type BugSnagReporter struct {
	cfg      Config
	logger   log.Logger
	notifier *bugsnag.Notifier
}

func newBugSnagReporter(ctx context.Context, cfg Config, logger log.Logger) *BugSnagReporter {
	bcfg := bugsnag.Configuration{
		APIKey:       cfg.BugSnag.ApiKey,
		AppType:      cfg.Service,
		AppVersion:   cfg.Version,
		ReleaseStage: cfg.Env,
		Logger:       newBugsnagLogger(logger),
	}

	r := &BugSnagReporter{
		cfg:      cfg,
		notifier: bugsnag.New(bcfg),
		logger:   logger.NewChildWithName("bugsnag-errorreporter"),
	}

	r.logger.Info(ctx, "Started bugsnag error reporter...", log.Any("config", cfg.BugSnag))
	return r
}

func (n *BugSnagReporter) Report(ctx context.Context, err error, opts ...Option) error {
	e := NewEvent(err, opts...)
	params := []any{}

	switch e.Severity {
	case SeverityError:
		params = append(params, bugsnag.SeverityError)
	case SeverityWarning:
		params = append(params, bugsnag.SeverityWarning)
	case SeverityInfo:
		params = append(params, bugsnag.SeverityInfo)
	}
	if e.HTTPRequest != nil {
		params = append(params, e.HTTPRequest)
	}
	if e.ContextName != "" {
		params = append(params, bugsnag.Context{String: e.ContextName})
	}
	if e.UserID != "" {
		params = append(params, bugsnag.User{Id: e.UserID})
	}
	if len(e.Metadata) > 0 {
		params = append(params, bugsnag.MetaData(e.Metadata))
	}

	if e := n.notifier.Notify(err, params...); e != nil {
		n.logger.Error(ctx, "Failed to report error to bugsnag", log.Error(e))
		return e
	}

	return nil
}

type bugsnagLogger struct {
	logger log.Logger
}

func newBugsnagLogger(logger log.Logger) *bugsnagLogger {
	return &bugsnagLogger{
		logger: logger.NewChildWithName("bugsnag-internal"),
	}
}

func (l *bugsnagLogger) Printf(msg string, args ...any) {
	l.logger.Info(context.Background(), fmt.Sprintf("bugsnag-internal: "+msg, args...))
}

var _ Reporter = (*BugSnagReporter)(nil)
