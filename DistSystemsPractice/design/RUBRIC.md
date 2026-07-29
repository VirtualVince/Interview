# System Design Round: Structure and Rubric

## The 45-minute skeleton

Keep a timer visible when you practise. Running out of time before you've said
anything about failure is the most common way strong engineers fail this round.

| Time | Phase | What you must produce |
|---|---|---|
| 0–5 min | **Scope** | Functional requirements, explicit non-goals, and the one or two qualities that dominate (latency? durability? cost?). Ask before assuming. |
| 5–10 min | **Numbers** | QPS (avg and peak), payload size, storage/day and /year, bandwidth. Write them on the board. Every later decision refers back to these. |
| 10–15 min | **API + data model** | The 3–5 calls that matter, and the primary key / partition key. Choosing the partition key *is* the design. |
| 15–30 min | **Architecture** | Boxes and arrows, then the write path end to end, then the read path. Say what each component is and why it's there. |
| 30–40 min | **Failure and scale** | What happens when each box dies. Where the bottleneck is at 10×. Hot keys. Backpressure. |
| 40–45 min | **Wrap** | Name your top 2 tradeoffs, what you'd measure, and what you'd do differently with more time. |

## The five things that actually get scored

1. **Requirements before solutions.** Jumping to Kafka in minute two reads as
   pattern-matching, not engineering. Ask what the consistency requirement is.
2. **Numbers that drive decisions.** Not "let's estimate for the sake of it" —
   the estimate must *change something*. "12k writes/sec at 2 KB is 24 MB/s;
   that's one Kafka partition's worth of throughput but we'll want 20 for
   consumer parallelism and headroom."
3. **Naming the tradeoff and then choosing.** Senior candidates say "I'll take
   X over Y because this workload cares more about Z; if that changed, I'd flip
   it." Junior candidates list options and don't commit. **Commit.**
4. **Failure as a first-class topic, unprompted.** Bring it up yourself. What
   happens on a partition, on a leader failure, on a poison message, on a
   deploy that doubles latency.
5. **Operability.** What you'd alert on (symptoms, not causes), how you'd roll
   this out, how you'd debug it at 3am. This is where fleet-scale roles are won
   — an OTA rollout you can't halt is a recall.

## Common failure modes to avoid

- **Buzzword soup.** Saying "we'll use Kafka, Cassandra, Redis, and K8s" without
  justifying any of them.
- **Ignoring the interviewer's steer.** If they ask "what if a vehicle is
  offline for a week?", that's the topic they're scoring. Go there.
- **Consistency hand-waving.** "It'll be eventually consistent" is not an
  answer. Eventually consistent *how* — what converges, what does a client see
  meanwhile, how are conflicts resolved?
- **Designing for 1000× when they asked for 10×.** Over-engineering is a
  negative signal.
- **Silence while thinking.** Narrate. "I'm weighing whether to put the dedupe
  at ingest or at the consumer..."

## Self-scoring sheet

Score each 1–5 after every practice run. Recordings are brutal and effective.

| Dimension | 1 | 3 | 5 |
|---|---|---|---|
| Scoping | Started designing immediately | Asked a few questions | Established requirements, non-goals, and the dominant quality attribute |
| Estimation | None | Numbers stated but unused | Numbers drove at least two concrete decisions |
| Data model | Vague | Schema given | Partition key chosen and defended; hot-key case addressed |
| Architecture | Boxes with no rationale | Reasonable, standard | Write and read paths traced end to end, each component justified |
| Failure handling | Only when prompted | Covered the obvious cases | Unprompted; covered partition, failover, poison data, retry storms |
| Tradeoffs | Listed, not chosen | Chose with weak reasons | Chose, justified against the requirements, named the conditions to reverse |
| Operability | Not mentioned | Mentioned monitoring | Specific SLOs, alerts, rollout and rollback strategy |
| Communication | Rambling or silent | Clear | Structured, signposted, drove the conversation |

**Target before the interview: 4+ on every row, twice in a row, on prompts you
haven't seen before.**

## A phrase bank for committing to a tradeoff

Steal these; the structure matters more than the words.

- "The dominant constraint here is X, so I'll optimise for that and accept Y."
- "I'd start with the simpler option and add Z only when the numbers force it —
  here's the metric that would force it."
- "That's a consistency-versus-availability call. For *this* data I'd choose
  availability, because a stale reading is better than no reading. For the
  *command* path I'd flip it — I'd rather reject than double-execute."
- "Two ways to do this; the difference only shows up under a partition, so let
  me walk through the partition case for each."
