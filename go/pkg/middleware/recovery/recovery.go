//go:generate mockgen -destination=./mock/$GOFILE -package=mock_$GOPACKAGE -source=$GOFILE

package recovery

import (
	"fmt"
	"net/http"
	"runtime"
	"strings"

	"github.com/kajirita2002/sns/go/pkg/jwt"
	"github.com/kajirita2002/sns/go/pkg/log"
	"github.com/kajirita2002/sns/go/pkg/report"
)

const (
	runtimeSkip = 3
	callersLen  = 16
)

// Error is wrap non-error interface.
type Error struct {
	msg string
}

// Error for error interface.
func (err *Error) Error() string {
	return err.msg
}

type Middleware interface {
	Handler(h http.Handler) http.Handler
}

type middleware struct {
	reporter report.Reporter
	logger   log.Logger
}

// NewMiddleware creates a new Middleware.
func NewMiddleware(reporter report.Reporter, logger log.Logger) Middleware {
	return &middleware{
		reporter: reporter,
		logger:   logger,
	}
}

// Handler is a middleware that recovers from panics.
func (m *middleware) Handler(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			catch := recover()

			if catch == nil {
				return
			}

			err, ok := catch.(error)
			if !ok {
				err = &Error{msg: fmt.Sprintf("%v", catch)}
			}

			w.WriteHeader(http.StatusInternalServerError)
			callers := getCallers()
			m.logger.Error(r.Context(), "recover: recovered from panic", log.Error(err), log.String("callers", callers))

			// notify to bugsnag
			go func() {
				ud := jwt.FromContext(r.Context())
				item := report.Item{
					Request: r,
					UserID:  ud.UserID,
				}
				if ud.DeviceID != "" {
					item.AddMeta("deviceId", ud.DeviceID)
				}
				m.reporter.Report(report.Error, err, item) //nolint:errcheck
			}()
		}()
		h.ServeHTTP(w, r)
	})
}

// getCallers returns the callers of the function that calls it.
func getCallers() string {
	callers := make([]string, 0, callersLen)
	var pc [callersLen]uintptr
	n := runtime.Callers(runtimeSkip, pc[:])
	for _, pc := range pc[:n] {
		fn := runtime.FuncForPC(pc)
		if fn == nil {
			continue
		}
		file, line := fn.FileLine(pc)
		name := fn.Name()
		callers = append(callers, fmt.Sprintf("%s\n\t%s:%d", file, name, line))
	}
	return strings.Join(callers, "\n")
}
