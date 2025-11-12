package errcode

import (
	"errors"
	"fmt"

	"google.golang.org/grpc/codes"
)

type Code int

const (
	CodeUnknown Code = iota
	CodeOK
	CodeInvalidArgument
	CodePermissionDenied
	CodeNotFound
	CodeForbidden
	CodeAlreadyExists
	CodeAborted
	CodeInternal
	CodeUnavailable
	CodeUnimplemented
	CodeCancelled
	CodeResourceExhausted
	CodeFailedPrecondition
	CodeDeadlineExceeded
)

func (c Code) String() string { //nolint: gocyclo,cyclop
	switch c {
	case CodeUnknown:
		return "Unknown"
	case CodeOK:
		return "OK"
	case CodeInvalidArgument:
		return "Invalid argument"
	case CodePermissionDenied:
		return "Permission Denied"
	case CodeNotFound:
		return "Not found"
	case CodeForbidden:
		return "Forbidden"
	case CodeAlreadyExists:
		return "Already exists"
	case CodeAborted:
		return "Aborted"
	case CodeInternal:
		return "Internal"
	case CodeUnavailable:
		return "Unavailable"
	case CodeUnimplemented:
		return "Unimplemented"
	case CodeCancelled:
		return "Cancelled"
	case CodeResourceExhausted:
		return "ResourceExhausted"
	case CodeFailedPrecondition:
		return "Failed precondition"
	case CodeDeadlineExceeded:
		return "Deadline exceeded"
	}
	return fmt.Sprintf("Unknown: %d", c)
}

func (c Code) grpcCode() codes.Code { //nolint:gocyclo,cyclop
	switch c {
	case CodeUnknown:
		return codes.Unknown
	case CodeOK:
		return codes.OK
	case CodeInvalidArgument:
		return codes.InvalidArgument
	case CodePermissionDenied:
		return codes.PermissionDenied
	case CodeNotFound:
		return codes.NotFound
	case CodeForbidden:
		return codes.PermissionDenied
	case CodeAlreadyExists:
		return codes.AlreadyExists
	case CodeAborted:
		return codes.Aborted
	case CodeInternal:
		return codes.Internal
	case CodeUnavailable:
		return codes.Unavailable
	case CodeUnimplemented:
		return codes.Unimplemented
	case CodeCancelled:
		return codes.Canceled
	case CodeResourceExhausted:
		return codes.ResourceExhausted
	case CodeFailedPrecondition:
		return codes.FailedPrecondition
	case CodeDeadlineExceeded:
		return codes.DeadlineExceeded
	}
	return codes.Unknown
}

func NewCode(err error) Code {
	if err == nil {
		return CodeUnknown
	}
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return CodeUnknown
}
