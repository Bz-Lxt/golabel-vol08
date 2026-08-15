package classify_test

import (
	"errors"
	"fmt"
	"testing"

	"example.com/vol08/classify"
)

func TestMarkedErrorIsRetryable(t *testing.T) {
	sentinel := errors.New("connection refused")
	err := classify.Mark(sentinel)
	if !classify.IsRetryable(err) {
		t.Fatal("marked error should be retryable")
	}
	if !errors.Is(err, sentinel) {
		t.Fatal("Mark should preserve the wrapped error chain")
	}
	if err.Error() != sentinel.Error() {
		t.Fatalf("Error() = %q, want %q", err.Error(), sentinel.Error())
	}
}

func TestValidationErrorIsNotRetryable(t *testing.T) {
	err := &classify.ValidationError{Field: "amount", Message: "must be positive"}
	if classify.IsRetryable(err) {
		t.Fatal("validation error must not be retryable")
	}
	wrapped := fmt.Errorf("create order: %w", err)
	if classify.IsRetryable(wrapped) {
		t.Fatal("wrapped validation error must not be retryable")
	}
	if classify.IsRetryable(classify.Mark(err)) {
		t.Fatal("validation error stays permanent even when marked")
	}
}

func TestPlainAndNilErrorsAreNotRetryable(t *testing.T) {
	if classify.IsRetryable(errors.New("boom")) {
		t.Fatal("unmarked error should not be retryable")
	}
	if classify.IsRetryable(nil) {
		t.Fatal("nil should not be retryable")
	}
	if classify.Mark(nil) != nil {
		t.Fatal("Mark(nil) should return nil")
	}
}

// selfReported implements Retryable() bool so an error type can declare its
// own retryability. This exercises the contract documented on IsRetryable:
// such errors are retryable only when Retryable() returns true.
type selfReported struct {
	msg       string
	retryable bool
}

func (e *selfReported) Error() string    { return e.msg }
func (e *selfReported) Retryable() bool  { return e.retryable }

func TestSelfReportedPermanentIsNotRetryable(t *testing.T) {
	err := &selfReported{msg: "permanent", retryable: false}
	if classify.IsRetryable(err) {
		t.Fatal("error with Retryable()==false must not be retryable")
	}
	// The verdict must hold even when wrapped.
	wrapped := fmt.Errorf("call failed: %w", err)
	if classify.IsRetryable(wrapped) {
		t.Fatal("wrapped error with Retryable()==false must not be retryable")
	}
}

func TestSelfReportedRetryableIsRetryable(t *testing.T) {
	err := &selfReported{msg: "transient", retryable: true}
	if !classify.IsRetryable(err) {
		t.Fatal("error with Retryable()==true should be retryable")
	}
}

func TestValidationErrorMessage(t *testing.T) {
	err := &classify.ValidationError{Field: "email", Message: "invalid format"}
	want := `validation failed for "email": invalid format`
	if err.Error() != want {
		t.Fatalf("Error() = %q, want %q", err.Error(), want)
	}
}
