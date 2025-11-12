package recoverable

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/sync/errgroup"

	"github.com/kajirita2002/sns/go/pkg/log"
)

var logger = log.New() //nolint:gochecknoglobals

func Go(f func()) {
	go func() {
		defer func() {
			if err := recover(); err != nil {
				logger.Error(context.Background(), "Panic", log.Any("err", err))
			}
		}()
		f()
	}()
}

type Group struct {
	*errgroup.Group
}

func NewGroup() *Group {
	return &Group{
		Group: &errgroup.Group{},
	}
}

var ErrPanic = errors.New("panic error")

func NewGroupWithContext(ctx context.Context) (*Group, context.Context) {
	g, ectx := errgroup.WithContext(ctx)
	return &Group{Group: g}, ectx
}

func (g *Group) Go(f func() error) {
	g.Group.Go(func() (err error) {
		defer func() {
			if r := recover(); r != nil {
				logger.Error(context.Background(), "Panic", log.Any("err", r))
				err = fmt.Errorf("error: %w, recover: %v", ErrPanic, r)
			}
		}()
		err = f()
		return err
	})
}

func (g *Group) TryGo(f func() error) bool {
	return g.Group.TryGo(func() (err error) {
		defer func() {
			if r := recover(); r != nil {
				logger.Error(context.Background(), "Panic", log.Any("err", r))
				err = fmt.Errorf("error: %w, recover: %v", ErrPanic, r)
			}
		}()
		err = f()
		return err
	})
}
