// Package ratelimiter implements a thread-safe token bucket rate limiter.
//
// # EXERCISE
//
// A token bucket holds up to `burst` tokens and refills continuously at
// `ratePerSec` tokens/second. A request for n tokens succeeds only if at least
// n tokens are available, and consumes them.
//
// The clock is injected (AllowAt takes `now`) so the behaviour is testable
// without sleeping. This is the single most useful trick for testing anything
// time-based in a distributed system - do it in the interview too.
//
// Implement New and AllowAt. Run: go test ./exercises/01_ratelimiter/ -race
//
// Things the interviewer will probe once it works:
//   - Why float64 tokens rather than an integer counter?
//   - What happens if the wall clock jumps backwards (NTP correction)?
//   - How would you make this distributed across 50 API servers?
package ratelimiter

import "time"

// Limiter is a token bucket. The zero value is not usable; call New.
type Limiter struct {
	// TODO: add fields.
	//
	// You need: a mutex, the refill rate, the bucket capacity, the current
	// token count, and the timestamp the token count was last updated at.
}

// New returns a Limiter that refills at ratePerSec tokens per second and holds
// at most burst tokens. The bucket starts full.
func New(ratePerSec float64, burst int) *Limiter {
	// TODO
	return &Limiter{}
}

// Allow reports whether one token is available right now, consuming it if so.
func (l *Limiter) Allow() bool {
	return l.AllowAt(time.Now(), 1)
}

// AllowN reports whether n tokens are available right now, consuming them if so.
func (l *Limiter) AllowN(n int) bool {
	return l.AllowAt(time.Now(), n)
}

// AllowAt reports whether n tokens are available as of time `now`, consuming
// them if so. It must be safe for concurrent use.
//
// Refill rule: tokens += elapsed_seconds * rate, capped at burst.
// Time must never move backwards: if now is before the last update, do not
// refill (but still allow the request if tokens are available).
func (l *Limiter) AllowAt(now time.Time, n int) bool {
	// TODO
	panic("not implemented")
}

// Tokens returns the number of tokens available as of `now`, without
// consuming any. Useful for tests and for exposing a metric.
func (l *Limiter) Tokens(now time.Time) float64 {
	// TODO
	panic("not implemented")
}
