package errorreport

import "context"

type noop struct{}

func NewNoopReporter() Reporter {
	return &noop{}
}

func (n *noop) Report(_ context.Context, _ error, _ ...Option) error {
	return nil
}
