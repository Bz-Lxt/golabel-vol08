package history_test

import (
	"errors"
	"testing"

	"example.com/vol08/history"
)

func TestAddLenAndLast(t *testing.T) {
	var h history.History
	if got := h.Last(); got != nil {
		t.Fatalf("empty Last() = %v, want nil", got)
	}
	first := errors.New("first")
	second := errors.New("second")
	h.Add(first)
	h.Add(second)
	if got := h.Len(); got != 2 {
		t.Fatalf("Len() = %d, want 2", got)
	}
	if got := h.Last(); !errors.Is(got, second) {
		t.Fatalf("Last() = %v, want %v", got, second)
	}
}

func TestAddNilIsIgnored(t *testing.T) {
	var h history.History
	h.Add(nil)
	if got := h.Len(); got != 0 {
		t.Fatalf("Len() = %d, want 0", got)
	}
}

func TestErrorsReturnsIndependentCopy(t *testing.T) {
	var h history.History
	original := errors.New("original")
	h.Add(original)
	h.Add(errors.New("other"))

	snapshot := h.Errors()
	snapshot[0] = errors.New("overwritten")

	fresh := h.Errors()
	if !errors.Is(fresh[0], original) {
		t.Fatalf("history mutated through returned slice: %v", fresh[0])
	}
	if len(fresh) != 2 {
		t.Fatalf("len(Errors()) = %d, want 2", len(fresh))
	}
}
