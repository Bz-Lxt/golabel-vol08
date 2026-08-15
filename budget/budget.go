// Package budget provides a shared, period-scoped cap on retry attempts.
package budget

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// ErrExhausted is returned when no attempts remain in the current period.
var ErrExhausted = errors.New("retry budget exhausted")

// shanghai is the Asia/Shanghai timezone (GMT+8). A fixed zone keeps period
// boundaries deterministic and independent of system tzdata.
var shanghai = time.FixedZone("Asia/Shanghai", 8*60*60)

// Budget caps how many attempts may be made within a time window. A Budget
// may be shared by any number of operations and goroutines; the combined
// consumption never exceeds the per-window cap. The allowance is restored
// only when the clock crosses into a new window. Construct with New.
type Budget struct {
	mu        sync.Mutex
	max       int
	remaining int
	window    time.Duration
	now       func() time.Time
	period    time.Time
}

// New creates a Budget allowing max attempts per window. now supplies the
// current time and may be nil, in which case time.Now is used. Windows are
// anchored to midnight in the Asia/Shanghai timezone.
func New(max int, window time.Duration, now func() time.Time) (*Budget, error) {
	if max <= 0 {
		return nil, fmt.Errorf("budget: max attempts must be positive, got %d", max)
	}
	if window <= 0 {
		return nil, fmt.Errorf("budget: window must be positive, got %s", window)
	}
	if now == nil {
		now = time.Now
	}
	b := &Budget{max: max, remaining: max, window: window, now: now}
	b.period = b.currentPeriod()
	return b, nil
}

// Acquire consumes one attempt. It returns ErrExhausted when the allowance
// for the current period has been spent. Entering a new period restores the
// full allowance before the attempt is charged.
func (b *Budget) Acquire() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.roll()
	if b.remaining <= 0 {
		return ErrExhausted
	}
	b.remaining--
	return nil
}

// Remaining reports how many attempts are left in the current period. It
// restores the allowance first, so it reflects the current window even when
// no Acquire has happened since the period rolled over.
func (b *Budget) Remaining() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.roll()
	return b.remaining
}

// Max reports the per-period attempt cap.
func (b *Budget) Max() int { return b.max }

// roll restores the allowance when the current period differs from the one
// the budget was last charged against.
func (b *Budget) roll() {
	if p := b.currentPeriod(); !p.Equal(b.period) {
		b.period = p
		b.remaining = b.max
	}
}

// currentPeriod returns the start of the window containing now, with window
// boundaries anchored to the Asia/Shanghai timezone rather than UTC.
func (b *Budget) currentPeriod() time.Time {
	t := b.now().In(shanghai)
	_, offset := t.Zone()
	shift := time.Duration(offset) * time.Second
	return t.Add(shift).Truncate(b.window).Add(-shift)
}
