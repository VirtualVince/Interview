// Package pool implements bounded-concurrency fan-out/fan-in with context
// cancellation and first-error propagation.
//
// # EXERCISE
//
// This is the single most common "concurrency coding round" question, and the
// one most candidates get subtly wrong. The traps:
//
//   - Results must come back in *input order*, not completion order.
//   - At most `workers` calls to fn may be in flight at once.
//   - The first error must cancel the context passed to still-running calls,
//     so they can abandon their work instead of finishing pointlessly.
//   - No goroutine may leak after Map returns. Not one.
//   - No deadlock when the caller cancels mid-flight.
//
// Implement Map. Run: go test ./exercises/03_workerpool/ -race
//
// Things the interviewer will probe once it works:
//   - Why not just `errgroup.WithContext` + `SetLimit`? (Know the answer, and
//     know what it does under the hood.)
//   - How do you add per-item retry with backoff without breaking the limit?
//   - How would you stream results instead of collecting a slice?
package pool

import "context"

// Map applies fn to every element of in, running at most `workers` calls
// concurrently, and returns the results in the same order as the input.
//
// Semantics:
//   - workers <= 0 is treated as 1.
//   - If any call to fn returns an error, Map returns (nil, thatError) and
//     cancels the context handed to the remaining in-flight calls. If several
//     fail, any one of their errors may be returned.
//   - If ctx is cancelled, Map returns (nil, ctx.Err()).
//   - An empty input returns (empty non-nil slice, nil) without calling fn.
//   - Map must not return until every goroutine it started has exited.
//
// The ctx passed to fn is derived from the caller's ctx and is cancelled when
// Map returns or when the first error occurs, whichever is first.
func Map[T any, R any](
	ctx context.Context,
	workers int,
	in []T,
	fn func(context.Context, T) (R, error),
) ([]R, error) {
	// TODO
	panic("not implemented")
}
