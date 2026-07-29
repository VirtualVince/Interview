# Distributed Systems Interview Prep

A 12-day sprint for a distributed systems engineer role, in Go.

## Read this first

You said all four areas are weak and you have under two weeks. You cannot fix
all four. Trying to will leave you mediocre at each. So this plan is
deliberately lopsided:

| Area | Share of your time | Why |
|---|---|---|
| **System design** | ~40% | The highest-weight round, and the one that improves fastest with deliberate practice. Biggest return per hour. |
| **Theory** | ~25% | Cheap to cram, and it's what makes your design answers sound senior instead of pattern-matched. Multiplies the design work. |
| **Coding** | ~25% | You need to be *solid*, not spectacular. Concurrency-flavoured problems, not hard graph algorithms. |
| **Infra breadth** | ~10% | Deepest hole, and the one you genuinely cannot fill in 12 days. Target: speak about Kafka/gRPC/K8s accurately and admit the edges. |

**Practical infra is the one to sacrifice.** Hands-on Kafka/K8s experience takes
months. What you can do in 12 days is learn the mental model well enough to
reason about it correctly and be honest about your depth. Interviewers respect
"I've read the design and can reason about partitions and consumer groups, but
I haven't operated a cluster at scale" far more than bluffing that collapses on
the second follow-up.

**One hard rule: do not skip the spoken practice.** Talking through a design out
loud is uncomfortable and it is the entire skill being tested. Reading about
system design does roughly nothing for your score.

## What's here

```
theory/CHEATSHEET.md    Dense reference: CAP/PACELC, consistency models,
                        clocks, replication, consensus, delivery semantics,
                        backpressure, latency numbers, a 10-question self-test.

design/RUBRIC.md        The 45-minute structure, what actually gets scored,
                        a self-scoring sheet, and a phrase bank.
design/PROMPTS.md       10 design prompts in Tesla's problem domain, each with
                        the numbers that matter, the real decisions, and the
                        curveballs to expect.

exercises/              Six Go exercises. Stubs with full test suites.
solutions/              Reference implementations, heavily commented. Same
                        tests. Diff yours against these when you're done.
```

Every exercise's doc comment ends with the follow-up questions an interviewer
would ask once your code works. Those are the point. The code is the excuse to
have earned an opinion about them.

| # | Exercise | Teaches |
|---|---|---|
| 01 | Token bucket rate limiter | Injectable clocks, mutex discipline, backpressure |
| 02 | Consistent hash ring | Sharding, replica placement, why `hash % N` fails |
| 03 | Bounded worker pool | Context cancellation, error propagation, goroutine leaks |
| 04 | Vector clocks | Causality, concurrent-write detection, conflict resolution |
| 05 | Bitcask-style KV store | Log-structured storage, crash recovery, CRC, torn writes |
| 06 | **Raft leader election** | Consensus, terms, quorums, split brain. Do this one. |

## Running things

```fish
go test ./exercises/01_ratelimiter/ -race -v     # work one exercise
go test ./exercises/... -race                    # everything
go test ./solutions/... -race                    # confirm the references pass

diff exercises/01_ratelimiter/ratelimiter.go solutions/01_ratelimiter/ratelimiter.go
```

Always use `-race` on 01, 03, 05 and 06. A concurrency bug that only shows up
under load is exactly the bug an interviewer will ask you to find.

## The 12-day plan

Roughly 2.5–3 hours a day, more on the weekend. If a day slips, drop the coding
block, never the design block.

### Days 1–3: foundations

**Day 1** — Read `theory/CHEATSHEET.md` end to end (~40 min). Then exercise 01
(rate limiter) and exercise 03 (worker pool). Both are ~45 minutes each and get
you fluent in Go concurrency again. Finish by taking the §10 self-test cold and
writing down which questions you fumbled.

**Day 2** — Exercise 02 (consistent hashing) and exercise 04 (vector clocks).
Then your **first spoken design run**: prompt #8 (distributed rate limiter),
45 minutes, recorded. It's the easiest one and it connects to code you just
wrote. Score it with the rubric. It will be bad. That's the baseline.

**Day 3** — Exercise 05 (KV store). This is the longest one, 2–3 hours; the
crash-recovery cases are where the learning is. Re-read cheatsheet §7 (delivery
semantics) and §9 (numbers) before bed.

### Days 4–7: consensus and design volume

**Day 4** — Start exercise 06 (Raft leader election). Read the doc comment and
the Raft paper's section 5.2 first — it's six pages. Get `TestElectsExactlyOneLeader`
passing.

**Day 5** — Finish exercise 06: partition, failover and rejoin tests. Then read
the reference solution's comments carefully. When it passes, you can explain
consensus from experience rather than recall.

**Day 6** — Design prompt #1 (fleet telemetry), 45 minutes, spoken and recorded.
Score it. Then re-do the *same* prompt immediately with the rubric open. The
second pass is where the structure gets internalised.

**Day 7** — Design prompts #3 (OTA rollout) and #4 (VPP dispatch), 45 minutes
each. These two are the most domain-relevant. Between them, review cheatsheet
§7–8; both prompts hinge on idempotency, fencing and backpressure.

### Days 8–10: breadth and repetition

**Day 8** — Infra day, the only one. Don't try to install a cluster; learn the
models. For each of Kafka, gRPC and Kubernetes, write half a page from memory
covering: what problem it solves, its core abstraction, one thing it's bad at,
and one failure mode. Then check yourself against the docs. Specifically know
Kafka partitions/consumer groups/offsets/rebalancing, gRPC streaming and
deadline propagation, and K8s readiness-vs-liveness probes.

**Day 9** — Design prompts #2 (Supercharger reservations) and #9 (time-series
storage). #2 is the consistency-reasoning one; #9 lets you reuse exercise 05.

**Day 10** — Coding day. Re-solve exercises 01 and 03 from a blank file, timed,
45 minutes each. Then two or three medium LeetCode problems on hash maps,
heaps and two-pointers — enough to keep the reflex, not enough to eat the week.
Practise narrating while you type; silent coding scores badly.

### Days 11–12: consolidation

**Day 11** — Design prompts #5 (command routing) and #7 (fleet config), spoken.
By now you should be scoring 4+ on the rubric. Then work prompt #10 — the
debugging round — out loud; almost nobody practises this and it's a
differentiator.

**Day 12** — No new material. Re-take the cheatsheet self-test cold. Re-read
your own recordings' scores and fix the single lowest-scoring rubric row.
Prepare your questions for them and two stories about systems you've built,
each with a concrete failure you handled and what you changed afterwards.

## Two weak spots this plan won't fix, so plan around them

1. **Operational depth.** Have an honest sentence ready: what you've operated,
   at what scale, and what you've only read about. Deliver it without apology.
2. **Fleet/embedded intuition.** The prompts here build some, but if you've only
   worked on request/response web services, the "device is offline for three
   weeks and the consequences are physical" mindset is genuinely new. Reread
   prompts #3 and #4 — that framing is the difference.

## If you only have three days

Cheatsheet, exercise 06, and design prompts #1, #3 and #4 spoken and recorded.
Nothing else.
