package consistenthash

import (
	"fmt"
	"testing"
)

func keys(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("vehicle-%d/telemetry", i)
	}
	return out
}

func TestEmptyRing(t *testing.T) {
	r := New(100)
	if got := r.Get("anything"); got != "" {
		t.Fatalf("Get on empty ring = %q, want \"\"", got)
	}
	if got := r.GetN("anything", 3); got != nil {
		t.Fatalf("GetN on empty ring = %v, want nil", got)
	}
	if r.Len() != 0 {
		t.Fatalf("Len on empty ring = %d, want 0", r.Len())
	}
}

func TestSingleNodeOwnsEverything(t *testing.T) {
	r := New(100)
	r.Add("node-a")
	for _, k := range keys(500) {
		if got := r.Get(k); got != "node-a" {
			t.Fatalf("Get(%q) = %q, want node-a", k, got)
		}
	}
}

func TestDeterministic(t *testing.T) {
	a, b := New(100), New(100)
	a.Add("n1", "n2", "n3")
	// Different insertion order must produce the same ownership.
	b.Add("n3", "n1")
	b.Add("n2")

	for _, k := range keys(1000) {
		if a.Get(k) != b.Get(k) {
			t.Fatalf("rings disagree on %q: %q vs %q", k, a.Get(k), b.Get(k))
		}
	}
}

func TestAddIsIdempotent(t *testing.T) {
	r := New(50)
	r.Add("n1", "n2")
	before := map[string]string{}
	for _, k := range keys(200) {
		before[k] = r.Get(k)
	}

	r.Add("n1", "n2")
	if r.Len() != 2 {
		t.Fatalf("Len after duplicate Add = %d, want 2", r.Len())
	}
	for _, k := range keys(200) {
		if r.Get(k) != before[k] {
			t.Fatalf("duplicate Add changed ownership of %q", k)
		}
	}
}

func TestRemove(t *testing.T) {
	r := New(100)
	r.Add("n1", "n2", "n3")
	r.Remove("n2")

	if r.Len() != 2 {
		t.Fatalf("Len after Remove = %d, want 2", r.Len())
	}
	for _, k := range keys(500) {
		if got := r.Get(k); got == "n2" {
			t.Fatalf("Get(%q) returned removed node n2", k)
		}
	}
	r.Remove("nonexistent") // must not panic
	r.Remove("n1")
	r.Remove("n3")
	if got := r.Get("x"); got != "" {
		t.Fatalf("Get after removing all nodes = %q, want \"\"", got)
	}
}

func TestDistributionIsBalanced(t *testing.T) {
	r := New(200)
	nodes := []string{"n1", "n2", "n3", "n4"}
	r.Add(nodes...)

	const total = 100_000
	counts := map[string]int{}
	for i := 0; i < total; i++ {
		counts[r.Get(fmt.Sprintf("key-%d", i))]++
	}

	ideal := total / len(nodes)
	for _, n := range nodes {
		c := counts[n]
		// Generous bounds: 200 vnodes should land each node well inside these.
		if c < ideal*7/10 || c > ideal*13/10 {
			t.Fatalf("node %s got %d keys, want roughly %d (+/-30%%); counts=%v",
				n, c, ideal, counts)
		}
	}
}

func TestMinimalRemappingOnAdd(t *testing.T) {
	r := New(200)
	r.Add("n1", "n2", "n3", "n4")

	ks := keys(20_000)
	before := make([]string, len(ks))
	for i, k := range ks {
		before[i] = r.Get(k)
	}

	r.Add("n5")

	moved := 0
	for i, k := range ks {
		if r.Get(k) != before[i] {
			moved++
		}
	}
	// Ideal is 1/5 = 20%. Anything near 100% means you reimplemented
	// `hash % N`. Allow a wide margin for hash irregularity.
	frac := float64(moved) / float64(len(ks))
	if frac > 0.35 {
		t.Fatalf("adding a 5th node remapped %.1f%% of keys, want ~20%%", frac*100)
	}
	if frac < 0.05 {
		t.Fatalf("adding a node remapped only %.1f%% of keys - the new node is barely used", frac*100)
	}
}

func TestGetNReturnsDistinctNodes(t *testing.T) {
	r := New(200)
	r.Add("n1", "n2", "n3", "n4", "n5")

	for _, k := range keys(2000) {
		got := r.GetN(k, 3)
		if len(got) != 3 {
			t.Fatalf("GetN(%q, 3) returned %d nodes, want 3: %v", k, len(got), got)
		}
		seen := map[string]bool{}
		for _, n := range got {
			if seen[n] {
				t.Fatalf("GetN(%q, 3) returned duplicate node %q: %v", k, n, got)
			}
			seen[n] = true
		}
		// The first replica must be the primary owner.
		if got[0] != r.Get(k) {
			t.Fatalf("GetN(%q)[0] = %q, want Get() = %q", k, got[0], r.Get(k))
		}
	}
}

func TestGetNClampsToRingSize(t *testing.T) {
	r := New(100)
	r.Add("n1", "n2")

	got := r.GetN("some-key", 5)
	if len(got) != 2 {
		t.Fatalf("GetN(_, 5) on a 2-node ring returned %d nodes, want 2: %v", len(got), got)
	}
}
