package recoverable

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGo(t *testing.T) { //nolint:paralleltest
	tests := []struct {
		name string
		f    func(wg *sync.WaitGroup) func()
	}{
		{
			name: "no panic",
			f: func(wg *sync.WaitGroup) func() {
				wg.Add(1)
				return func() {
					defer wg.Done()
				}
			},
		},
		{
			name: "panic",
			f: func(wg *sync.WaitGroup) func() {
				wg.Add(1)
				return func() {
					defer wg.Done()
					panic("test panic")
				}
			},
		},
	}
	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(_ *testing.T) {
			wg := &sync.WaitGroup{}

			Go(tt.f(wg))
			wg.Wait()
		})
	}
}

func TestGroup_Go(t *testing.T) { //nolint:paralleltest
	tests := []struct {
		name    string
		f       func(wg *sync.WaitGroup) func() error
		wantErr error
	}{
		{
			name: "no panic",
			f: func(wg *sync.WaitGroup) func() error {
				wg.Add(1)
				return func() error {
					defer wg.Done()
					return nil
				}
			},
		},
		{
			name: "panic",
			f: func(wg *sync.WaitGroup) func() error {
				wg.Add(1)
				return func() error {
					defer wg.Done()
					panic("test panic")
				}
			},
			wantErr: ErrPanic,
		},
	}
	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(_ *testing.T) {
			wg := &sync.WaitGroup{}
			g := NewGroup()

			g.Go(tt.f(wg))
			err := g.Wait()
			require.ErrorIs(t, err, tt.wantErr)
			// Check if the panic was recovered
			wg.Wait()
		})
	}
}

func TestGroup_TryGo(t *testing.T) { //nolint:paralleltest
	tests := []struct {
		name    string
		f       func(wg *sync.WaitGroup) func() error
		wantErr error
	}{
		{
			name: "no panic",
			f: func(wg *sync.WaitGroup) func() error {
				wg.Add(1)
				return func() error {
					defer wg.Done()
					return nil
				}
			},
		},
		{
			name: "panic",
			f: func(wg *sync.WaitGroup) func() error {
				wg.Add(1)
				return func() error {
					defer wg.Done()
					panic("test panic")
				}
			},
			wantErr: ErrPanic,
		},
	}
	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(_ *testing.T) {
			wg := &sync.WaitGroup{}
			g := NewGroup()

			_ = g.TryGo(tt.f(wg))

			err := g.Wait()
			require.ErrorIs(t, err, tt.wantErr)

			// Check if the panic was recovered
			wg.Wait()
		})
	}
}
