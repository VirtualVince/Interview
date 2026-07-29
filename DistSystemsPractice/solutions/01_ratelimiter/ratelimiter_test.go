package ratelimiter

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBurstThenDeny(t *testing.T) {
	l := New(10, 5)
	t0 := time.Now()

	for i := 0; i < 5; i++ {
		if !l.AllowAt(t0, 1) {
			t.Fatalf("request %d denied, want allowed (burst is 5)", i)
		}
	}
	if l.AllowAt(t0, 1) {
		t.Fatal("6th request allowed at the same instant, want denied")
	}
}

func TestRefill(t *testing.T) {
	l := New(10, 5) // 10/sec => one token per 100ms
	t0 := time.Now()
	for i := 0; i < 5; i++ {
		l.AllowAt(t0, 1)
	}

	if l.AllowAt(t0.Add(50*time.Millisecond), 1) {
		t.Fatal("allowed after 50ms, want denied (only 0.5 tokens refilled)")
	}
	if !l.AllowAt(t0.Add(150*time.Millisecond), 1) {
		t.Fatal("denied after 150ms, want allowed (1.5 tokens refilled)")
	}
}

func TestRefillIsCappedAtBurst(t *testing.T) {
	l := New(10, 5)
	t0 := time.Now()
	for i := 0; i < 5; i++ {
		l.AllowAt(t0, 1)
	}

	// Idle for an hour. The bucket must not accumulate 36000 tokens.
	later := t0.Add(time.Hour)
	for i := 0; i < 5; i++ {
		if !l.AllowAt(later, 1) {
			t.Fatalf("request %d after long idle denied, want allowed", i)
		}
	}
	if l.AllowAt(later, 1) {
		t.Fatal("bucket exceeded burst capacity after a long idle period")
	}
}

func TestAllowN(t *testing.T) {
	l := New(10, 5)
	t0 := time.Now()

	if l.AllowAt(t0, 6) {
		t.Fatal("AllowAt(6) on a 5-token bucket succeeded, want denied")
	}
	if !l.AllowAt(t0, 5) {
		t.Fatal("AllowAt(5) on a full 5-token bucket denied, want allowed")
	}
	if l.AllowAt(t0, 1) {
		t.Fatal("bucket should be empty")
	}
}

func TestPartialRequestDoesNotConsume(t *testing.T) {
	l := New(1, 3)
	t0 := time.Now()

	if l.AllowAt(t0, 10) {
		t.Fatal("oversized request allowed")
	}
	// A denied request must not have eaten any tokens.
	if got := l.Tokens(t0); got != 3 {
		t.Fatalf("Tokens after denied request = %v, want 3", got)
	}
}

func TestClockGoingBackwards(t *testing.T) {
	l := New(10, 5)
	t0 := time.Now()
	for i := 0; i < 5; i++ {
		l.AllowAt(t0, 1)
	}

	// NTP steps the clock back one second. We must not hand out free tokens,
	// and we must not panic or deadlock.
	if l.AllowAt(t0.Add(-time.Second), 1) {
		t.Fatal("clock moving backwards granted a token")
	}
	// Forward progress still works afterwards.
	if !l.AllowAt(t0.Add(200*time.Millisecond), 1) {
		t.Fatal("limiter broken after a backwards clock step")
	}
}

// Run with -race. With a frozen clock, exactly `burst` requests may succeed
// no matter how many goroutines race for them.
func TestConcurrentIsExact(t *testing.T) {
	const burst = 100
	l := New(1000, burst)
	t0 := time.Now()

	var allowed atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				if l.AllowAt(t0, 1) {
					allowed.Add(1)
				}
			}
		}()
	}
	wg.Wait()

	if got := allowed.Load(); got != burst {
		t.Fatalf("allowed %d requests, want exactly %d", got, burst)
	}
}
