// Package backoff computes delays between retry attempts and performs
// waits that respect context cancellation.
package backoff

import (
	"context"
	"time"
)

// Strategy returns how long to wait before the next attempt. attempt is
// 1-based: attempt 1 is the delay after the first failure.
type Strategy interface {
	Delay(attempt int) time.Duration
}

// Constant waits the same duration before every attempt.
type Constant struct {
	Interval time.Duration
}

// Delay implements Strategy.
func (c Constant) Delay(int) time.Duration { return c.Interval }

// Exponential grows the delay by Factor each attempt, starting from Base
// and capped at Max. A Max of zero means no cap, and a Factor below 1 is
// treated as 1 so the delay never shrinks.
type Exponential struct {
	Base   time.Duration
	Factor float64
	Max    time.Duration
}

// Delay implements Strategy.
func (e Exponential) Delay(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	factor := e.Factor
	if factor < 1 {
		factor = 1
	}
	d := float64(e.Base)
	for i := 1; i < attempt; i++ {
		d *= factor
		if e.Max > 0 && time.Duration(d) >= e.Max {
			return e.Max
		}
	}
	if e.Max > 0 && time.Duration(d) > e.Max {
		return e.Max
	}
	return time.Duration(d)
}

// Wait blocks for d or until ctx is done, whichever comes first. It returns
// ctx.Err() when the wait is interrupted by cancellation. A non-positive d
// returns immediately without waiting.
func Wait(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
