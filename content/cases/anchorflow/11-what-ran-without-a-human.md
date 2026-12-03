---
title: What ran without a human
part: Seeing and trusting the work
summary: One process ran the timed work. Its three loudest alerts fired 9,159 times on 8 subjects, and an audit, not an alert, found that Sentry had gone dark.
figure: How work that ran on its own reached a person: one process holds the clock, the checker posts to Discord, the reports go to Slack.
---
::brief

- **Problem.** Work had to happen when nobody was at a desk. By my account production, the department that made the company's clothes, worked out each morning by hand what to make, and management relied on me for every report [4].
- **What I built.** By my last day at the company (8 September), one Go process ran the timed work, with a leader lock so only one copy ran it [9]. Its alert checker, posting to Discord [6], grew to 27 checks [1].
- **Key decision.** A lock in one process, not a job platform: I removed a hosted one that carried exactly one job in production [23]. The cost was deploy overlap, two processes side by side at every deploy [8].
- **Result.** The three loudest alerts fired 9,159 times on 8 distinct subjects [2]. When Sentry, the service that collected the app's errors, stopped receiving events, no alert noticed; an audit on 1 September did [3].

At 02:10 UTC on 20 August, Sentry, the service that collected the app's errors, received its last event. Nothing said so. The alert checker kept posting to Discord, and the error tracker stayed dark until an audit on 1 September found it [3].

That checker was one of many things that ran with nobody at a desk. Most orders arrived just after midnight, and production needed to know by morning what apparel to make. Managers wanted to start the day knowing what had shipped and what could. Webhooks, the messages a store sends the moment something happens, such as a new order, went missing and stock counters drifted. By my last day all of that ran inside one Go process on a clock, and the people who needed the result found it in Slack. The alert checker grew to 27 checks [1], and its three loudest alerts fired 9,159 times on 8 distinct subjects [2]: a few stuck conditions repeating for weeks.

## Milestones

::timeline

| Date | Milestone |
|---|---|
| 2026-02-03 | Errors start going to Sentry [5] |
| 2026-05-10 | Leader lock in Redis: timed loops run on one process [9] |
| 2026-05-22 | First five threshold checks, every 5 minutes, posted to Discord [6] |
| 2026-07-15 | The Daily ships: 06:00 weekday report in Slack [13] |
| 2026-08-13 | Hosted job platform removed; the leader lock stays [23] |
| 2026-08-20 | Sentry stops receiving events, and nothing says so [3] |
| 2026-08-27 | Eighteen checks move to onset, doubling and recovery [24] |
| 2026-09-01 | Audit finds Sentry dark; 23 loops become one `leaderTickLoop` [3][15] |

## Before: a person was the scheduler

By my account, production worked out each morning by hand what to make ([chapter 7](../production-and-priority/)), and management relied on me to pull every report they wanted [4]. Nothing ran unless someone remembered to run it.

From 3 February errors went to Sentry [5]. Nothing watched for work that had quietly stopped. The first threshold checks arrived on 22 May, five of them, every 5 minutes, posted to a Discord channel [6].

## One process, one clock

The first background worker was a label queue, added on 3 February in a commit called "scale for 7k+ labels/day". By 27 March label creation lived elsewhere, the worker's job handler did nothing, and I deleted it [7].

From May the timed work multiplied. Railway, the platform the service was hosted on, "runs two processes side by side at every deploy" [8], so anything on a timer could run twice: two wallet top-ups, two copies of every alert. On 10 May I added a leader lock in Redis, the in-memory store that also held the job queues, so that a second replica could not run the timers twice. One process held it and kept refreshing it, and only the holder ran the timed loops. Queue consumers were left ungated on purpose, because taking a job off a Redis list is already exclusive [9].

By the handoff, the notes I left on 9 September for whoever ran AnchorFlow next, `internal/workers` held 44 Go files, a few of them helpers rather than workers [10], and the server started a few more loops of its own for the screens on the floor [11]. Some fired at a fixed hour: the midnight roster for production, every order line from the day before, at 00:05 [12], the Daily, a Slack report on yesterday and what could ship today, at 06:00 [13], an end-of-day wrap digest at 17:05 [14]. The rest swept, reconciled and checked every few minutes.

The lock only worked if every loop asked for it, and every loop carried its own hand-written copy of the same twelve lines: a ticker, a select, the leader check, the call [15]. On 1 September I found that a loop rebuilding a queue cache every 2 minutes, reading all 667,631 order items each pass, had shipped without the check [16]. That night I replaced 23 copies with one `leaderTickLoop` [15], 35 lines long [17], and the codebase came out 261 lines shorter [15].

