// Package retry runs operations under a shared attempt budget, waiting with
// backoff between attempts and stopping early on permanent errors.
package retry

import (
	"context"
	"errors"
	"fmt"
	"time"

	"example.com/vol08/backoff"
	"example.com/vol08/budget"
	"example.com/vol08/classify"
	"example.com/vol08/history"
)

// Operation is a unit of work that may be attempted more than once.
type Operation func(ctx context.Context) error

// Runner combines a shared attempt budget with a backoff strategy. Several
// runners may point at the same budget; their combined attempts never exceed
// the budget.
type Runner struct {
	Budget  *budget.Budget
	Backoff backoff.Strategy
}

// Result summarizes a call to Do.
type Result struct {
	// Attempts is the number of times the operation actually ran.
	Attempts int
	// Err is nil when the operation succeeded. Otherwise it is the error
	// that ended the run: a non-retryable operation error, a context
	// error, or an error wrapping budget.ErrExhausted.
	Err error
	// History holds every error returned by the operation, oldest first,
	// as an independent copy.
	History []error
}

// Do runs op until it succeeds, the budget is exhausted, op returns a
// non-retryable error, or ctx is canceled. Between attempts it waits
// according to the backoff strategy, and a canceled context interrupts that
// wait immediately.
func (r Runner) Do(ctx context.Context, op Operation) Result {
	if r.Budget == nil {
		return Result{Err: errors.New("retry: runner has no budget")}
	}
	var h history.History
	attempts := 0
	for {
		if err := ctx.Err(); err != nil {
			return Result{Attempts: attempts, Err: err, History: h.Errors()}
		}
		if err := r.Budget.Acquire(); err != nil {
			return Result{
				Attempts: attempts,
				Err:      fmt.Errorf("cannot start attempt %d: %w", attempts+1, err),
				History:  h.Errors(),
			}
		}
		attempts++
		err := op(ctx)
		if err == nil {
			return Result{Attempts: attempts, History: h.Errors()}
		}
		h.Add(err)
		if !classify.IsRetryable(err) {
			return Result{Attempts: attempts, Err: err, History: h.Errors()}
		}
		var delay time.Duration
		if r.Backoff != nil {
			delay = r.Backoff.Delay(attempts + 1)
		}
		if werr := backoff.Wait(ctx, delay); werr != nil {
			return Result{Attempts: attempts, Err: werr, History: h.Errors()}
		}
	}
}
