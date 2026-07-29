# Distributed Systems Cheatsheet

Dense on purpose. Read it daily; the goal is recall under pressure, not
comprehension on first pass. Anything you can't explain out loud in 30 seconds
isn't yours yet.

---

## 1. The two failures everything else derives from

1. **You cannot tell a slow node from a dead one.** Every timeout is a guess.
   This is why failure detectors are *suspicion* mechanisms, why fencing tokens
   exist, and why "just retry" creates duplicates.
2. **The network can partition, and both sides keep running.** Both halves
   believe they're the survivors. Split brain is the default outcome unless you
   design against it.

Almost every question in a distributed systems interview is one of these two
wearing a costume.

---

## 2. CAP, correctly

CAP says: **during a network partition**, you choose between consistency and
availability. That's it.

- It says nothing about normal operation. "We're an AP system" is not a licence
  to be inconsistent when the network is fine.
- **C** in CAP is linearizability, not ACID's C.
- **A** means *every* non-failing node answers. A system that serves reads from
  a majority partition and errors in the minority is CP, not AP.

**PACELC** is the version worth quoting: *if* **P**artition, choose **A** or
**C**; **E**lse, choose **L**atency or **C**onsistency. The "else" branch is
where you actually live 99.9% of the time, and it's where the real design
tension is: every synchronous replica you add to the write quorum is latency
you pay on every single write, partition or not.

Say "PACELC" in an interview and be ready to explain it. It's a cheap signal
that you've read past the blog posts.

---

## 3. Consistency models, strongest to weakest

| Model | Guarantee | Cost |
|---|---|---|
| **Linearizable** | Every op appears to take effect instantly at some point between invocation and response. There is one global timeline. | Consensus on every write; usually a read quorum or leader lease too. |
| **Sequential** | All nodes see the same order, but it need not match real time. | Cheaper than linearizable; rarely offered explicitly. |
| **Causal** | Ops that are causally related are seen in order everywhere. Concurrent ops may be seen in any order. | No coordination needed. The strongest model available under a partition. |
| **Read-your-writes / monotonic reads** | Per-session guarantees only. | Session stickiness or a client-held token. |
| **Eventual** | If writes stop, replicas converge. Says nothing about when, or what you read meanwhile. | Nearly free. |

Two things people get wrong:

- **Linearizability ≠ serializability.** Linearizability is about *single-object*
  real-time ordering. Serializability is about *multi-object transactions*
  being equivalent to some serial order. **Strict serializability** is both.
  Snapshot isolation is serializable-ish but permits write skew.
- **Eventual consistency is not a consistency model you can build on** without
  also specifying convergence (CRDTs) or conflict resolution (siblings, LWW).

---

## 4. Time and ordering

- **Wall clocks lie.** NTP drift, leap seconds, VM pauses, clocks stepping
  backwards. Never use `now()` for ordering across machines. LWW-by-timestamp
  silently drops writes when clocks skew.
- **Lamport clock**: a single counter. `a → b` implies `L(a) < L(b)`. The
  converse does *not* hold, so it can't detect concurrency. Gives total order
  (with node-id tiebreak), not causality.
- **Vector clock / version vector**: one counter per replica. Detects
  concurrency exactly. Cost: size grows with the number of writers. Fixes:
  dotted version vectors, pruning by last-seen time.
- **Hybrid Logical Clock (HLC)**: physical time in the high bits, logical
  counter in the low bits. Close to wall time (so it's human-readable and
  usable for TTLs) but never goes backwards and respects causality. This is
  what modern systems (CockroachDB, YugabyteDB) actually use.
- **TrueTime** (Spanner): expose clock *uncertainty* as an interval, then
  deliberately wait it out (`commit-wait`) so external consistency holds. Buys
  linearizability globally at the price of a few ms per commit and an atomic
  clock in every datacentre.

> Exercise 04 builds vector clocks. Do it before you try to explain them.

---

## 5. Replication

**Leader-based (primary/backup)**
- Writes go to one node, which orders them. Simple, and gives you a place to
  put linearizable reads.
- **Sync vs async replication** is the durability/latency dial. Async means a
  leader failover can lose acknowledged writes. Semi-sync (wait for 1 of N)
  is the usual compromise.
- Failover is the hard part: split brain, lost writes, and choosing a new
  leader that's sufficiently caught up.

**Quorum (Dynamo-style)**
- N replicas, W for a write, R for a read. `W + R > N` guarantees a read
  overlaps a write... **but only for a single key, and it is not
  linearizable** — concurrent writes, sloppy quorums, and hinted handoff all
  break it. Know this caveat; most candidates state `W+R>N` as if it were
  linearizability and get pushed on it.
- Read repair + anti-entropy (Merkle trees) fix divergence in the background.

**Multi-leader**
- Needed for multi-region writes or offline clients. Guarantees conflicts.
  Resolve with LWW (lossy), siblings (push it to the app), or CRDTs
  (automatic, but constrains your data types).

**CRDTs** — commutative, associative, idempotent merges, so replicas converge
regardless of order or duplication. G-Counter, PN-Counter, OR-Set, LWW-Register.
Great for counters, presence, collaborative text. Useless for "don't oversell
the last unit".

---

