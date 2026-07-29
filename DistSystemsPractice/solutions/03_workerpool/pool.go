// Package pool is the reference solution for exercise 03.
package pool

import (
	"context"
	"sync"
)

// Map applies fn to every element of in with bounded concurrency, preserving
// input order.
func Map[T any, R any](
	ctx context.Context,
	workers int,
	in []T,
	fn func(context.Context, T) (R, error),
) ([]R, error) {
	if workers <= 0 {
		workers = 1
	}
	out := make([]R, len(in))
	if len(in) == 0 {
		return out, nil
	}
	if workers > len(in) {
		workers = len(in) // no point starting idle workers
	}

	// Our own cancel serves two purposes: it stops in-flight work when one
	// call fails, and the deferred call guarantees every goroutine is
	// released on every exit path.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Writes to out[i] are safe without a lock: each index is written by
	// exactly one goroutine, and wg.Wait() below establishes the
	// happens-before edge for the read.
	work := make(chan int)
	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		firstErr error
	)

	// Feeder. The select on ctx.Done() is what stops this goroutine leaking
	// when the workers exit early: without it, the feeder blocks forever on
	// a send that nobody will ever receive.
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(work)
		for i := range in {
			select {
			case work <- i:
			case <-ctx.Done():
				return
			}
		}
	}()

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range work {
				r, err := fn(ctx, in[i])
				if err != nil {
					mu.Lock()
					if firstErr == nil {
						firstErr = err
						cancel() // tell everyone else to give up
					}
					mu.Unlock()
					return
				}
				out[i] = r
			}
		}()
	}

	wg.Wait() // no goroutine outlives this function

	if firstErr != nil {
		return nil, firstErr
	}
	// Distinguish "a call failed" from "the caller gave up". If the parent
	// context was cancelled we may have silently skipped items, so returning
	// a partial slice with a nil error would be a lie.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
