// Package election is the reference solution for exercise 06.
package election

import (
	"math/rand/v2"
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

const tickInterval = 10 * time.Millisecond

// Node is a single Raft participant.
type Node struct {
	id    int
	peers []int
	net   *Network

	electionMin       time.Duration
	electionMax       time.Duration
	heartbeatInterval time.Duration

	mu        sync.Mutex
	term      uint64
	votedFor  int // -1 for nobody
	state     State
	lastHeard time.Time     // last valid heartbeat, or the last vote we granted
	timeout   time.Duration // randomised, re-rolled every time the timer resets
	lastBeat  time.Time     // when we last broadcast, as leader

	stopCh   chan struct{}
	stopOnce sync.Once
	wg       sync.WaitGroup
}

func newNode(id int, peers []int, net *Network) *Node {
	n := &Node{
		id:                id,
		peers:             peers,
		net:               net,
		electionMin:       200 * time.Millisecond,
		electionMax:       400 * time.Millisecond,
		heartbeatInterval: 60 * time.Millisecond,
		votedFor:          -1,
		state:             Follower,
		stopCh:            make(chan struct{}),
	}
	n.lastHeard = time.Now()
	n.timeout = n.randomTimeout()
	return n
}

// randomTimeout is the heart of Raft's liveness. With identical timeouts every
// node campaigns at the same instant, every election splits the vote, and the
// cluster can livelock with no leader forever. Randomising lets one node reach
// its timeout first and win before the others wake up.
func (n *Node) randomTimeout() time.Duration {
	return n.electionMin + rand.N(n.electionMax-n.electionMin)
}

// Start launches the node's main loop.
func (n *Node) Start() {
	n.mu.Lock()
	n.lastHeard = time.Now()
	n.timeout = n.randomTimeout()
	n.mu.Unlock()

	n.wg.Add(1)
	go n.run()
}

// Stop halts the node and waits for its loop to exit.
func (n *Node) Stop() {
	n.stopOnce.Do(func() { close(n.stopCh) })
	n.wg.Wait()
}

// State returns the node's current term and role.
func (n *Node) State() (uint64, State) {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.term, n.state
}

// ID returns the node's id.
func (n *Node) ID() int { return n.id }

// run polls every tick and decides whether to campaign or to beat.
//
// A ticker rather than a resettable timer keeps the state machine trivial:
// every tick re-reads the current state under the lock, so a role change from
// an RPC handler takes effect within one tick with no timer bookkeeping.
func (n *Node) run() {
	defer n.wg.Done()

	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()

	for {
		select {
		case <-n.stopCh:
			return
		case <-ticker.C:
		}

		n.mu.Lock()
		if n.state == Leader {
			if time.Since(n.lastBeat) < n.heartbeatInterval {
				n.mu.Unlock()
				continue
			}
			n.lastBeat = time.Now()
			term := n.term
			n.mu.Unlock()
			// Unlocked before the RPC: the peer's handler takes its own
			// lock and may be calling back into us at the same moment.
			// Holding n.mu across an RPC is how you deadlock a cluster.
			n.broadcastHeartbeat(term)
			continue
		}

		if time.Since(n.lastHeard) < n.timeout {
			n.mu.Unlock()
			continue
		}
		n.mu.Unlock()
		n.startElection()
	}
}

// startElection promotes this node to Candidate and solicits votes in parallel.
func (n *Node) startElection() {
	n.mu.Lock()
	n.state = Candidate
	n.term++
	n.votedFor = n.id // a candidate always votes for itself
	n.lastHeard = time.Now()
	n.timeout = n.randomTimeout() // a failed election must not retry instantly
	term := n.term
	n.mu.Unlock()

	// Strict majority of the whole cluster, not of the reachable nodes.
	// Any two majorities of the same set must overlap in at least one node,
	// and that node will not vote twice in one term - which is exactly why
	// two leaders cannot coexist in a term.
	needed := (len(n.peers)+1)/2 + 1

	votes := 1 // our own
	if votes >= needed {
		n.mu.Lock()
		n.becomeLeaderLocked(term)
		n.mu.Unlock()
		return
	}

	// Votes are solicited concurrently. A serial loop would make election
	// latency the sum of every peer's RTT, including the timeouts of dead
	// ones, which in a real cluster means minutes of unavailability.
	for _, peer := range n.peers {
		go func(peer int) {
			reply, ok := n.net.RequestVote(n.id, peer, RequestVoteArgs{
				Term:        term,
				CandidateID: n.id,
			})
			if !ok {
				return // unreachable - indistinguishable from slow, so just drop it
			}

			n.mu.Lock()
			defer n.mu.Unlock()

			// Rule 5, on the reply path. Easy to forget here, and forgetting
			// it lets a stale candidate keep campaigning forever.
			if reply.Term > n.term {
				n.becomeFollowerLocked(reply.Term)
				return
			}
			// We may have moved on since sending: stepped down, or already
			// started a newer election. Votes for an old term are worthless.
			if n.state != Candidate || n.term != term {
				return
			}
			if !reply.VoteGranted {
				return
			}
			votes++ // safe: every increment happens under n.mu
			if votes >= needed {
				n.becomeLeaderLocked(term)
			}
		}(peer)
	}
}

// broadcastHeartbeat sends an empty AppendEntries to every peer.
func (n *Node) broadcastHeartbeat(term uint64) {
	for _, peer := range n.peers {
		go func(peer int) {
			reply, ok := n.net.AppendEntries(n.id, peer, AppendEntriesArgs{
				Term:     term,
				LeaderID: n.id,
			})
			if !ok {
				return
			}
			n.mu.Lock()
			defer n.mu.Unlock()
			// This is how a leader that was partitioned away learns it has
			// been replaced, the moment it can talk to anyone again.
			if reply.Term > n.term {
				n.becomeFollowerLocked(reply.Term)
			}
		}(peer)
	}
}

// handleRequestVote decides whether to grant our vote.
func (n *Node) handleRequestVote(args RequestVoteArgs) RequestVoteReply {
	n.mu.Lock()
	defer n.mu.Unlock()

	if args.Term > n.term {
		n.becomeFollowerLocked(args.Term)
	}

	reply := RequestVoteReply{Term: n.term}
	// One vote per node per term. votedFor must survive a restart in a real
	// implementation (persist term and votedFor before replying) or a
	// rebooted node can vote twice in one term and elect two leaders.
	if args.Term == n.term && (n.votedFor == -1 || n.votedFor == args.CandidateID) {
		n.votedFor = args.CandidateID
		reply.VoteGranted = true
		// Granting a vote resets our timer: someone is actively campaigning,
		// so piling on with our own candidacy only splits the vote.
		n.lastHeard = time.Now()
		n.timeout = n.randomTimeout()
	}
	return reply
}

// handleAppendEntries processes a leader's heartbeat.
func (n *Node) handleAppendEntries(args AppendEntriesArgs) AppendEntriesReply {
	n.mu.Lock()
	defer n.mu.Unlock()

	if args.Term > n.term {
		n.becomeFollowerLocked(args.Term)
	}

	reply := AppendEntriesReply{Term: n.term}
	if args.Term < n.term {
		// A stale leader. Reject, and hand back our term so it steps down.
		return reply
	}

	// Same term: this node is the legitimate leader. A candidate loses the
	// election here; a follower just resets its timer.
	n.state = Follower
	n.votedFor = args.LeaderID
	n.lastHeard = time.Now()
	n.timeout = n.randomTimeout()
	reply.Success = true
	return reply
}

func (n *Node) becomeFollowerLocked(term uint64) {
	n.term = term
	n.state = Follower
	n.votedFor = -1 // a new term means a fresh vote
	n.lastHeard = time.Now()
	n.timeout = n.randomTimeout()
}

// becomeLeaderLocked promotes a winning candidate. It re-checks the term
// because vote replies arrive concurrently and we may have already stepped
// down between sending the request and counting the reply.
func (n *Node) becomeLeaderLocked(term uint64) {
	if n.state != Candidate || n.term != term {
		return
	}
	n.state = Leader
	n.lastBeat = time.Time{} // zero => the next tick beats immediately,
	// which suppresses the followers' election timers before they fire
}
