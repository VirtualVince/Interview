// Package ratelimiter is the reference solution for exercise 01.
package ratelimiter

import (
	"sync"
	"time"
)

// Limiter is a token bucket.
type Limiter struct {
	mu     sync.Mutex
	rate   float64   // tokens added per second
	burst  float64   // bucket capacity
	tokens float64   // tokens available as of `last`
	last   time.Time // when `tokens` was last recomputed
}

// New returns a Limiter refilling at ratePerSec, holding at most burst tokens.
func New(ratePerSec float64, burst int) *Limiter {
	return &Limiter{
		rate:   ratePerSec,
		burst:  float64(burst),
		tokens: float64(burst),
	}
}

// Allow reports whether one token is available right now, consuming it if so.
func (l *Limiter) Allow() bool { return l.AllowAt(time.Now(), 1) }

// AllowN reports whether n tokens are available right now, consuming them if so.
func (l *Limiter) AllowN(n int) bool { return l.AllowAt(time.Now(), n) }

// AllowAt reports whether n tokens are available as of `now`, consuming them
// if so. Safe for concurrent use.
func (l *Limiter) AllowAt(now time.Time, n int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.refillLocked(now)
	if l.tokens < float64(n) {
		return false // a denied request consumes nothing
	}
	l.tokens -= float64(n)
	return true
}

// Tokens returns the tokens available as of `now` without consuming any.
func (l *Limiter) Tokens(now time.Time) float64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.refillLocked(now)
	return l.tokens
}

// refillLocked advances the bucket to `now`.
//
// We store tokens as a float and recompute lazily rather than running a
// background ticker: no goroutine per limiter, and it works for fractional
// rates like "5 requests per minute".
//
// The `now.After(l.last)` guard handles a wall clock stepping backwards
// (an NTP correction, a VM restoring from a snapshot). Without it,
// now.Sub(l.last) is negative and we would silently *remove* tokens, which
// looks to callers like an unexplained outage. In production you would take
// this from a monotonic source; Go's time.Time carries a monotonic reading
// for exactly this reason, but it is lost across serialisation and across
// process boundaries, so the guard stays.
func (l *Limiter) refillLocked(now time.Time) {
	if l.last.IsZero() {
		l.last = now
		return
	}
	if !now.After(l.last) {
		return
	}
	l.tokens += now.Sub(l.last).Seconds() * l.rate
	if l.tokens > l.burst {
		l.tokens = l.burst // idle time does not bank credit forever
	}
	l.last = now
}
