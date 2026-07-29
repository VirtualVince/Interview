package election

// This file is PROVIDED - you do not need to change it. It is the simulated
// network and test harness. Your job is node.go.
//
// The network delivers RPCs as direct method calls with a small random delay,
// and lets a test isolate any node from every other node.

import (
	"math/rand/v2"
	"sync"
	"time"
)

// RequestVoteArgs is sent by a candidate soliciting votes.
type RequestVoteArgs struct {
	Term        uint64
	CandidateID int
}

// RequestVoteReply is the response to RequestVoteArgs.
type RequestVoteReply struct {
	Term        uint64 // the responder's current term, so a stale candidate learns it is stale
	VoteGranted bool
}

// AppendEntriesArgs is a leader's heartbeat. A real Raft would carry log
// entries here; leader election alone does not need them.
type AppendEntriesArgs struct {
	Term     uint64
	LeaderID int
}

// AppendEntriesReply is the response to AppendEntriesArgs.
type AppendEntriesReply struct {
	Term    uint64
	Success bool
}

// Network routes RPCs between nodes and can isolate any of them.
type Network struct {
	mu       sync.Mutex
	nodes    map[int]*Node
	down     map[int]bool
	minDelay time.Duration
	maxDelay time.Duration
}

func newNetwork() *Network {
	return &Network{
		nodes:    make(map[int]*Node),
		down:     make(map[int]bool),
		minDelay: 1 * time.Millisecond,
		maxDelay: 6 * time.Millisecond,
	}
}

func (net *Network) register(n *Node) {
	net.mu.Lock()
	defer net.mu.Unlock()
	net.nodes[n.id] = n
}

// route returns the target node, or ok=false if either endpoint is isolated.
func (net *Network) route(from, to int) (*Node, bool) {
	net.mu.Lock()
	defer net.mu.Unlock()
	if net.down[from] || net.down[to] {
		return nil, false
	}
	n, ok := net.nodes[to]
	return n, ok
}

func (net *Network) delay() {
	time.Sleep(net.minDelay + rand.N(net.maxDelay-net.minDelay))
}

// RequestVote performs an RPC. ok is false if the message (or its reply) was
// dropped because an endpoint was unreachable - exactly like a timeout in a
// real system. Note that "unreachable" is indistinguishable from "slow"; that
// ambiguity is the entire difficulty of distributed systems.
func (net *Network) RequestVote(from, to int, args RequestVoteArgs) (RequestVoteReply, bool) {
	target, ok := net.route(from, to)
	if !ok {
		return RequestVoteReply{}, false
	}
	net.delay()
	reply := target.handleRequestVote(args)
	net.delay()
	if _, ok := net.route(from, to); !ok {
		return RequestVoteReply{}, false // partitioned while the reply was in flight
	}
	return reply, true
}

// AppendEntries performs a heartbeat RPC. See RequestVote for the ok semantics.
func (net *Network) AppendEntries(from, to int, args AppendEntriesArgs) (AppendEntriesReply, bool) {
	target, ok := net.route(from, to)
	if !ok {
		return AppendEntriesReply{}, false
	}
	net.delay()
	reply := target.handleAppendEntries(args)
	net.delay()
	if _, ok := net.route(from, to); !ok {
		return AppendEntriesReply{}, false
	}
	return reply, true
}

// Cluster is a set of nodes wired to one simulated network.
type Cluster struct {
	net   *Network
	nodes []*Node
}

// NewCluster builds an n-node cluster with ids 0..n-1. Nothing runs until Start.
func NewCluster(n int) *Cluster {
	net := newNetwork()
	c := &Cluster{net: net}
	for id := 0; id < n; id++ {
		peers := make([]int, 0, n-1)
		for other := 0; other < n; other++ {
			if other != id {
				peers = append(peers, other)
			}
		}
		nd := newNode(id, peers, net)
		net.register(nd)
		c.nodes = append(c.nodes, nd)
	}
	return c
}

// Start runs every node's election loop.
func (c *Cluster) Start() {
	for _, n := range c.nodes {
		n.Start()
	}
}

// Stop halts every node. It is safe to call more than once.
func (c *Cluster) Stop() {
	for _, n := range c.nodes {
		n.Stop()
	}
}

// Disconnect isolates a node from every other node in both directions.
func (c *Cluster) Disconnect(id int) {
	c.net.mu.Lock()
	defer c.net.mu.Unlock()
	c.net.down[id] = true
}

// Reconnect undoes Disconnect.
func (c *Cluster) Reconnect(id int) {
	c.net.mu.Lock()
	defer c.net.mu.Unlock()
	delete(c.net.down, id)
}

// IsConnected reports whether a node can currently reach the network.
func (c *Cluster) IsConnected(id int) bool {
	c.net.mu.Lock()
	defer c.net.mu.Unlock()
	return !c.net.down[id]
}

// Leaders returns the ids of all nodes that currently believe they are leader,
// including isolated ones (an isolated leader does not know it lost the
// cluster until it hears a higher term).
func (c *Cluster) Leaders() []int {
	var out []int
	for _, n := range c.nodes {
		if _, st := n.State(); st == Leader {
			out = append(out, n.id)
		}
	}
	return out
}

// ConnectedLeaders returns the ids of nodes claiming leadership that are also
// reachable. This is the assertion a test usually wants.
func (c *Cluster) ConnectedLeaders() []int {
	var out []int
	for _, id := range c.Leaders() {
		if c.IsConnected(id) {
			out = append(out, id)
		}
	}
	return out
}

// Term returns a node's current term.
func (c *Cluster) Term(id int) uint64 {
	term, _ := c.nodes[id].State()
	return term
}

// StateOf returns a node's current role.
func (c *Cluster) StateOf(id int) State {
	_, st := c.nodes[id].State()
	return st
}
