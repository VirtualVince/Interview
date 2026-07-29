// Package election implements Raft leader election (Raft paper section 5.2)
// against a simulated network.
//
// # EXERCISE
//
// This is the highest-value exercise in the repo. Leader election is the part
// of consensus you will actually be asked about, and building it once means
// you stop reciting the Raft paper and start explaining it.
//
// Implement node.go. cluster.go and the tests are provided.
//
// The rules, in full - there are only six:
//
//  1. Every node starts as a Follower with term 0.
//  2. If a Follower or Candidate hears nothing from a leader for a randomised
//     election timeout, it becomes a Candidate: increment term, vote for
//     itself, and send RequestVote to every peer.
//  3. A node grants its vote if the candidate's term is >= its own AND it has
//     not already voted in that term. One vote per node per term. This is
//     what makes two leaders in one term impossible.
//  4. A Candidate that collects votes from a strict majority (including its
//     own) becomes Leader and immediately starts sending heartbeats.
//  5. Any node that sees a term higher than its own - in a request OR in a
//     reply - immediately reverts to Follower and adopts that term. This one
//     rule is what makes the whole protocol safe. Apply it everywhere.
//  6. A Leader that receives a heartbeat from the same term steps down (it
//     cannot happen at the same term, but code defensively) and any node
//     receiving a valid heartbeat resets its election timer.
//
// The randomised election timeout in rule 2 is not an optimisation. With
// identical timeouts, every node campaigns simultaneously, splits the vote,
// and the cluster can fail to elect a leader indefinitely.
//
// Run: go test ./exercises/06_election/ -race
//
// Things the interviewer will probe once it works:
//   - Why does a majority guarantee at most one leader per term?
//   - What happens to a leader that is partitioned away? What does it do to
//     clients still talking to it? (Read the "stale read" problem - this is
//     why leader leases and ReadIndex exist.)
//   - How do election timeouts relate to your network's p99 RTT?
//   - Now add log replication. What does the leader need to track per peer?
package election

import (
	"sync"
	"time"
)

// State is a node's role in the current term.
type State int

const (
	Follower State = iota
	Candidate
	Leader
)

func (s State) String() string {
	switch s {
	case Follower:
		return "Follower"
	case Candidate:
		return "Candidate"
	case Leader:
		return "Leader"
	}
	return "Unknown"
}

// Node is a single Raft participant.
type Node struct {
	id    int
	peers []int
	net   *Network

	// Tuning. Election timeouts must be randomised in [electionMin, electionMax)
	// and comfortably larger than heartbeatInterval.
	electionMin       time.Duration
	electionMax       time.Duration
	heartbeatInterval time.Duration

	// TODO: add the mutable state, all guarded by mu.
	//
	// You need: term, votedFor (-1 for "nobody"), state, the time you last
	// heard from a leader or granted a vote, the current randomised timeout,
	// and the time you last sent a heartbeat.
	mu sync.Mutex

	// Lifecycle. Provided so cluster.go compiles; use them in Start/Stop.
	stopCh   chan struct{}
	stopOnce sync.Once
	wg       sync.WaitGroup
}

// newNode creates a node. It must not start any goroutines.
func newNode(id int, peers []int, net *Network) *Node {
	n := &Node{
		id:                id,
		peers:             peers,
		net:               net,
		electionMin:       200 * time.Millisecond,
		electionMax:       400 * time.Millisecond,
		heartbeatInterval: 60 * time.Millisecond,
		stopCh:            make(chan struct{}),
	}
	// TODO: initialise the mutable state.
	return n
}

// Start launches the node's main loop.
func (n *Node) Start() {
	// TODO: reset the election timer, then run the loop in a goroutine
	// tracked by n.wg.
	panic("not implemented")
}

// Stop halts the node and waits for its loop to exit. Safe to call repeatedly,
// and safe to call on a node that was never started.
func (n *Node) Stop() {
	// TODO
	panic("not implemented")
}

// State returns the node's current term and role.
func (n *Node) State() (uint64, State) {
	// TODO
	panic("not implemented")
}

// ID returns the node's id.
func (n *Node) ID() int { return n.id }

// run is the main loop. Tick every ~10ms and decide what to do:
// a Leader sends heartbeats on schedule; anyone else starts an election once
// its timeout has elapsed.
//
// Never hold n.mu while making an RPC - the target will try to take its own
// lock and may be calling back into you.
func (n *Node) run() {
	// TODO
	panic("not implemented")
}

// startElection promotes this node to Candidate for a new term and solicits
// votes from every peer in parallel.
func (n *Node) startElection() {
	// TODO
	panic("not implemented")
}

// broadcastHeartbeat sends an empty AppendEntries to every peer for `term`.
func (n *Node) broadcastHeartbeat(term uint64) {
	// TODO
	panic("not implemented")
}

// handleRequestVote is invoked by the network when a peer solicits our vote.
func (n *Node) handleRequestVote(args RequestVoteArgs) RequestVoteReply {
	// TODO
	panic("not implemented")
}

// handleAppendEntries is invoked by the network when a leader sends a heartbeat.
func (n *Node) handleAppendEntries(args AppendEntriesArgs) AppendEntriesReply {
	// TODO
	panic("not implemented")
}
