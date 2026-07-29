package pool

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func TestPreservesOrder(t *testing.T) {
	in := make([]int, 100)
	for i := range in {
		in[i] = i
	}

	got, err := Map(context.Background(), 8, in, func(_ context.Context, v int) (string, error) {
		// Random delays so completion order != input order.
		time.Sleep(time.Duration(rand.Intn(3)) * time.Millisecond)
		return fmt.Sprintf("v%d", v), nil
	})
	if err != nil {
		t.Fatalf("Map returned error: %v", err)
	}
	if len(got) != len(in) {
		t.Fatalf("len(results) = %d, want %d", len(got), len(in))
	}
	for i := range in {
		if want := fmt.Sprintf("v%d", i); got[i] != want {
			t.Fatalf("results[%d] = %q, want %q (order not preserved)", i, got[i], want)
		}
	}
}

func TestEmptyInput(t *testing.T) {
	called := false
	got, err := Map(context.Background(), 4, []int{}, func(_ context.Context, v int) (int, error) {
		called = true
		return v, nil
	})
	if err != nil {
		t.Fatalf("Map on empty input returned error: %v", err)
	}
	if called {
		t.Fatal("fn was called for an empty input")
	}
	if got == nil || len(got) != 0 {
		t.Fatalf("Map on empty input = %v, want empty non-nil slice", got)
	}
}

func TestRespectsConcurrencyLimit(t *testing.T) {
	const workers = 4
	in := make([]int, 40)

	var cur, max atomic.Int64
	_, err := Map(context.Background(), workers, in, func(_ context.Context, _ int) (int, error) {
		n := cur.Add(1)
		for {
			m := max.Load()
			if n <= m || max.CompareAndSwap(m, n) {
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
		cur.Add(-1)
		return 0, nil
	})
	if err != nil {
		t.Fatalf("Map returned error: %v", err)
	}
	if got := max.Load(); got > workers {
		t.Fatalf("peak concurrency = %d, want <= %d", got, workers)
	}
	if got := max.Load(); got < workers {
		t.Fatalf("peak concurrency = %d, want to actually reach %d (are you running serially?)", got, workers)
	}
}

func TestZeroWorkersTreatedAsOne(t *testing.T) {
	in := []int{1, 2, 3}
	got, err := Map(context.Background(), 0, in, func(_ context.Context, v int) (int, error) {
		return v * 2, nil
	})
	if err != nil {
		t.Fatalf("Map with workers=0 returned error: %v", err)
	}
	want := []int{2, 4, 6}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("results = %v, want %v", got, want)
		}
	}
}

var errBoom = errors.New("boom")

func TestFirstErrorIsReturned(t *testing.T) {
	in := make([]int, 50)
	for i := range in {
		in[i] = i
	}

	_, err := Map(context.Background(), 4, in, func(_ context.Context, v int) (int, error) {
		if v == 7 {
			return 0, errBoom
		}
		time.Sleep(time.Millisecond)
		return v, nil
	})
	if !errors.Is(err, errBoom) {
		t.Fatalf("Map error = %v, want %v", err, errBoom)
	}
}

func TestErrorCancelsInFlightWork(t *testing.T) {
	in := make([]int, 20)
	for i := range in {
		in[i] = i
	}

	var sawCancel atomic.Bool
	_, err := Map(context.Background(), 5, in, func(ctx context.Context, v int) (int, error) {
		if v == 0 {
			time.Sleep(20 * time.Millisecond)
			return 0, errBoom
		}
		select {
		case <-ctx.Done():
			sawCancel.Store(true)
			return 0, ctx.Err()
		case <-time.After(2 * time.Second):
			return v, nil
		}
	})
	if !errors.Is(err, errBoom) {
		t.Fatalf("Map error = %v, want %v", err, errBoom)
	}
	if !sawCancel.Load() {
		t.Fatal("in-flight calls were never cancelled after the first error")
	}
}

func TestAlreadyCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := Map(ctx, 4, []int{1, 2, 3}, func(ctx context.Context, v int) (int, error) {
		return v, nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Map with cancelled ctx = %v, want context.Canceled", err)
	}
}

func TestCancelMidFlight(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	in := make([]int, 20)

	go func() {
		time.Sleep(30 * time.Millisecond)
		cancel()
	}()
	defer cancel()

	start := time.Now()
	_, err := Map(ctx, 4, in, func(ctx context.Context, _ int) (int, error) {
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-time.After(5 * time.Second):
			return 0, nil
		}
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Map error = %v, want context.Canceled", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("Map took %v to notice cancellation, want prompt return", elapsed)
	}
}

func TestNoGoroutineLeak(t *testing.T) {
	// Run the whole surface a few times, then check we came back to baseline.
	run := func() {
		in := make([]int, 30)
		_, _ = Map(context.Background(), 4, in, func(_ context.Context, v int) (int, error) {
			return v, nil
		})
		_, _ = Map(context.Background(), 4, in, func(_ context.Context, v int) (int, error) {
			if v == 3 {
				return 0, errBoom
			}
			return v, nil
		})
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, _ = Map(ctx, 4, in, func(_ context.Context, v int) (int, error) { return v, nil })
	}

	run()
	runtime.GC()
	time.Sleep(50 * time.Millisecond)
	before := runtime.NumGoroutine()

	for i := 0; i < 20; i++ {
		run()
	}
	runtime.GC()
	time.Sleep(100 * time.Millisecond)

	if after := runtime.NumGoroutine(); after > before+5 {
		t.Fatalf("goroutines grew from %d to %d - Map is leaking", before, after)
	}
}
