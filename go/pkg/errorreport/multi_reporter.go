package errorreport

import (
	"context"
	"errors"

	"github.com/kajirita2002/sns/go/pkg/log"
)

type MultiReporter struct {
	cfg       *Config
	logger    log.Logger
	reporters []Reporter
}

func newMultiReporter(ctx context.Context, cfg Config, logger log.Logger) *MultiReporter {
	r := &MultiReporter{
		cfg:    &cfg,
		logger: logger.NewChildWithName("multi-errorreporter"),
	}

	r.logger.Info(ctx, "Starting multi error reporter...", log.Any("config", cfg))

	if r.cfg.BugSnagEnabled {
		r.reporters = append(r.reporters, newBugSnagReporter(ctx, cfg, logger))
	}

	return r
}

func (r *MultiReporter) Report(ctx context.Context, err error, opts ...Option) error {
	errs := make([]error, 0, len(r.reporters))
	for _, r := range r.reporters {
		if err := r.Report(ctx, err, opts...); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

var _ Reporter = (*MultiReporter)(nil)
