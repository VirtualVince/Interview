package vclock

import "testing"

func TestTickDoesNotMutate(t *testing.T) {
	a := Clock{"n1": 1}
	b := a.Tick("n1")

	if a["n1"] != 1 {
		t.Fatalf("Tick mutated the receiver: %v", a)
	}
	if b["n1"] != 2 {
		t.Fatalf("Tick result = %v, want n1:2", b)
	}
}

func TestTickNewNodeAndNilClock(t *testing.T) {
	a := Clock{"n1": 5}.Tick("n2")
	if a["n1"] != 5 || a["n2"] != 1 {
		t.Fatalf("Tick on a new node = %v, want n1:5 n2:1", a)
	}

	var nilClock Clock
	got := nilClock.Tick("n1")
	if got == nil || got["n1"] != 1 {
		t.Fatalf("nil.Tick(n1) = %v, want n1:1", got)
	}
}

func TestMerge(t *testing.T) {
	a := Clock{"n1": 3, "n2": 1}
	b := Clock{"n2": 7, "n3": 2}

	got := a.Merge(b)
	want := Clock{"n1": 3, "n2": 7, "n3": 2}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("Merge = %v, want %v", got, want)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("Merge = %v, want %v", got, want)
	}

	// Inputs untouched.
	if a["n2"] != 1 || len(a) != 2 || b["n2"] != 7 || len(b) != 2 {
		t.Fatalf("Merge mutated an input: a=%v b=%v", a, b)
	}
}

func TestMergeIsCommutative(t *testing.T) {
	a := Clock{"n1": 3, "n2": 1}
	b := Clock{"n2": 7, "n3": 2}

	ab, ba := a.Merge(b), b.Merge(a)
	if ab.Compare(ba) != Equal {
		t.Fatalf("Merge not commutative: %v vs %v", ab, ba)
	}
}

func TestCompare(t *testing.T) {
	tests := []struct {
		name string
		a, b Clock
		want Ordering
	}{
		{"both empty", Clock{}, Clock{}, Equal},
		{"identical", Clock{"n1": 2, "n2": 3}, Clock{"n1": 2, "n2": 3}, Equal},
		{"explicit zero equals missing", Clock{"n1": 2, "n2": 0}, Clock{"n1": 2}, Equal},

		{"strictly earlier", Clock{"n1": 1}, Clock{"n1": 2}, Before},
		{"empty before non-empty", Clock{}, Clock{"n1": 1}, Before},
		{"subset is before", Clock{"n1": 2}, Clock{"n1": 2, "n2": 1}, Before},

		{"strictly later", Clock{"n1": 5}, Clock{"n1": 2}, After},
		{"superset is after", Clock{"n1": 2, "n2": 1}, Clock{"n1": 2}, After},

		{"classic conflict", Clock{"n1": 2, "n2": 1}, Clock{"n1": 1, "n2": 2}, Concurrent},
		{"disjoint replicas", Clock{"n1": 1}, Clock{"n2": 1}, Concurrent},
		{"partial overlap conflict", Clock{"n1": 3, "n2": 1}, Clock{"n1": 2, "n3": 1}, Concurrent},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.a.Compare(tc.b); got != tc.want {
				t.Fatalf("%v.Compare(%v) = %v, want %v", tc.a, tc.b, got, tc.want)
			}
			// The mirror must hold too.
			wantMirror := tc.want
			switch tc.want {
			case Before:
				wantMirror = After
			case After:
				wantMirror = Before
			}
			if got := tc.b.Compare(tc.a); got != wantMirror {
				t.Fatalf("%v.Compare(%v) = %v, want %v", tc.b, tc.a, got, wantMirror)
			}
		})
	}
}

func TestDescends(t *testing.T) {
	tests := []struct {
		a, b Clock
		want bool
	}{
		{Clock{"n1": 2}, Clock{"n1": 1}, true},
		{Clock{"n1": 2}, Clock{"n1": 2}, true},
		{Clock{"n1": 1}, Clock{"n1": 2}, false},
		{Clock{"n1": 2, "n2": 2}, Clock{"n1": 1}, true},
		{Clock{"n1": 2}, Clock{"n1": 2, "n2": 1}, false},
		{Clock{}, Clock{}, true},
	}
	for _, tc := range tests {
		if got := tc.a.Descends(tc.b); got != tc.want {
			t.Fatalf("%v.Descends(%v) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestClone(t *testing.T) {
	a := Clock{"n1": 1}
	c := a.Clone()
	c["n1"] = 99
	if a["n1"] != 1 {
		t.Fatalf("Clone shares state with the original: %v", a)
	}

	var nilClock Clock
	if got := nilClock.Clone(); got == nil {
		t.Fatal("nil.Clone() = nil, want empty non-nil Clock")
	}
}

// A three-replica story: a partition produces a real conflict, and merging
// after the heal resolves it.
func TestReplicationScenario(t *testing.T) {
	// All three replicas agree on the initial write, made by A.
	base := Clock{}.Tick("A")

	// Partition. B and C each accept a write they cannot tell the other about.
	b := base.Clone().Tick("B")
	c := base.Clone().Tick("C")

	if got := b.Compare(c); got != Concurrent {
		t.Fatalf("writes on either side of a partition compared as %v, want Concurrent", got)
	}
	if b.Descends(c) || c.Descends(b) {
		t.Fatal("neither side of a partition may descend from the other")
	}

	// Heal: merge the siblings and let A record the resolution.
	resolved := b.Merge(c).Tick("A")

	if !resolved.Descends(b) || !resolved.Descends(c) {
		t.Fatalf("resolved clock %v does not descend from both siblings %v %v", resolved, b, c)
	}
	if got := resolved.Compare(b); got != After {
		t.Fatalf("resolved.Compare(b) = %v, want After", got)
	}
	if resolved["A"] != 2 {
		t.Fatalf("resolved = %v, want A:2 after A records the resolution", resolved)
	}
}
