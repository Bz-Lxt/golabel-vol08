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

func TestValidationErrorMessage(t *testing.T) {
	err := &classify.ValidationError{Field: "email", Message: "invalid format"}
	want := `validation failed for "email": invalid format`
	if err.Error() != want {
		t.Fatalf("Error() = %q, want %q", err.Error(), want)
	}
}
