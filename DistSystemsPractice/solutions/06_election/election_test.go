package election

import (
	"testing"
	"time"
)

// waitFor polls cond every 20ms until it holds or the deadline passes.
func waitFor(t *testing.T, d time.Duration, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("timed out after %v waiting for: %s", d, what)
}

// alwaysFor asserts cond holds continuously for d.
func alwaysFor(t *testing.T, d time.Duration, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		if !cond() {
			t.Fatalf("condition stopped holding: %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func startCluster(t *testing.T, n int) *Cluster {
	t.Helper()
	c := NewCluster(n)
	c.Start()
	t.Cleanup(c.Stop)
	return c
}

func TestSingleNodeElectsItself(t *testing.T) {
	c := startCluster(t, 1)
	waitFor(t, 2*time.Second, "the only node to elect itself", func() bool {
		return len(c.Leaders()) == 1
	})
}

func TestElectsExactlyOneLeader(t *testing.T) {
	c := startCluster(t, 5)

	waitFor(t, 3*time.Second, "a leader to be elected", func() bool {
		return len(c.Leaders()) == 1
	})

	leader := c.Leaders()[0]
	term := c.Term(leader)

	// A stable cluster must not churn: the same leader, and no second one.
	alwaysFor(t, 1500*time.Millisecond, "exactly one stable leader", func() bool {
		ls := c.Leaders()
		return len(ls) == 1 && ls[0] == leader
	})

	if got := c.Term(leader); got != term {
		t.Fatalf("leader's term drifted from %d to %d while the cluster was healthy "+
			"(heartbeats are not suppressing follower elections)", term, got)
	}

	// Everyone else must be a follower, on the leader's term.
	for id := 0; id < 5; id++ {
		if id == leader {
			continue
		}
		if st := c.StateOf(id); st != Follower {
			t.Fatalf("node %d is %v, want Follower", id, st)
		}
		if got := c.Term(id); got != term {
			t.Fatalf("follower %d is on term %d, want %d", id, got, term)
		}
	}
}

func TestReelectsAfterLeaderIsPartitioned(t *testing.T) {
	c := startCluster(t, 5)

	waitFor(t, 3*time.Second, "an initial leader", func() bool {
		return len(c.Leaders()) == 1
	})
	old := c.Leaders()[0]
	oldTerm := c.Term(old)

	c.Disconnect(old)

	waitFor(t, 3*time.Second, "a new leader among the remaining majority", func() bool {
		ls := c.ConnectedLeaders()
		return len(ls) == 1 && ls[0] != old
	})

	newLeader := c.ConnectedLeaders()[0]
	if got := c.Term(newLeader); got <= oldTerm {
		t.Fatalf("new leader's term %d is not greater than the old leader's %d", got, oldTerm)
	}

	alwaysFor(t, time.Second, "exactly one connected leader", func() bool {
		return len(c.ConnectedLeaders()) == 1
	})
}

func TestNoLeaderWithoutQuorum(t *testing.T) {
	c := NewCluster(5)
	// Isolate 3 of 5 before anyone starts. Each isolated node is cut off from
	// everyone, so no group of 3 can reach each other: no majority exists.
	c.Disconnect(2)
	c.Disconnect(3)
	c.Disconnect(4)
	c.Start()
	t.Cleanup(c.Stop)

	alwaysFor(t, 2*time.Second, "no leader anywhere without a quorum", func() bool {
		return len(c.Leaders()) == 0
	})
}

func TestQuorumRecoversWhenPartitionHeals(t *testing.T) {
	c := NewCluster(5)
	c.Disconnect(2)
	c.Disconnect(3)
	c.Disconnect(4)
	c.Start()
	t.Cleanup(c.Stop)

	alwaysFor(t, time.Second, "no leader during the partition", func() bool {
		return len(c.Leaders()) == 0
	})

	c.Reconnect(2) // now {0,1,2} can see each other: a majority of 5

	waitFor(t, 3*time.Second, "a leader once quorum is restored", func() bool {
		return len(c.ConnectedLeaders()) == 1
	})
}

func TestOldLeaderStepsDownOnRejoin(t *testing.T) {
	c := startCluster(t, 5)

	waitFor(t, 3*time.Second, "an initial leader", func() bool {
		return len(c.Leaders()) == 1
	})
	old := c.Leaders()[0]

	c.Disconnect(old)
	waitFor(t, 3*time.Second, "a replacement leader", func() bool {
		ls := c.ConnectedLeaders()
		return len(ls) == 1 && ls[0] != old
	})
	newLeader := c.ConnectedLeaders()[0]

	// The isolated old leader still believes it is leader - it has no way to
	// know otherwise. That is correct Raft behaviour, not a bug.
	if st := c.StateOf(old); st != Leader {
		t.Logf("note: isolated old leader is %v (it usually stays Leader until it hears a higher term)", st)
	}

	c.Reconnect(old)

	waitFor(t, 3*time.Second, "the old leader to step down", func() bool {
		return c.StateOf(old) == Follower
	})
	if got := c.Term(old); got < c.Term(newLeader) {
		t.Fatalf("rejoined node is on term %d, want at least the new leader's %d", got, c.Term(newLeader))
	}
	alwaysFor(t, time.Second, "exactly one leader after the heal", func() bool {
		return len(c.Leaders()) == 1
	})
}

func TestRepeatedLeaderFailures(t *testing.T) {
	c := startCluster(t, 5)

	// Kill three leaders in a row. A 5-node cluster tolerates two failures,
	// so after the third disconnect only 2 nodes remain and elections stop.
	var downed []int
	for i := 0; i < 2; i++ {
		waitFor(t, 3*time.Second, "a leader", func() bool {
			return len(c.ConnectedLeaders()) == 1
		})
		l := c.ConnectedLeaders()[0]
		c.Disconnect(l)
		downed = append(downed, l)
	}

	waitFor(t, 3*time.Second, "a leader with the last 3 nodes", func() bool {
		return len(c.ConnectedLeaders()) == 1
	})

	// Take out one more: 2 of 5 left, no majority.
	c.Disconnect(c.ConnectedLeaders()[0])

	alwaysFor(t, 2*time.Second, "no connected leader below quorum", func() bool {
		return len(c.ConnectedLeaders()) == 0
	})

	// Bring the originals back and the cluster must recover.
	for _, id := range downed {
		c.Reconnect(id)
	}
	waitFor(t, 4*time.Second, "recovery once quorum returns", func() bool {
		return len(c.ConnectedLeaders()) == 1
	})
}
