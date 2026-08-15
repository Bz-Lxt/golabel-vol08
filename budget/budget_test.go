package budget_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"example.com/vol08/budget"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func TestNewRejectsInvalidArguments(t *testing.T) {
	if _, err := budget.New(0, time.Minute, nil); err == nil {
		t.Fatal("expected error for max=0")
	}
	if _, err := budget.New(3, 0, nil); err == nil {
		t.Fatal("expected error for window=0")
	}
}

func TestAcquireConsumesAllowance(t *testing.T) {
	b, err := budget.New(2, time.Hour, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Acquire(); err != nil {
		t.Fatalf("first acquire: %v", err)
	}
	if err := b.Acquire(); err != nil {
		t.Fatalf("second acquire: %v", err)
	}
	if err := b.Acquire(); !errors.Is(err, budget.ErrExhausted) {
		t.Fatalf("third acquire: got %v, want ErrExhausted", err)
	}
	if got := b.Remaining(); got != 0 {
		t.Fatalf("Remaining() = %d, want 0", got)
	}
	if got := b.Max(); got != 2 {
		t.Fatalf("Max() = %d, want 2", got)
	}
}

func TestNewPeriodRestoresAllowance(t *testing.T) {
	c := &clock{t: time.Date(2026, 8, 15, 10, 0, 0, 0, time.UTC)}
	b, err := budget.New(1, time.Hour, c.now)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Acquire(); err != nil {
		t.Fatal(err)
	}
	if err := b.Acquire(); !errors.Is(err, budget.ErrExhausted) {
		t.Fatalf("got %v, want ErrExhausted", err)
	}
	c.t = c.t.Add(2 * time.Hour)
	if err := b.Acquire(); err != nil {
		t.Fatalf("new period should restore allowance: %v", err)
	}
	if got := b.Remaining(); got != 0 {
		t.Fatalf("Remaining() = %d, want 0", got)
	}
}

func TestSamePeriodDoesNotRestoreAllowance(t *testing.T) {
	c := &clock{t: time.Date(2026, 8, 15, 10, 5, 0, 0, time.UTC)}
	b, err := budget.New(1, time.Hour, c.now)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Acquire(); err != nil {
		t.Fatal(err)
	}
	c.t = c.t.Add(30 * time.Minute)
	if err := b.Acquire(); !errors.Is(err, budget.ErrExhausted) {
		t.Fatalf("same period: got %v, want ErrExhausted", err)
	}
}

func TestDailyWindowAnchoredToShanghaiMidnight(t *testing.T) {
	// 2026-08-15 20:00 UTC is 2026-08-16 04:00 in Shanghai. A daily window
	// anchored to Shanghai midnight rolls over at 16:00 UTC, not 00:00 UTC.
	c := &clock{t: time.Date(2026, 8, 15, 20, 0, 0, 0, time.UTC)}
	b, err := budget.New(1, 24*time.Hour, c.now)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Acquire(); err != nil {
		t.Fatal(err)
	}
	c.t = time.Date(2026, 8, 16, 15, 59, 59, 0, time.UTC) // Shanghai 23:59:59
	if err := b.Acquire(); !errors.Is(err, budget.ErrExhausted) {
		t.Fatalf("before Shanghai midnight: got %v, want ErrExhausted", err)
	}
	c.t = time.Date(2026, 8, 16, 16, 0, 1, 0, time.UTC) // Shanghai 00:00:01 next day
	if err := b.Acquire(); err != nil {
		t.Fatalf("after Shanghai midnight: %v", err)
	}
}

func TestSharedBudgetNeverOverspends(t *testing.T) {
	const max = 50
	b, err := budget.New(max, time.Hour, nil)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	acquired := 0
	for i := 0; i < 4*max; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := b.Acquire(); err == nil {
				mu.Lock()
				acquired++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if acquired != max {
		t.Fatalf("acquired %d attempts, want exactly %d", acquired, max)
	}
	if got := b.Remaining(); got != 0 {
		t.Fatalf("Remaining() = %d, want 0", got)
	}
}
