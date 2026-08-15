package retry_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/vol08/backoff"
	"example.com/vol08/budget"
	"example.com/vol08/classify"
	"example.com/vol08/retry"
)

func newBudget(t *testing.T, max int) *budget.Budget {
	t.Helper()
	b, err := budget.New(max, time.Hour, nil)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestSucceedsOnFirstAttempt(t *testing.T) {
	r := retry.Runner{Budget: newBudget(t, 3), Backoff: backoff.Constant{Interval: time.Millisecond}}
	res := r.Do(context.Background(), func(context.Context) error { return nil })
	if res.Err != nil {
		t.Fatalf("Err = %v, want nil", res.Err)
	}
	if res.Attempts != 1 {
		t.Fatalf("Attempts = %d, want 1", res.Attempts)
	}
	if len(res.History) != 0 {
		t.Fatalf("History has %d entries, want 0", len(res.History))
	}
}

func TestRetriesTransientFailuresThenSucceeds(t *testing.T) {
	calls := 0
	op := func(context.Context) error {
		calls++
		if calls <= 2 {
			return classify.Mark(errors.New("temporary outage"))
		}
		return nil
	}
	r := retry.Runner{Budget: newBudget(t, 5), Backoff: backoff.Constant{Interval: time.Millisecond}}
	res := r.Do(context.Background(), op)
	if res.Err != nil {
		t.Fatalf("Err = %v, want nil", res.Err)
	}
	if res.Attempts != 3 {
		t.Fatalf("Attempts = %d, want 3", res.Attempts)
	}
	if len(res.History) != 2 {
		t.Fatalf("History has %d entries, want 2", len(res.History))
	}
}

func TestValidationErrorFailsImmediately(t *testing.T) {
	calls := 0
	op := func(context.Context) error {
		calls++
		return &classify.ValidationError{Field: "amount", Message: "must be positive"}
	}
	r := retry.Runner{Budget: newBudget(t, 5), Backoff: backoff.Constant{Interval: time.Millisecond}}
	res := r.Do(context.Background(), op)
	if calls != 1 {
		t.Fatalf("op ran %d times, want exactly 1", calls)
	}
	var ve *classify.ValidationError
	if !errors.As(res.Err, &ve) {
		t.Fatalf("Err = %v, want a ValidationError", res.Err)
	}
	if res.Attempts != 1 {
		t.Fatalf("Attempts = %d, want 1", res.Attempts)
	}
}

func TestBudgetExhaustionReturnsClearError(t *testing.T) {
	op := func(context.Context) error { return classify.Mark(errors.New("still broken")) }
	r := retry.Runner{Budget: newBudget(t, 2), Backoff: backoff.Constant{Interval: time.Millisecond}}
	res := r.Do(context.Background(), op)
	if res.Attempts != 2 {
		t.Fatalf("Attempts = %d, want 2", res.Attempts)
	}
	if !errors.Is(res.Err, budget.ErrExhausted) {
		t.Fatalf("Err = %v, want it to wrap budget.ErrExhausted", res.Err)
	}
	if len(res.History) != 2 {
		t.Fatalf("History has %d entries, want 2", len(res.History))
	}
}

func TestSharedBudgetAcrossRuns(t *testing.T) {
	shared := newBudget(t, 3)
	r := retry.Runner{Budget: shared, Backoff: backoff.Constant{Interval: time.Millisecond}}

	calls := 0
	first := r.Do(context.Background(), func(context.Context) error {
		calls++
		if calls <= 2 {
			return classify.Mark(errors.New("flaky"))
		}
		return nil
	})
	if first.Err != nil || first.Attempts != 3 {
		t.Fatalf("first run: attempts=%d err=%v, want 3 and nil", first.Attempts, first.Err)
	}
	if got := shared.Remaining(); got != 0 {
		t.Fatalf("Remaining() = %d, want 0", got)
	}

	second := r.Do(context.Background(), func(context.Context) error { return nil })
	if second.Attempts != 0 {
		t.Fatalf("second run attempts = %d, want 0", second.Attempts)
	}
	if !errors.Is(second.Err, budget.ErrExhausted) {
		t.Fatalf("second run Err = %v, want it to wrap budget.ErrExhausted", second.Err)
	}
}

func TestContextCancelInterruptsBackoff(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	op := func(context.Context) error { return classify.Mark(errors.New("always failing")) }
	r := retry.Runner{Budget: newBudget(t, 10), Backoff: backoff.Constant{Interval: 5 * time.Second}}

	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	start := time.Now()
	res := r.Do(ctx, op)
	if !errors.Is(res.Err, context.Canceled) {
		t.Fatalf("Err = %v, want context.Canceled", res.Err)
	}
	if res.Attempts != 1 {
		t.Fatalf("Attempts = %d, want 1", res.Attempts)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("cancel did not interrupt the backoff promptly (took %s)", elapsed)
	}
}

func TestRunnerWithoutBudget(t *testing.T) {
	res := (retry.Runner{}).Do(context.Background(), func(context.Context) error { return nil })
	if res.Err == nil {
		t.Fatal("expected an error for a runner without a budget")
	}
	if res.Attempts != 0 {
		t.Fatalf("Attempts = %d, want 0", res.Attempts)
	}
}

// permanentByContract declares itself non-retryable through its Retryable()
// method. Such an error must stop the loop on the first failure rather than
// burning the whole budget.
type permanentByContract struct{ msg string }

func (e *permanentByContract) Error() string   { return e.msg }
func (e *permanentByContract) Retryable() bool { return false }

func TestSelfDeclaredPermanentStopsImmediately(t *testing.T) {
	calls := 0
	op := func(context.Context) error {
		calls++
		return &permanentByContract{msg: "permanent"}
	}
	r := retry.Runner{Budget: newBudget(t, 5), Backoff: backoff.Constant{Interval: time.Millisecond}}
	res := r.Do(context.Background(), op)
	if calls != 1 {
		t.Fatalf("op ran %d times, want exactly 1", calls)
	}
	if res.Attempts != 1 {
		t.Fatalf("Attempts = %d, want 1", res.Attempts)
	}
	var pe *permanentByContract
	if !errors.As(res.Err, &pe) {
		t.Fatalf("Err = %v, want the original permanent error", res.Err)
	}
	if errors.Is(res.Err, budget.ErrExhausted) {
		t.Fatalf("Err = %v, must not wrap budget.ErrExhausted", res.Err)
	}
	if len(res.History) != 1 {
		t.Fatalf("History has %d entries, want 1", len(res.History))
	}
}
