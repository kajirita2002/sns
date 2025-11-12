package health

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	gh "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
)

// Readiness is a helper for checking the health of grpc server
// It sends rpc request to the given status service and responses as a http response
type Readiness struct {
	ctx       context.Context
	addr      string
	cli       gh.HealthClient
	conn      *grpc.ClientConn
	onceConn  *OnceWithoutError
	userAgent string
}

// NewReadiness creates a new readiness instance for checking the health of grpc server until stopCh is closed
func NewReadiness(ctx context.Context, addr string, userAgent string) *Readiness {
	r := &Readiness{
		ctx:       ctx,
		addr:      addr,
		userAgent: userAgent,
	}
	r.onceConn = NewOnceWithoutError(r.newClient())
	return r
}

// Register readiness handler
func RegisterReadiness(mux *http.ServeMux, rd *Readiness) {
	mux.HandleFunc("/readiness", func(w http.ResponseWriter, r *http.Request) {
		ret, err := rd.checkStatus(r.Context())
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(err.Error()))
			return
		}
		if !ret {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
}

func (rd *Readiness) checkStatus(ctx context.Context) (bool, error) {
	select {
	case <-rd.ctx.Done():
		return false, fmt.Errorf("context has been cancelled")
	default:
	}
	if err := rd.onceConn.Do(); err != nil {
		return false, fmt.Errorf("failed to create client connection: %w", err)
	}
	res, err := rd.cli.Check(ctx, &gh.HealthCheckRequest{})
	if err != nil {
		if status.Code(err) == codes.FailedPrecondition {
			return false, fmt.Errorf("failed to check the status of grpc server (client connection is closing): %w", err)
		}
		return false, fmt.Errorf("failed to check the status of grpc server: %w", err)
	}
	return res.Status == gh.HealthCheckResponse_SERVING, nil
}

func (rd *Readiness) newClient() func() error {
	return func() error {
		ctx, cancel := context.WithTimeout(rd.ctx, time.Second)
		defer cancel()
		conn, err := grpc.DialContext(
			ctx,
			rd.addr,
			grpc.WithBlock(),
			grpc.WithBackoffMaxDelay(15*time.Second),
			grpc.WithInsecure(),
			grpc.WithUserAgent(rd.userAgent),
		)
		if err != nil {
			return err
		}
		rd.conn = conn
		rd.cli = gh.NewHealthClient(rd.conn)
		go func() {
			<-rd.ctx.Done() // waits until stopCh is closed and closes current grpc connection
			rd.conn.Close()
		}()
		return nil
	}
}

// OnceWithoutError is object that will perform exactly one action
// except its action returns error.
type OnceWithoutError struct {
	m    sync.Mutex
	done uint32
	f    func() error
}

// NewOnceWithoutError returns new OnceWithoutError object
// that will perform exactly one action except its action returns error.
func NewOnceWithoutError(f func() error) *OnceWithoutError {
	return &OnceWithoutError{
		f: f,
	}
}

// Do call the function once.
func (o *OnceWithoutError) Do() error {
	if atomic.LoadUint32(&o.done) == 1 {
		return nil
	}
	// Slow-path.
	o.m.Lock()
	defer o.m.Unlock()
	if o.done == 0 {
		var err error
		defer func() {
			if err == nil {
				atomic.StoreUint32(&o.done, 1)
				o.f = nil
			}
		}()
		err = o.f()
		return err
	}
	return nil
}