The same night I fixed panics. A panic in a tick used to end its loop for the life of the process while the health check stayed green; I moved the recover inside the tick in 33 loops across 30 files, then in the last two [18]. Just after midnight I gated the two loops that never had been: the alert checker, and the carrier funder, which topped up the carrier wallet by reading a balance and then inserting a funding. It had made 23 funding events with no duplicate pair yet [8].

By the handoff every timed worker shared this loop: a ticker, the leader check that let only one copy run, and the call [33].

```go
func leaderTickLoop(ctx context.Context, name string, interval time.Duration, tick func(context.Context)) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			slog.Info(name + " stopping")
			return
		case <-t.C:
			if !leader.IsLeader() {
				continue
			}
			tick(ctx)
		}
	}
}
```

::figure

## The Daily and the digests

The first scheduled reports were smaller. From 5 June a digest at 17:05 on weekdays [14] posted the day's shipped orders and units and what was left in the queue [21]. An 08:00 report listed USPS labels with no first scan, and its first cut was mostly noise: 424 of 460 rows were orders the tracking engine had never checked [22]. Two weeks later it split what was left by whether the label rode a SCAN form (the carrier's end-of-day manifest), which separated a carrier handoff failure from a floor miss: 0 of the first, 7 of the second [22].

On 15 July I shipped the Daily. At 06:00 Chicago time on weekdays it sent each recipient a Slack message, a short brief in the thread and a Letter-size PDF of the whole report; Monday's edition covered Friday to Sunday [13]. It answered what happened yesterday and what could ship today, what could not and why, in buckets that summed to the whole queue. Measured on production that day, 896 of 6,580 queued orders could ship, and 4,709 were blocked by 14 out-of-stock SKUs, 98.4% of every held order [13].

Go computed every number. The model that narrated it wrote only two short paragraphs, and every number in them had to appear verbatim in the data it was handed [19]. Floor timing (how long the warehouse team, the floor, took over each order) was left out because pack clocks then covered 21.9% of orders [13]. Five days later I read the first weekend edition against production and found three numbers it had wrong, among them two queue tables that disagreed. After the fix they agreed at 6,861 orders and 19,346 units [20].

By my account the managers read it, and seeing yesterday and today "was huge for them" [4].

## Decisions

### A lock in one process, not a job platform

On 20 May I tried Inngest, a hosted job platform, as a proof of concept [23]. On 13 August I removed it: "Inngest carried exactly one job in prod … while the other 10 workers ran in-process", and it had cost a public endpoint, signing keys and a routing layer on every worker [23]. What stayed was the leader lock, and its one real cost, deploy overlap, was paid down on 1 and 2 September, when the loops that had never asked for the lock were made to [15][8].

### Alerts speak when something changes

The first checker deduplicated each alert for 30 minutes [6]. That worked when the key named a wave or an order. But, in the commit's words, "Twenty of the twenty-two checks passed a CONSTANT key", so a condition that stayed true "re-fires every 30 minutes, forever" [24]. On 27 August eighteen checks moved to edges: an alert spoke at onset, again when the measure doubled, and once on recovery, then re-armed. The band is a doubling because "a raw count differs from itself every tick" [24]. On 1 September the audit measured the forever-alerts quiet [3].

### Name the fact, not the attempt

The writeback (marking orders fulfilled in Shopify) had a dead-letter queue for fulfilments that kept failing. It was keyed on a fresh ID per attempt, so every retry of the same parcel added an entry. On 27 August it held 2,794 entries while the shipments actually missing a fulfilment numbered four, and its alarm had fired 1,300 times in 30 days [25]. The commit rejected the tempting alternative: "Raising the threshold would have been the wrong fix twice over." The key became the order and its tracking number, and a drain removed entries the database proved settled, in dry-run first [25].

### Send, then record

On 22 May I chose to write the dedupe row before sending: "We'd rather miss an alert than spam" [6]. Its cost: a Discord rate limit or a rotated token could silence an alert until its condition cleared. On 1 September the order flipped, so a failed send retried on the next tick. Each check got its own recover, the checker got a heartbeat row, and a new check fired when no process had held the leader lock for 5 minutes [26].

## What broke

### The alerts that measured the wrong thing

Most of the noise came from three alerts, every fire on or before my last day: `stranded_production_orders` 3,650, `webhook_dlq_depth` 2,756 and `pipeline_tracker_stale` 2,753, on 8 distinct subjects [2].

Noise showed early. On 5 June a commit removed or narrowed three other checks that fired on non-conditions, "drowning the real signal and getting the channel muted" [27]. Each was wrong in its own way:

