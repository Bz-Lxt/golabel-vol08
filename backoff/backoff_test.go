package backoff_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/vol08/backoff"
)

func TestConstantDelay(t *testing.T) {
	c := backoff.Constant{Interval: 25 * time.Millisecond}
	for attempt := 1; attempt <= 5; attempt++ {
		if got := c.Delay(attempt); got != 25*time.Millisecond {
			t.Fatalf("Delay(%d) = %s, want 25ms", attempt, got)
		}
	}
}

func TestExponentialGrowthAndCap(t *testing.T) {
	e := backoff.Exponential{Base: 100 * time.Millisecond, Factor: 2, Max: 250 * time.Millisecond}
	cases := []struct {
		attempt int
		want    time.Duration
	}{
		{1, 100 * time.Millisecond},
		{2, 200 * time.Millisecond},
		{3, 250 * time.Millisecond},
		{4, 250 * time.Millisecond},
	}
	for _, tc := range cases {
		if got := e.Delay(tc.attempt); got != tc.want {
			t.Errorf("Delay(%d) = %s, want %s", tc.attempt, got, tc.want)
		}
	}
}

func TestWaitCompletes(t *testing.T) {
	start := time.Now()
	if err := backoff.Wait(context.Background(), 10*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed < 10*time.Millisecond {
		t.Fatalf("Wait returned after %s, want at least 10ms", elapsed)
	}
}

func TestWaitInterruptedByCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	start := time.Now()
	err := backoff.Wait(ctx, 5*time.Second)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("cancel did not interrupt the wait promptly (took %s)", elapsed)
	}
}

func TestWaitZeroDelay(t *testing.T) {
	if err := backoff.Wait(context.Background(), 0); err != nil {
		t.Fatal(err)
	}
}
