package irmigrate

import (
	"context"
	"errors"
	"fmt"

	"github.com/yaklang/gorm/dbcatalog"
)

// Error reports a migration operation without including driver details.
type Error struct {
	Code      dbcatalog.ErrorCode
	Operation string
	cause     error
}

func (e *Error) Error() string { return fmt.Sprintf("irmigrate: %s (%s)", e.Code, e.Operation) }
func (e *Error) Unwrap() error { return e.cause }

func failure(code dbcatalog.ErrorCode, operation string) error {
	return &Error{Code: code, Operation: operation}
}

func databaseFailure(operation string, cause error) error {
	code := dbcatalog.DatabaseError
	switch {
	case errors.Is(cause, context.Canceled):
		code = dbcatalog.Canceled
	case errors.Is(cause, context.DeadlineExceeded):
		code = dbcatalog.DeadlineExceeded
	default:
		var state interface{ SQLState() string }
		if errors.As(cause, &state) && state.SQLState() == "42501" {
			code = dbcatalog.PermissionDenied
		}
	}
	return &Error{Code: code, Operation: operation, cause: cause}
}
