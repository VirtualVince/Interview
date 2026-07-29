// Package consistenthash implements a hash ring with virtual nodes.
//
// # EXERCISE
//
// Consistent hashing maps both keys and nodes onto the same circular keyspace.
// A key belongs to the first node found walking clockwise from the key's hash.
// Adding or removing one node out of N only remaps ~1/N of the keys, instead of
// the ~all of them that naive `hash(key) % N` sharding would move.
//
// Virtual nodes ("replicas") fix load imbalance: each physical node is placed
// at `vnodes` positions around the ring rather than one, so the arc lengths
// average out.
//
// Implement New, Add, Remove, Get and GetN.
// Run: go test ./exercises/02_consistenthash/
//
// Things the interviewer will probe once it works:
//   - Why 100-200 vnodes and not 5, or 10000?
//   - What breaks if two servers compute a different ring (membership skew)?
//   - How does this differ from what Cassandra/DynamoDB actually do?
//   - Where does rendezvous (HRW) hashing beat this?
package consistenthash

// Ring is a consistent hash ring. It is not safe for concurrent mutation;
// assume a single writer, or wrap it. The zero value is not usable; call New.
type Ring struct {
	// TODO: add fields.
	//
	// You need: the vnode count, a sorted slice of vnode hash positions, a
	// map from position -> node name, and the set of node names currently
	// on the ring.
}

// New returns an empty ring that will place `vnodes` virtual nodes per
// physical node. If vnodes <= 0, use a sensible default (150).
func New(vnodes int) *Ring {
	// TODO
	return &Ring{}
}

// Add places one or more nodes onto the ring. Adding a node that is already
// present is a no-op for that node.
func (r *Ring) Add(nodes ...string) {
	// TODO
	panic("not implemented")
}

// Remove takes a node off the ring, removing all of its virtual nodes.
// Removing an absent node is a no-op.
func (r *Ring) Remove(node string) {
	// TODO
	panic("not implemented")
}

// Get returns the node owning `key`: the first vnode clockwise from
// hash(key), wrapping around the end of the ring. It returns "" if the ring
// is empty.
func (r *Ring) Get(key string) string {
	// TODO
	panic("not implemented")
}

// GetN returns up to n *distinct physical nodes* for key, in ring order
// starting from the owner. This is how you pick replicas for a write.
// If n exceeds the number of nodes on the ring, all nodes are returned.
// It returns nil if the ring is empty.
func (r *Ring) GetN(key string, n int) []string {
	// TODO
	panic("not implemented")
}

// Len returns the number of physical nodes on the ring.
func (r *Ring) Len() int {
	// TODO
	panic("not implemented")
}
