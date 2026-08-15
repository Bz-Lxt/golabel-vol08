// Command retrybudget simulates a flaky operation recovering under a shared
// retry budget and prints the outcome of every attempt.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"example.com/vol08/backoff"
	"example.com/vol08/budget"
	"example.com/vol08/classify"
	"example.com/vol08/retry"
)

func main() {
	fails := flag.Int("fails", 3, "number of simulated failures before the operation succeeds")
	maxAttempts := flag.Int("max", 5, "attempt budget per window")
	interval := flag.Duration("interval", 100*time.Millisecond, "delay between attempts")
	flag.Parse()

	b, err := budget.New(*maxAttempts, time.Minute, nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, "retrybudget:", err)
		os.Exit(2)
	}

	calls := 0
	op := func(context.Context) error {
		calls++
		if calls <= *fails {
			return classify.Mark(fmt.Errorf("simulated failure %d of %d", calls, *fails))
		}
		return nil
	}

	runner := retry.Runner{Budget: b, Backoff: backoff.Constant{Interval: *interval}}
	start := time.Now()
	res := runner.Do(context.Background(), op)
	elapsed := time.Since(start).Round(time.Millisecond)

	for i, aerr := range res.History {
		fmt.Printf("attempt %d failed: %v\n", i+1, aerr)
	}
	switch {
	case res.Err == nil:
		fmt.Printf("success after %d attempt(s) in %s\n", res.Attempts, elapsed)
	case errors.Is(res.Err, budget.ErrExhausted):
		fmt.Printf("budget exhausted after %d attempt(s): %v\n", res.Attempts, res.Err)
		os.Exit(1)
	default:
		fmt.Printf("gave up after %d attempt(s): %v\n", res.Attempts, res.Err)
		os.Exit(1)
	}
}
