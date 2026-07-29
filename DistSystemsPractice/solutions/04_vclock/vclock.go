// Package vclock is the reference solution for exercise 04.
package vclock

import (
	"fmt"
	"sort"
	"strings"
)

// Clock maps a replica ID to that replica's event counter.
type Clock map[string]uint64

// Ordering is the causal relationship between two clocks.
type Ordering int

const (
	Equal Ordering = iota
	Before
	After
	Concurrent
)

func (o Ordering) String() string {
	switch o {
	case Equal:
		return "Equal"
	case Before:
		return "Before"
	case After:
		return "After"
	case Concurrent:
		return "Concurrent"
	}
	return "Unknown"
}

// Tick returns a copy with node's counter incremented.
func (c Clock) Tick(node string) Clock {
	out := c.Clone()
	out[node]++
	return out
}

// Merge returns the pointwise maximum of the two clocks.
func (c Clock) Merge(other Clock) Clock {
	out := c.Clone()
	for k, v := range other {
		if v > out[k] {
			out[k] = v
		}
	}
	return out
}

// Compare returns the causal ordering of c relative to other.
//
// One pass over the union of both key sets, tracking whether we ever saw c
// ahead and whether we ever saw c behind. A missing key reads as zero, which
// is what makes {"n1":2} and {"n1":2,"n2":0} equal.
//
//	ahead && behind -> Concurrent (a conflict: both replicas have updates
//	                   the other has not seen)
//	ahead           -> After
//	behind          -> Before
//	neither         -> Equal
func (c Clock) Compare(other Clock) Ordering {
	var ahead, behind bool

	for k, v := range c {
		switch o := other[k]; {
		case v > o:
			ahead = true
		case v < o:
			behind = true
		}
	}
	for k, v := range other {
		if _, seen := c[k]; seen {
			continue // already compared above
		}
		if v > 0 {
			behind = true
		}
	}

	switch {
	case ahead && behind:
		return Concurrent
	case ahead:
		return After
	case behind:
		return Before
	default:
		return Equal
	}
}

// Descends reports whether c is causally at least as recent as other.
func (c Clock) Descends(other Clock) bool {
	for k, v := range other {
		if c[k] < v {
			return false
		}
	}
	return true
}

// Clone returns an independent copy.
func (c Clock) Clone() Clock {
	out := make(Clock, len(c))
	for k, v := range c {
		out[k] = v
	}
	return out
}

// String renders the clock deterministically, which matters when you put it in
// a log line or a test failure message.
func (c Clock) String() string {
	keys := make([]string, 0, len(c))
	for k := range c {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	b.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "%s:%d", k, c[k])
	}
	b.WriteByte('}')
	return b.String()
}