- `pipeline_tracker_stale` watched a cursor that nothing had written since its worker was deleted on 11 June. It "could only fire forever or never", and it fired until I removed it on 13 August [28].
- `webhook_dlq_depth` counted retries, not stuck orders [25].
- `stranded_production_orders` was a tripwire meant to stay at zero [29]. Once tripped, its constant key repeated it [24].

In the 30 days to 27 August, `webhook_dlq_depth` fired 1,300 times, `stranded_production_orders` 1,299 and `pipeline_tracker_stale` 692 [24]. The 1 September audit found `webhook_dlq_depth` and `stranded_production_orders` last fired on 28 August, and `pipeline_tracker_stale` gone from the checker [3].

### Sentry went dark, and nothing said so

The first finding of the read-only audit I ran on 1 September ([chapter 15](../running-it/)) was that Sentry had received nothing since 2026-08-20 02:10 UTC, and that 6,213 of its 6,220 events in the previous 14 days came from one loop [3]: a print dispatcher capturing a message on every retry for a printer with no binding, which [chapter 3](../labels-printers-and-the-end-of-the-day/) follows [30]. Sentry stayed blind through a production outage and the move to Postgres 18. The Discord checks kept running, 54 printer-offline fires in that stretch, but every error capture went nowhere [3].

The fix throttled that capture to once per hour per printer [30]. By the handoff on 9 September, the organisation's Sentry error quota was still exhausted and had not reset [31]. The 1 September outage showed the other blind spot. A 3-minute outage at Railway's edge "produced zero Sentry events and zero alerts", because requests never reached the process. The new `serving_quiet` check measured the largest gap in the audit log over 30 minutes, "because the tick is 5m and the outage was 3m" [32].

## What it measured

| Measure | Value |
|---|---|
| Alert checks in the checker at handoff | 27 [1] |
| Fires of the three loudest alerts, on 8 subjects | 9,159 [2] |
| Writeback alarm, 30 days to 27 August | 1,300 fires for four missing shipments [25] |
| Hand-written ticker loops replaced by one | 23 [15] |
| Loops given per-tick panic recovery | 33, then the last two [18] |
| Sentry events from one printer loop, 14 days | 6,213 of 6,220 [3] |
| The Daily, measured 15 July: shippable / queued orders | 896 / 6,580 [13] |

## What I'd change

- Make the checker prove it is alive, and check that Sentry is still receiving, from the first day. The heartbeat arrived in September; a check on Sentry itself never did.
- Count fires per subject every week: 8 subjects behind 9,159 fires [2] would have pointed at the constant keys in June.
- Add a prober outside the process. `serving_quiet` cannot fire if the process itself is dead [32].

Keeping that one process deployed, backed up and handed over is [chapter 15](../running-it/).

## Sources

