# Distributed Systems Practice

Six distributed systems primitives written in Go, each with a test suite. Plus a theory
reference and a set of design prompts I use to practice reasoning out loud.

This is practice material, not a library. I built it to get hands on the primitives I
kept reading about but had never written myself. The code is the excuse to earn an
opinion about the tradeoffs.

## The six

| # | Primitive | What it forced me to learn |
|---|-----------|----------------------------|
| 01 | Token bucket rate limiter | Injectable clocks so time is testable, mutex discipline, backpressure |
| 02 | Consistent hash ring | Sharding, replica placement, and why `hash % N` falls apart when N changes |
| 03 | Bounded worker pool | Context cancellation, error propagation, not leaking goroutines |
| 04 | Vector clocks | Causality, detecting concurrent writes, conflict resolution |
| 05 | Bitcask style KV store | Log structured storage, crash recovery, CRC, torn writes |
| 06 | Raft leader election | Consensus, terms, quorums, split brain |

Raft leader election is the one worth reading. The rest build up to it.

Every implementation ends its doc comment with the questions the design actually raises,
the ones that start with "what happens when". Those matter more than the tests passing.

## Layout

```
theory/CHEATSHEET.md   CAP and PACELC, consistency models, clocks, replication,
                       consensus, delivery semantics, backpressure, latency
                       numbers, and a self test.

design/RUBRIC.md       A 45 minute design structure, what gets scored, and a
                       phrase bank.
design/PROMPTS.md      10 design prompts around fleet telemetry and distributed
                       energy systems, each with the numbers that matter, the
                       real decisions, and the curveballs.

exercises/             Stubs with the full test suites, so I can redo any of
                       them cold.
solutions/             My implementations, commented. Same tests.
```

Keeping the stubs next to the implementations is deliberate. Rewriting one from an empty
file six weeks later is the only way I know to tell whether I learned it or just typed
it.

## Running

```bash
cd solutions/06_election
go test ./... -race
```

The `-race` flag matters here. Most of these are concurrent and a pass without it does
not mean much.
