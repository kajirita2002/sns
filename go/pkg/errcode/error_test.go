package errcode

import (
	"context"
	"errors"
	"runtime"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestError_Error(t *testing.T) {
	t.Parallel()
	// no origin
	err := &Error{
		Code:   2,
		origin: nil,
		stack:  "stack",
	}
	got := err.Error()
	require.Equal(t, "Invalid argument: StackTrace:\nstack", got)
	require.Equal(t, "stack", err.Stack())

	// has origin
	err = &Error{
		Code:   2,
		origin: errors.New("error"),
		stack:  "stack",
	}
	got = err.Error()
	require.Equal(t, "Invalid argument: error\nStackTrace:\nstack", got)
	require.Equal(t, "error", err.Unwrap().Error())
}

func TestError_Callers(t *testing.T) {
	t.Parallel()
	stack := make([]uintptr, 10)
	runtime.Callers(0, stack)
	err := &Error{
		callers: stack,
	}
	require.Equal(t, stack, err.Callers())
	require.Len(t, stack, 10)
}

func TestNew(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		arg  error
		want error
	}{
		{name: "nil", arg: nil, want: nil},
		{name: "Error", arg: &Error{}, want: &Error{}},
		{
			name: "default internal",
			arg:  errors.New("error"),
			want: &Error{
				Code:   CodeInternal,
				origin: errors.New("error"),
			},
		},
		{
			name: "postgres err no rows",
			arg:  pgx.ErrNoRows,
			want: &Error{
				Code:   CodeNotFound,
				origin: pgx.ErrNoRows,
			},
		},
		{
			name: "postgres err 23505",
			arg:  &pgconn.PgError{Code: "23505"},
			want: &Error{
				Code:   CodeAlreadyExists,
				origin: &pgconn.PgError{Code: "23505"},
			},
		},
		{
			name: "validation error",
			arg:  validator.ValidationErrors{},
			want: &Error{
				Code:   CodeInvalidArgument,
				origin: validator.ValidationErrors{},
			},
		},
		{
			name: "context canceled",
			arg:  context.Canceled,
			want: &Error{
				Code:   CodeCancelled,
				origin: context.Canceled,
			},
		},
		{
			name: "grpc invalid argument",
			arg:  status.Error(codes.InvalidArgument, "error"),
			want: &Error{
				Code:   CodeInvalidArgument,
				origin: status.Error(codes.InvalidArgument, "error"),
			},
		},
		{
			name: "grpc permission denied",
			arg:  status.Error(codes.PermissionDenied, "error"),
			want: &Error{
				Code:   CodePermissionDenied,
				origin: status.Error(codes.PermissionDenied, "error"),
			},
		},
		{
			name: "grpc not found",
			arg:  status.Error(codes.NotFound, "error"),
			want: &Error{
				Code:   CodeNotFound,
				origin: status.Error(codes.NotFound, "error"),
			},
		},
		{
			name: "resourceExhausted",
			arg:  status.Error(codes.ResourceExhausted, "error"),
			want: &Error{
				Code:   CodeResourceExhausted,
				origin: status.Error(codes.ResourceExhausted, "error"),
			},
		},
		{
			name: "grpc internal",
			arg:  status.Error(codes.Internal, "error"),
			want: &Error{
				Code:   CodeInternal,
				origin: status.Error(codes.Internal, "error"),
			},
		},
		{
			name: "grpc already exists",
			arg:  status.Error(codes.AlreadyExists, "error"),
			want: &Error{
				Code:   CodeAlreadyExists,
				origin: status.Error(codes.AlreadyExists, "error"),
			},
		},
		{
			name: "grpc unavailable",
			arg:  status.Error(codes.Unavailable, "error"),
			want: &Error{
				Code:   CodeUnavailable,
				origin: status.Error(codes.Unavailable, "error"),
			},
		},
		{
			name: "grpc aborted",
			arg:  status.Error(codes.Aborted, "error"),
			want: &Error{
				Code:   CodeAborted,
				origin: status.Error(codes.Aborted, "error"),
			},
		},
		{
			name: "grpc canceled",
			arg:  status.Error(codes.Canceled, "error"),
			want: &Error{
				Code:   CodeCancelled,
				origin: status.Error(codes.Canceled, "error"),
			},
		},
		{
			name: "grpc failed precondition",
			arg:  status.Error(codes.FailedPrecondition, "error"),
			want: &Error{
				Code:   CodeFailedPrecondition,
				origin: status.Error(codes.FailedPrecondition, "error"),
			},
		},
		{
			name: "grpc deadline exceeded",
			arg:  status.Error(codes.DeadlineExceeded, "error"),
			want: &Error{
				Code:   CodeDeadlineExceeded,
				origin: status.Error(codes.DeadlineExceeded, "error"),
			},
		},
		{
			name: "grpc unknown",
			arg:  status.Error(codes.Unknown, "error"),
			want: &Error{
				Code:   CodeInternal,
				origin: status.Error(codes.Unknown, "error"),
			},
		},
		{
			name: "grpc out of range",
			arg:  status.Error(codes.OutOfRange, "error"),
			want: &Error{
				Code:   CodeInternal,
				origin: status.Error(codes.OutOfRange, "error"),
			},
		},
		{
			name: "grpc unimplemented",
			arg:  status.Error(codes.Unimplemented, "error"),
			want: &Error{
				Code:   CodeInternal,
				origin: status.Error(codes.Unimplemented, "error"),
			},
		},
		{
			name: "grpc data loss",
			arg:  status.Error(codes.DataLoss, "error"),
			want: &Error{
				Code:   CodeInternal,
				origin: status.Error(codes.DataLoss, "error"),
			},
		},
		{
			name: "grpc unauthenticated",
			arg:  status.Error(codes.Unauthenticated, "error"),
			want: &Error{
				Code:   CodeInternal,
				origin: status.Error(codes.Unauthenticated, "error"),
			},
		},
		{
			name: "grpc ok",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			gotErr := New(tt.arg)
			if tt.want != nil {
				var got, want *Error
				errors.As(gotErr, &got)
				errors.As(tt.want, &want)
				require.Equal(t, want.Code, got.Code)
				require.Equal(t, want.origin, got.origin)
			} else {
				require.Equal(t, tt.want, gotErr)
			}
		})
	}
}

func TestIsCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		arg  error
		code Code
		want bool
	}{
		{
			name: "false",
			arg:  errors.New("error"),
			code: CodeInternal,
			want: false,
		},
		{
			name: "true",
			arg:  NewInternal("foo"),
			code: CodeInternal,
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := isCode(tt.arg, tt.code)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestGetCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want Code
	}{
		{
			name: "OK",
			err:  nil,
			want: CodeOK,
		},
		{
			name: "Error with code",
			err:  &Error{Code: CodeInvalidArgument},
			want: CodeInvalidArgument,
		},
		{
			name: "Error",
			err:  errors.New("error"),
			want: CodeUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tt.want, GetCode(tt.err))
		})
	}
}

func TestNewWithCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		code   Code
		format string
	}{
		{
			name:   "success",
			code:   CodeInvalidArgument,
			format: "invalid argument",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			require.NotNil(t, NewWithCode(tt.code, tt.format)) //nolint:testifylint
		})
	}
}

func TestGrpcNew(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		arg  error
		want error
	}{
		{name: "nil", arg: nil, want: nil},
		{name: "Unknown error", arg: errors.New("error"), want: status.Error(codes.Unknown, "error")},
		{
			name: "Known error",
			arg:  &Error{Code: CodeInvalidArgument},
			want: status.Error(codes.InvalidArgument, "Invalid argument: StackTrace:\n"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			gotErr := NewGrpcError(tt.arg)
			require.Equal(t, tt.want, gotErr)
		})
	}
}

func TestNewError(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		newFunc func(format string, a ...interface{}) error
		want    Code
	}{
		{name: "not found", newFunc: NewNotFound, want: CodeNotFound},
		{name: "aborted", newFunc: NewAborted, want: CodeAborted},
		{name: "invalid argument", newFunc: NewInvalidArgument, want: CodeInvalidArgument},
		{name: "unimplemented", newFunc: NewUnimplemented, want: CodeUnimplemented},
		{name: "resourceExhausted", newFunc: NewResourceExhausted, want: CodeResourceExhausted},
		{name: "failed precondition", newFunc: NewFailedPrecondition, want: CodeFailedPrecondition},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := tt.newFunc("foo")
			require.Equal(t, tt.want, NewCode(got))
		})
	}
}

func TestIsError(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		arg    error
		isFunc func(error) bool
		want   bool
	}{
		{name: "nil", arg: nil, isFunc: IsNotfound, want: false},
		{name: "not found true", arg: NewNotFound("foo"), isFunc: IsNotfound, want: true},
		{name: "not found false", arg: NewAborted("foo"), isFunc: IsNotfound, want: false},
		{name: "already exists", arg: NewAlreadyExists("foo"), isFunc: IsAlreadyExists, want: true},
		{name: "internal", arg: NewInternal("foo"), isFunc: IsInternal, want: true},
		{name: "worker error", arg: NewInternal("foo"), isFunc: IsWorkerError, want: true},
		{name: "unknown", arg: NewUnknown("foo"), isFunc: IsUnknown, want: true},
		{name: "invalid argument", arg: NewInvalidArgument("foo"), isFunc: IsInvalidArgument, want: true},
		{name: "permission denied", arg: NewPermissionDenied("foo"), isFunc: IsPermissionDenied, want: true},
		{name: "server error: internal", arg: NewInternal("foo"), isFunc: IsServerError, want: true},
		{name: "server error: unknown", arg: NewUnknown("foo"), isFunc: IsServerError, want: true},
		{name: "aborted", arg: NewAborted("foo"), isFunc: IsAborted, want: true},
		{name: "cancelled", arg: &Error{Code: CodeCancelled}, isFunc: IsCancelled, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := tt.isFunc(tt.arg)
			require.Equal(t, tt.want, got)
		})
	}
}