## 6. Consensus

**Raft** (know this one cold — see exercise 06)
- Three roles: Follower, Candidate, Leader. Terms are logical epochs.
- Election: randomised timeout → increment term → request votes → majority wins.
- Safety comes from two rules: **one vote per node per term**, and **any two
  majorities of the same set intersect**. Together they make two leaders in one
  term impossible.
- Log replication: leader appends, replicates, commits once a majority has
  persisted, then applies. Followers reject entries that don't match on
  `(prevLogIndex, prevLogTerm)`.
- The election restriction: a candidate can only win if its log is at least as
  up to date as the voter's. This is what stops a committed entry being lost.
- **Membership changes** need joint consensus or single-node-at-a-time changes,
  or you can transiently have two disjoint majorities.

**Paxos** — same guarantees, worse ergonomics. Multi-Paxos ≈ Raft. Know that
Raft was explicitly designed for understandability and that Paxos doesn't
specify a leader election or log structure.

**What consensus costs**: one RTT to a majority, minimum, for every decision.
This is why you don't put consensus on the hot path of a 1M-writes/sec
telemetry pipeline. You put it on the *control* plane (who is leader, what's the
shard map, what's the config) and keep the data plane coordination-free.

**FLP impossibility**: no deterministic consensus in an asynchronous system with
even one faulty process, *guaranteeing termination*. Real systems dodge it with
randomised timeouts (Raft) — they give up guaranteed termination, not safety.

---

## 7. Delivery semantics

- **At-most-once**: fire and forget. Fine for metrics you can lose.
- **At-least-once**: retry until acked. The default. **Guarantees duplicates.**
- **Exactly-once delivery is impossible.** Exactly-once *processing* is
  achievable: at-least-once delivery + idempotent consumers, or an atomic
  commit of (side effect + offset). Kafka's "exactly-once" is the latter, and
  only within Kafka.

**Idempotency is the workhorse.** Ways to get it:
- Natural idempotency (`SET x = 5`, not `INCREMENT x`).
- Idempotency key + a dedupe table with a TTL.
- Sequence numbers per producer, with the consumer tracking the high-water mark.
- Fencing tokens: a monotonically increasing token issued with the lock, which
  the storage layer *rejects* if it's stale. This is the fix for "the lock
  holder was GC-paused and woke up thinking it still held the lock" — a
  distributed lock without fencing is not a lock.

---

## 8. Failure detection and backpressure

- **Heartbeats + timeout**: simple, binary, and always wrong at the boundary.
- **Phi-accrual**: output a *suspicion level* from the distribution of recent
  heartbeat intervals, and let the caller pick a threshold. Used by Cassandra
  and Akka. Adapts to a network that's just gotten slower.
- **Gossip/SWIM**: scalable membership. Indirect probes cut false positives —
  before declaring a node dead, ask k other nodes to probe it too.

**Backpressure** — the thing that separates people who've run systems from
people who've read about them:
- Unbounded queues turn an overload into an OOM and convert a latency problem
  into a total outage. Bound every queue.
- **Load shedding beats queueing.** A request that will time out anyway should
  be rejected immediately; serving it wastes capacity you need for requests
  that can still succeed.
- **Retry storms**: naive retries multiply load exactly when you have least
  capacity. Need: exponential backoff, **jitter**, a **retry budget** (e.g. cap
  retries at 10% of traffic), and circuit breakers.
- **Little's Law**: `L = λW`. Concurrency = arrival rate × latency. If latency
  doubles at a fixed arrival rate, your in-flight count doubles — this is how
  thread pools and connection pools die.

---

## 9. Numbers to have in your head

Latency:
| Operation | Time |
|---|---|
| L1 cache reference | 1 ns |
| Main memory reference | 100 ns |
| SSD random read | 100 µs |
| Round trip within a datacentre | 0.5 ms |
| Disk seek (spinning) | 10 ms |
| Round trip US ↔ Europe | ~150 ms |

Capacity, per commodity server, order of magnitude:
- 10k–100k QPS for a simple in-memory service
- 1k–10k QPS hitting a database
- ~1 Gbps ≈ 125 MB/s of network
- Kafka: ~100 MB/s per partition, sequential

Back-of-envelope shortcuts:
- 86,400 s/day ≈ **10^5**. So 1 QPS ≈ 100k requests/day.
- 1M writes/day ≈ 12 QPS. 1B/day ≈ 12k QPS.
- Peak is typically **2–5×** average. Design for peak.
- 1 KB × 1M/day ≈ 1 GB/day ≈ 365 GB/year. Multiply by the replication factor.

---

## 10. Fast self-test

Cover the answers. If you hesitate, that's your study topic.

1. Why does `W + R > N` not give you linearizability?
2. What's the difference between linearizability and serializability?
3. Why must Raft's election timeout be randomised?
4. Why is a distributed lock without a fencing token unsafe?
5. What does an HLC give you that a Lamport clock doesn't?
6. Why can't you have exactly-once delivery, and what do you build instead?
7. When does a vector clock beat a last-write-wins timestamp?
8. What does adding a synchronous replica cost you when there is *no* partition?
9. Why is load shedding better than a bigger queue?
10. How do two majorities of the same set always intersect, and why does that matter?