1. `anchorflow` internal/workers/alert_checker_worker.go:238-264@4460c5f9e — the 27 checks in `Tick()`
2. `anchorflow` final production database, aggregate query — alert fires excluding recovery rows, the three loudest alerts: 9,159 fires on 8 distinct subjects: stranded_production_orders 3,650, webhook_dlq_depth 2,756, pipeline_tracker_stale 2,753, each last fired by 2026-09-08 (stranded_production_orders on 2026-09-08), measured 2026-12-02
3. `anchorflow` docs/audits/2026-09-01-ops-surface-audit.md@4460c5f9e, lines 19 and 91 — Sentry dark since 2026-08-20T02:10:57Z, 6,213 of 6,220 events in 14 days from one loop, through the 9/1 outage and the PG18 (Postgres 18) cutover, with 54 print_agent_offline fires meanwhile; the forever-alerts measured quiet: webhook_dlq_depth and stranded_production_orders last fired 8/28, pipeline_tracker_stale no longer in `Tick()`, 2026-09-01
4. My own account, recorded 2026-12-02 — not a measurement. Production's morning report parsed by hand, management relying on me for reports, and managers reading the Daily ("was huge for them").
5. `anchorflow` a6f7ee3d9 — Sentry error tracking added to the backend, 2026-02-03
6. `anchorflow` c35c078ae — alert_checker worker: five stuck-state checks every 5 minutes, posted to Discord, deduped for 30 minutes; the dedupe row is written before the send, "We'd rather miss an alert than spam", 2026-05-22
7. `anchorflow` 41a7191e3, 8634ac37e — the first label worker in "scale for 7k+ labels/day" (2026-02-03); removed as dead, its job handler a no-op (2026-03-27)
8. `anchorflow` cae165c5f — "overlapSeconds runs two processes side by side at every deploy"; alert checker and carrier funder leader-gated; 23 funding events, no duplicate pair yet, 2026-09-02
9. `anchorflow` 66886271a — Redis single-leader election so a multi-replica backend runs the timed loops on exactly one replica; queue consumers deliberately left ungated, 2026-05-10
10. `anchorflow` internal/workers@4460c5f9e — 44 non-test Go files, measured 2026-12-02 by `git ls-tree`
11. `anchorflow` cmd/server/main.go:731-735@4460c5f9e — kiosk projector, wall band canary and wall prewarm started by the server
12. `anchorflow` 9e30c30f7 — midnight roster push, a daily 00:05 cron replacing the operator's CSV upload, 2026-05-19
13. `anchorflow` 9486cf4ce — The Daily, flag-gated off at first: 06:00 CT weekdays, Monday covers Fri–Sun, DM with brief in thread and Letter PDF; measured on prod 7/15: 896 of 6,580 shippable, 4,709 blocked by 14 OOS SKUs (98.4%); pack clocks cover 21.9% of orders, 2026-07-15
14. `anchorflow` 06c8226f5, ab915bf79 — wrap digest at 17:05 CT (5:05 PM) (2026-06-05); weekend digests skipped (same day)
15. `anchorflow` 8ae04f1a1 — one leader-gated ticker loop instead of 23 copies of the same twelve lines; -261 lines, 2026-09-01
16. `anchorflow` 1e8419d84 — the queue rebuild loop gated on leadership; every 2 minutes it read all 667,631 order_items, 2026-09-01
17. `anchorflow` internal/workers/tick_loop.go@4460c5f9e — `leaderTickLoop`, 35 lines
18. `anchorflow` 8986edf43, e62eef65a — per-tick panic recovery in 33 loops across 30 files, then the last two loops, 2026-09-01
19. `anchorflow` internal/workers/slack_daily_worker.go:129-131@4460c5f9e — the narrator's rules: every number verbatim from the JSON; two short paragraphs
20. `anchorflow` 453193e85 — three numbers the Daily got wrong, found reading the first weekend edition; queue tables agree at 6,861 orders / 19,346 units, 2026-07-20
21. `anchorflow` internal/workers/slack_digest_worker.go:134-138@4460c5f9e — the digest's shipped-today and left-in-queue lines
22. `anchorflow` d6ebafc36, c6a371374 — 08:00 no-scan report: 424 of 460 rows never checked (2026-06-16); split by SCAN form, 0 form failures / 7 floor misses (2026-06-30)
23. `anchorflow` 08e0d0f2a, a8ab5e371 — Inngest proof of concept (2026-05-20); removed, "Inngest carried exactly one job in prod … while the other 10 workers ran in-process" (2026-08-13)
24. `anchorflow` e9885d012 — "Twenty of the twenty-two checks passed a CONSTANT key"; fires in the 30 days to 2026-08-27: webhook_dlq_depth 1,300, stranded_production_orders 1,299, pipeline_tracker_stale 692; eighteen checks move to onset, doubling and recovery, 2026-08-27
25. `anchorflow` 18408c313, 1f9893bb9 — the writeback DLQ counted retries: fired 1,300 times in 30 days; 2,794 entries while FOUR shipments lacked a fulfillment; "Raising the threshold would have been the wrong fix twice over"; drain dry-run by default, 2026-08-27
26. `anchorflow` 23a480f2e — per-check recover, heartbeat row, send before record; a 429 or rotated token had latched alerts silent; leader_lost after 5 minutes, 2026-09-01
27. `anchorflow` 235241deb — three checks firing on non-conditions removed or narrowed, stranded_production_orders left untouched, "drowning the real signal and getting the channel muted", 2026-06-05
28. `anchorflow` b848d8610, 3c9191d35 — the pipeline tracker deleted (2026-06-11); its staleness alert removed, "the alert could only fire forever or never" (2026-08-13)
29. `anchorflow` c1324da02 — stranded-production tripwire: "If the floor + earmark fixes hold this stays at 0", 2026-06-04
30. `anchorflow` ade7e96e3 — one unbound printer produced 6,213 identical events in a day; capture throttled to once per hour per printer, 2026-09-01
31. `anchorflow` docs/HANDOFF.md@4460c5f9e, line 46 — no Sentry events since 2026-08-20 02:10 UTC; the org error quota exhausted and not yet reset, measured 2026-09-09
32. `anchorflow` aadae472d — a 3-minute edge outage produced zero Sentry events and zero alerts; `serving_quiet` measures the largest gap in audit_log over 30 minutes; cannot fire if the process is dead, 2026-09-01
33. `anchorflow` internal/workers/tick_loop.go:20-35@4460c5f9e — `leaderTickLoop`: run the tick on each interval only while this process holds the leader lock

Source is private; available on request.
