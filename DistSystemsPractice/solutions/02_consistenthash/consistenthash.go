// Package consistenthash is the reference solution for exercise 02.
package consistenthash

import (
	"hash/crc32"
	"sort"
	"strconv"
)

const defaultVNodes = 150

// Ring is a consistent hash ring with virtual nodes.
type Ring struct {
	vnodes int
	sorted []uint32          // vnode positions, kept sorted for binary search
	owners map[uint32]string // position -> physical node
	nodes  map[string]bool   // physical node set
}

// New returns an empty ring placing `vnodes` virtual nodes per physical node.
func New(vnodes int) *Ring {
	if vnodes <= 0 {
		vnodes = defaultVNodes
	}
	return &Ring{
		vnodes: vnodes,
		owners: make(map[uint32]string),
		nodes:  make(map[string]bool),
	}
}

// hashKey maps an arbitrary string onto the ring.
//
// CRC32 is chosen for speed and for being in the standard library. It is not a
// cryptographic hash and it is not the best-distributed one - production
// systems reach for xxhash or murmur3. What matters is that every node in the
// fleet computes the *same* function; if two servers disagree about the hash,
// they disagree about ownership, and you get silent data loss.
func hashKey(s string) uint32 {
	return crc32.ChecksumIEEE([]byte(s))
}

// vnodeKey names the i'th virtual node of a physical node. The separator must
// be a character that cannot appear in a node name, or "node-1" vnode 0 and
// "node" vnode 10 could collide.
func vnodeKey(node string, i int) string {
	return node + "#" + strconv.Itoa(i)
}

// Add places nodes onto the ring.
func (r *Ring) Add(nodes ...string) {
	added := false
	for _, node := range nodes {
		if r.nodes[node] {
			continue // idempotent
		}
		r.nodes[node] = true
		added = true
		for i := 0; i < r.vnodes; i++ {
			h := hashKey(vnodeKey(node, i))
			// On a collision, first writer wins. With 32 bits and a few
			// thousand vnodes this is rare and costs at most a slightly
			// lopsided arc.
			if _, taken := r.owners[h]; taken {
				continue
			}
			r.owners[h] = node
			r.sorted = append(r.sorted, h)
		}
	}
	if added {
		sort.Slice(r.sorted, func(i, j int) bool { return r.sorted[i] < r.sorted[j] })
	}
}

// Remove takes a node and all of its virtual nodes off the ring.
func (r *Ring) Remove(node string) {
	if !r.nodes[node] {
		return
	}
	delete(r.nodes, node)

	kept := r.sorted[:0]
	for _, h := range r.sorted {
		if r.owners[h] == node {
			delete(r.owners, h)
			continue
		}
		kept = append(kept, h)
	}
	r.sorted = kept
}

// Get returns the node owning key: the first vnode clockwise from hash(key).
func (r *Ring) Get(key string) string {
	if len(r.sorted) == 0 {
		return ""
	}
	return r.owners[r.sorted[r.search(key)]]
}

// search returns the index of the first vnode at or after hash(key), wrapping
// to 0 when the key hashes past the last vnode. That wrap is what makes the
// keyspace a ring rather than a line.
func (r *Ring) search(key string) int {
	h := hashKey(key)
	i := sort.Search(len(r.sorted), func(i int) bool { return r.sorted[i] >= h })
	if i == len(r.sorted) {
		return 0
	}
	return i
}

// GetN returns up to n distinct physical nodes for key, in ring order starting
// from the primary owner. This is the replica set for a write.
//
// The loop walks vnodes, not nodes, and skips positions belonging to a
// physical node already chosen - otherwise all n "replicas" could land on the
// same machine and a single failure would take out every copy.
func (r *Ring) GetN(key string, n int) []string {
	if len(r.sorted) == 0 || n <= 0 {
		return nil
	}
	if n > len(r.nodes) {
		n = len(r.nodes)
	}

	out := make([]string, 0, n)
	seen := make(map[string]bool, n)
	start := r.search(key)

	for i := 0; i < len(r.sorted) && len(out) < n; i++ {
		node := r.owners[r.sorted[(start+i)%len(r.sorted)]]
		if seen[node] {
			continue
		}
		seen[node] = true
		out = append(out, node)
	}
	return out
}

// Len returns the number of physical nodes on the ring.
func (r *Ring) Len() int { return len(r.nodes) }
