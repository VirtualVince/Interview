# System Design Prompts

These are **invented scenarios set in Tesla's problem domain** — fleet
telemetry, energy, charging, manufacturing, OTA. They are not descriptions of
Tesla's real internal architecture, and you should not claim otherwise in an
interview. Their value is that they exercise exactly the muscles those teams
care about: enormous write volume, intermittently connected devices, physical
consequences for getting it wrong, and safety-critical rollouts.

**How to use one:** set a 45-minute timer, work it standing at a whiteboard or
on paper, talking out loud, ideally recorded. *Then* read the "what a strong
answer covers" section — reading it first ruins the prompt. Score yourself with
`RUBRIC.md`.

---

## 1. Fleet telemetry ingestion

> Design the pipeline that ingests telemetry from 5 million vehicles. Each
> vehicle emits a batch of ~200 signals every 10 seconds while awake. Engineers
> need to query any single vehicle's recent history interactively, and run
> fleet-wide aggregate analyses over months of data.

**Numbers first.** 5M vehicles, say 30% awake at once = 1.5M × 1 batch/10s =
**150k batches/sec**. At ~2 KB per batch that's **300 MB/s** sustained, ~26 TB/day
raw. That number should immediately kill several architectures.

**The decisions that matter**
- **Partition key.** `vehicle_id` gives perfect single-vehicle query locality
  and even distribution. But it makes fleet-wide scans expensive. Do you dual
  write, or accept slow analytics? What about `(vehicle_id, time_bucket)` to
  bound partition size?
- **Two paths, not one.** Hot path (recent, low-latency, per-vehicle) vs cold
  path (columnar, object storage, batch). Say this explicitly.
- **Ingest buffer.** Kafka partitioned by `vehicle_id` so one vehicle's events
  stay ordered. How many partitions at 300 MB/s? What's your consumer lag alarm?
- **Downsampling and retention.** Full resolution for 7 days, 1-minute rollups
  for a year? What does that do to the storage bill?

**Curveballs to expect**
- "A car has been in a garage with no signal for three weeks and now uploads
  everything at once." (Late/out-of-order data, watermarks, backfill without
  starving live traffic.)
- "A firmware bug makes 200k cars emit 100× the normal rate." (Per-device quotas
  — see exercise 01 — plus shedding and isolation so one cohort can't starve the
  rest.)
- "Some of this is safety-relevant. Can you lose any?" (Now you need per-record
  durability and dedupe, and the cost model changes.)

---

## 2. Supercharger availability and reservations

> Design the service that shows real-time stall availability across ~60,000
> stalls and lets a driver reserve one, with in-car navigation routing to it.

Deliberately small in volume and hard in semantics — the inverse of #1. If you
reach for the big-data hammer here, you've misread it.

**The decisions that matter**
- Availability display is fine eventually consistent (a few seconds stale).
  Reservation is **not** — double-booking a stall is a physical problem. Two
  different consistency requirements in one system: say so, and use different
  mechanisms.
- Reservation is a lease with a TTL, not a permanent booking. What happens when
  the driver is late? When they never show?
- Geo-partitioning: a stall's data is only interesting near it, so partition by
  region and keep the write path local.
- Sites lose connectivity constantly. What does a site do when it can't reach
  the control plane — refuse charging, or fail open and reconcile later?
  (Fail open. Now justify it, and design the reconciliation.)

**Curveballs**
- "Ten cars route to the last free stall simultaneously." (Compare-and-swap on a
  single-key linearizable store; the whole reservation problem is one CAS.)
- "The reservation service is down. What happens?" (Graceful degradation to
  first-come-first-served — the chargers must keep working.)

---

## 3. OTA firmware rollout

> Design the system that ships a firmware update to millions of vehicles safely.

This is the one where operability *is* the design.

**The decisions that matter**
- **Staged rollout**: canary cohort → percentage ramp → full fleet, with
  automatic halt on a health-metric regression. What's the metric, and what's
  the threshold?
- **The kill switch must not depend on the thing being rolled out**, and must
  work when the fleet is already partially updated. Where does it live?
- Vehicles are offline for days or weeks. The rollout state machine has to
  tolerate a device that starts an update in week 1 and finishes in week 3.
- Content distribution: CDN, delta/binary-diff updates, resumable downloads over
  flaky LTE. Bandwidth cost is a real design constraint at fleet scale.
- **Every install is a two-phase problem**: download-and-verify, then apply
  under conditions (parked, charged, user-consented). A/B partitions so a failed
  apply rolls back to a known-good image.
- Signing and verification. The device must trust the payload, and the trust
  root can't be revoked by the same channel it protects.

**Curveballs**
- "0.1% of cars brick." (5,000 vehicles. Detection latency, halt, rollback,
  physical recovery. What alert catches it, and how fast?)
- "How do you know the rollout is healthy when the failure mode is a car that
  doesn't come back online to tell you?" (Absence of a signal is the signal —
  expected-check-in tracking, not error rates.)

---

## 4. Virtual power plant / energy dispatch

> Thousands of home batteries must respond to a grid dispatch signal within
> seconds, then report back what they actually delivered for settlement.

**The decisions that matter**
- **Command fan-out with a deadline.** Broadcasting to 50k devices in under 5
  seconds is a different problem from a request/response API. Tree fan-out,
  pre-established connections, or a pub/sub the devices already subscribe to.
- Commands must be idempotent and **fenced** — a stale command arriving late
  must be rejected by the device, not executed. (Cheatsheet §7.)
- Settlement data is money. That path needs durability and exactly-once
  *processing*, and it can be slow — decouple it entirely from the fast
  dispatch path.
