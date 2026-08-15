// Package classify decides whether an operation error deserves another attempt.
package classify

import (
	"errors"
	"fmt"
)

// ValidationError describes input that can never succeed no matter how many
// times the operation is retried.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed for %q: %s", e.Field, e.Message)
}

// retryable is implemented by errors that know whether they may be retried.
type retryable interface {
	Retryable() bool
}

// marked wraps an error to make it retryable.
type marked struct{ err error }

func (m marked) Error() string { return m.err.Error() }
func (m marked) Unwrap() error { return m.err }
func (m marked) Retryable() bool {
	return true
}

// Mark wraps err so that IsRetryable reports true for it. Mark(nil) returns
// nil. The wrapped error chain is preserved for errors.Is and errors.As.
func Mark(err error) error {
	if err == nil {
		return nil
	}
	return marked{err: err}
}

// IsRetryable reports whether err is worth retrying. A ValidationError is
// never retryable, even when wrapped inside an otherwise retryable error.
// Other errors are retryable only when marked with Mark or when they
// implement Retryable() bool and return true.
func IsRetryable(err error) bool {
	if err == nil {
		return false
	}
	var ve *ValidationError
	if errors.As(err, &ve) {
		return false
	}
	var r retryable
	if errors.As(err, &r) {
		return r.Retryable()
	}
	return false
}
