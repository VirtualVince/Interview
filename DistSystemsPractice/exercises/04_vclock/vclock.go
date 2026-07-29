// Package vclock implements version vectors (vector clocks) for detecting
// causality and concurrent updates between replicas.
//
// # EXERCISE
//
// A vector clock is a map from replica ID to a counter. Replica R increments
// its own counter on every local event, and merges (pointwise max) whenever it
// receives state from another replica.
//
// Given two clocks a and b:
//
//	a == b            identical everywhere
//	a happened-before b   a[k] <= b[k] for all k, and a[k] < b[k] for some k
//	a happened-after b    the mirror of the above
//	a || b (concurrent)   neither dominates - a genuine write conflict
//
// The whole point is that fourth case. A last-write-wins timestamp *cannot*
// tell you a conflict happened; a vector clock can, which is why Dynamo,
// Riak and CRDT systems use them.
//
// Implement Tick, Merge, Compare, Clone and Descends.
// Run: go test ./exercises/04_vclock/
//
// Things the interviewer will probe once it works:
//   - The clock grows with every replica that ever touched the key. How do
//     you stop it growing forever? (Dotted version vectors, pruning.)
//   - What do you hand the client when you detect a conflict? (Siblings.)
//   - Why is a Lamport clock not enough here?
//   - When is a hybrid logical clock (HLC) the better tool?
package vclock

// Clock maps a replica ID to that replica's event counter. A missing key is
// implicitly zero.
type Clock map[string]uint64

// Ordering is the causal relationship between two clocks.
type Ordering int

const (
	Equal      Ordering = iota // identical
	Before                     // receiver happened-before the argument
	After                      // receiver happened-after the argument
	Concurrent                 // neither dominates: a conflict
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

// Tick returns a new Clock with node's counter incremented by one. It must not
// mutate the receiver. A nil receiver is valid and yields {node: 1}.
func (c Clock) Tick(node string) Clock {
	// TODO
	panic("not implemented")
}

// Merge returns a new Clock holding the pointwise maximum of c and other.
// It must not mutate either input.
func (c Clock) Merge(other Clock) Clock {
	// TODO
	panic("not implemented")
}

// Compare returns the causal ordering of c relative to other.
func (c Clock) Compare(other Clock) Ordering {
	// TODO
	panic("not implemented")
}

// Descends reports whether c is causally at least as recent as other, i.e.
// c[k] >= other[k] for every k. Equal clocks descend from each other.
// This is the check a replica runs to decide "can I safely overwrite?".
func (c Clock) Descends(other Clock) bool {
	// TODO
	panic("not implemented")
}

// Clone returns an independent copy. Cloning nil returns an empty non-nil Clock.
func (c Clock) Clone() Clock {
	// TODO
	panic("not implemented")
}