- Partial success is the normal case. 5% of devices are offline at any moment.
  The system must dispatch a target *aggregate*, measure what it got, and
  re-dispatch to close the gap. This is a control loop, not an RPC.

**Curveballs**
- "The dispatch signal arrives twice." (Idempotency key on the dispatch, not on
  the individual device command.)
- "How do you avoid a thundering herd of 50k devices reporting at the same
  instant?" (Jittered reporting windows.)

---

## 5. Vehicle command routing ("summon", unlock, climate)

> A phone app sends a command to a specific vehicle. Design the path from app to
> car and back.

**The decisions that matter**
- The vehicle holds a long-lived connection (MQTT/WebSocket) to *some* edge
  gateway. The routing problem is: which one? A connection registry
  (`vehicle_id → gateway`) with a short TTL, or consistent hashing over gateways
  (exercise 02).
- **Commands are not idempotent by default.** "Unlock" is; "honk" isn't
  really; "start driving" absolutely isn't. Client-generated command IDs plus
  device-side dedupe.
- Ambiguous outcome: the command was delivered but the ack was lost. What does
  the app show the user? (Not "failed" — that invites a retry that
  double-executes. Show "unknown", and reconcile from vehicle state.)
- Authorisation on every command, with tokens that survive a vehicle being
  offline and being sold.

**Curveballs**
- "The gateway holding 200k connections dies." (Reconnect storm — jittered
  backoff, registry invalidation, connection rebalancing.)
- "The car is asleep." (Wake path, and the latency budget the user perceives.)

---

## 6. Manufacturing line event processing

> A factory line produces events for every part, station and test. Detect
> quality anomalies in near-real-time and provide a complete, auditable
> genealogy for any finished unit.

**The decisions that matter**
- Ordering matters here in a way it doesn't in #1: station events for one unit
  must be processed in order. Partition by unit id.
- Streaming windows and watermarks for anomaly detection; the same data lands in
  a durable store for genealogy queries.
- **The factory cannot stop because your cloud region is degraded.** Local-first
  processing with buffering and later reconciliation. This is an edge-computing
  argument, and it's the right one.
- Genealogy is a graph query (this unit ← these parts ← these batches). Consider
  what a recall query looks like: "every vehicle containing a cell from batch X."
  That query's shape should influence your storage choice.

---

## 7. Global fleet configuration service

> Push configuration and feature flags to millions of vehicles. A wrong value
> must be revertible in under a minute, fleet-wide.

**The decisions that matter**
- Config is read-mostly and tiny; the hard parts are propagation latency,
  revertibility, and correctness of targeting.
- Versioned, immutable config bundles with signed manifests. Devices poll or
  subscribe; polling with jitter is more robust than push at this scale, and
  degrades better.
- **The revert path must be faster and simpler than the apply path**, and must
  not depend on any component the bad config could have broken.
- Targeting (by model, region, firmware version, cohort) is where bugs live —
  a bad predicate is how you ship a config to the whole fleet instead of 1%.
  Dry-run and cohort-size preview before apply.

---

## 8. Distributed rate limiter

> Design a rate limiter for a public vehicle API used by third-party
> integrations. Per-key limits, enforced across 200 API servers in 3 regions.

The natural follow-up to exercise 01, and a very common "make it distributed"
escalation.

**The decisions that matter**
- Local-only limiting is 200× too permissive. Fully centralised is a round trip
  on every request and a single point of failure.
- The usual answer: **local token buckets with periodic reconciliation** against
  a shared store — each server takes a lease on a slice of the budget and
  refreshes asynchronously. Bounded overshoot, no per-request round trip. Name
  the overshoot bound.
- Redis with Lua for atomic check-and-decrement is the standard centralised
  build. What's your fallback when Redis is unreachable — fail open or closed?
  (For a rate limiter: fail open, with a conservative local limit. Justify it.)
- Cross-region: don't. Enforce per-region budgets and accept the sum, or accept
  a wildly stale global view.

---

## 9. Time-series storage engine

> Design the storage layer for vehicle signal data: heavy append, queries almost
> always "one vehicle, one signal range, one time range".

Pairs with exercise 05 — you'll have built a small version of this.

**The decisions that matter**
- LSM tree over B-tree: the workload is append-dominated, and you want
  sequential writes. Explain write amplification and the compaction tradeoff.
- Columnar layout + delta-of-delta timestamp encoding + XOR float compression
  (the Gorilla paper). 10× compression is normal here and it changes your cost
  model, so it's worth 60 seconds of the interview.
- Time-bucketed partitions make retention a metadata drop instead of a
  fleet-wide delete.
- Downsampling tiers, and which queries silently read a downsampled tier.

---

## 10. Open-ended: "here's an outage, debug it"

Not a design prompt but a common senior round, and rarely practised.

> Write latency p99 jumped from 20 ms to 4 seconds at 14:00. Error rate is
> normal. Deploys were frozen. Walk me through it.

Practise the *method*, out loud:
1. What changed at 14:00 — traffic, a dependency, a cron, a cert, a leader
   election, a config push?
2. Is it all traffic or a subset — one region, one shard, one key, one customer?
3. Where in the path — client, LB, app, dependency, storage? Follow the latency.
4. p99 only, or the whole distribution shifting? (p99-only smells like a hot
   key, GC, or one bad replica. Whole-distribution smells like a systemic
   resource limit.)
5. Errors normal + latency high = **queueing**, not failing. Little's Law: what
   grew, arrival rate or service time?

Strong candidates form a hypothesis, name the *one metric* that would confirm or
kill it, and move on. Weak ones list every possible cause without prioritising.
