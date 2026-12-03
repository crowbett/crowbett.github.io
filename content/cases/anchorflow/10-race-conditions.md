---
title: Race conditions on the money path
summary: By the handoff, seven guards stood between a click and a second carrier charge, and the orders list ran in 5.6 ms on prod instead of 639.7 ms.
figure: The label-purchase path at the handoff, with each of the seven guards drawn where it sits between a click or a batch and the carrier.
---
On ShippingEasy the label came first: it printed before anyone had picked the order [2]. AnchorFlow turned that around. AnchorFlow's rule was that a label is bought at the pack station, with the box in hand, because buying one spends money and is hard to undo [3]. About 14 pickers and packers by my count [1], a batch driver running jobs in parallel, the office order page and later an MCP client could all reach "buy a label for this order" in the same second, and only one of them could be allowed to win.

By the handoff, seven guards stood between a click and a second carrier charge, several added after a specific failure. Two other bugs belong here too: a deadlock that put shipped units back on the shelf, and a query that was fast five times and slow from the sixth.

## Before: one developer at a time, and production as the test bench

Under ShippingEasy, by my account, labels had to be printed before we even knew what was there [1]. My first commit listed "Labels must print BEFORE picking" as a problem to remove [2]. Moving the purchase to the pack station fixed that, and made the purchase concurrent. There was no staging environment: one developer at a time, and every push to main deployed straight to production [4][29]. Real concurrency showed up only on the floor, so several guards below are dated by an incident.

## Seven guards on one label

The first four stand on the path a person takes, from the pack station or the office order page:

1. **The idempotency key.** Lost responses left packers re-clicking Ship and getting an error for an order that had shipped fine. From 22 June the browser sent one key per ship intent: a repeat in flight (a 120 s marker) got a 409; one after success replayed the first result [11]. It began as best effort: on a Redis error it let the request through, "which on a retried click is a second label". From 1 September it refused with a 503 instead [16].
2. **The batch check.** On 14 July an office Buy won an order that a backlogged batch driver had not reached yet. The driver then treated that claim as its own, "both flows purchasing concurrently": a near-double purchase. Interactive ship now refuses while a batch job owns the order, and a failed ship rolls back only `WHERE status='production'`, so a loser cannot overwrite a winner's `shipped` [13].
3. **The claim.** One conditional `UPDATE` moves the order to `production` only while it is still in a shippable status; zero rows affected means someone else won [5][8]. On 25 March I found the batch path "had zero concurrency protection", and a deferred rollback that could hand a failed order back to `ready` for a second request to ship [6]. By 1 April every pack-station path claimed first [7] (the batch-API path later checked the lease per row instead [14]).
4. **The pack lease, inside the claim.** On 1 September a packer's commit failed, the office fixed the order, a second packer claimed it 27 s later, and the office bought the label while that packer had the box in hand. The claim now refuses when another bench holds a live lease, for every caller that shares it: the office page, the MCP `ship_order` tool, cart batches and the batch driver [14].

The other three stand on the batch path:

5. **One live batch job per order.** An audit found that two batches could each hold a live row for the same order, because the duplicate check and the insert ran in separate transactions. A partial unique index on `batch_jobs(order_id)` for unfinished rows closed it. On prod, 0 orders held more than one such row when it shipped [10].
6. **The driver's lease.** A stalled driver whose job had been taken over still renewed its lease "successfully" and kept buying labels beside the new owner. From 1 September it gets an error and stops before each carrier call [15].
7. **Ask the carrier first.** When a batch job is retried, the driver asks the carrier whether the shipment already has a label before buying one, so a purchase whose response was lost is recovered, not repeated [9].

A unique index on the carrier's label id sits after all seven, but it is not a guard: it only fires after the second label is bought [10]. It also wedged orders of its own. A transient carrier 404 left a failed row holding a label id, every retry hit the index, and 16 orders in one batch could not ship through any path. I freed their dead label claims by hand, then made the index ignore failed rows [12].

::figure

## Decisions

### Let the database referee

Several of these bugs had the same shape: a check in Go, then an action, with room for a second request between the two. I kept moving the rule into Postgres: a conditional `UPDATE` for the claim, a partial unique index for batch rows. The batch index needed no change to the driver, because a duplicate row now fails at insert [10].

### Sixteen workers, and the race they exposed

The batch driver claimed 5 jobs and waited for the slowest before claiming more. One prod batch of 116 labels showed 16 gaps over 2 s between purchases from that barrier alone. On 10 June I replaced it with continuous claiming across 16 workers; the test ran 40 jobs in 6.1 s against a serial floor of about 50 s, with exactly 40 purchase calls [17]. The same day, two batches ran at once, claimed each other's rows and handed them back. Attempts reached 17–56 against an honest 1–3, and 24 of 50 rows were force-failed. No label was bought and no money was lost; the old barrier had only been slowing a ping-pong that was already there. The fix drives every claimed row, whichever batch it belongs to. Its regression test: attempts at most 1, 50 of 50 persisted, 50 purchase calls [18].

### Prove it by killing the process, then prove the proof runs

On 8 May I wrote a test that kills a real process with SIGKILL mid-batch, boots a second one on the same database, and asserts 10 distinct labels and 10 purchase calls, "not 20 — no double charge". Its comment says "if this fails, ship nothing" [19]. It ran only when an integration-test flag was set, and on 27 July I found the flag was set nowhere in CI. A skipped test reports green [20]. That first wiring was reverted the same afternoon. On 7 August the suite got its own CI job and the deploy waited on it, because "a suite that cannot hold a deploy is decorative" [21]. On 9 August, in its sibling kill test on the batch-API path, a 20 s mock delay looked trimmable: at 14 s the recovering process made 0 polls inside the race window, so the test would pass without testing the race. That floor is now asserted [22].

## What broke

### The deadlock that made phantom stock

At 16:48 UTC on 4 September, one cart batch held two identical orders, and shipping them deadlocked; Postgres killed one side. The same stack trace had been in Sentry since 7 August [23]. The losing commit logged the loss and walked away, leaving a shipped order whose "units were in the carrier's truck with on_hand never decremented" [24]. Then Shopify's update webhook arrived seconds after our own ship, saw a finished order and released its allocations, putting 2 units back on the shelf that were already on the truck [25].

The cause was lock order. Committing a shipment locked `product_inventory` one allocation at a time, sorted by `allocated_at DESC`, which differs per order. The driver ships a batch's orders in parallel, so two orders holding the same products could take the rows in opposite order [23].

I fixed it in three commits on the same day. Locks are now taken in `product_id, warehouse_id, id` order, so "a cycle cannot form" [23]. A commit that loses a deadlock runs again, up to three attempts, jittered, on deadlock only [24]. And allocations on an order this system shipped are never released: "a wrong release is worse than a late one" [25]. It landed in my last week, with no after measurement; the handoff told the next owner to watch Sentry for the same stack [26].

### The orders list went generic on its sixth run

On 28 August, 13 of 30 orders-list requests in one 39-second window ran over the 500 ms slow-query threshold, at 649–928 ms each [28].

pgx sends the list query as a named prepared statement, and after five executions Postgres may switch it to a generic plan [28]. Prepared statements were on only because in April I had found a pooler setting that forced the simple protocol with no pooler in front, and turned it off [27]. A generic plan cannot know that `status` is the selective filter: `'ready'` matched about 92 rows in 324k. So it walked the date index across all 13 partitions and dropped 276,260 rows by filter to return fifty [28].

The fix sets `plan_cache_mode = 'force_custom_plan'` with `SET LOCAL`, inside the transaction the list query already opened, so no other statement pays to replan. I checked that it does not leak past the commit [28]. Same statement, same parameters, on prod [28]:

| Plan | Execution | Buffers | Planning |
|---|---|---|---|
| Generic [28] | 639.7 ms | 319,629 | |
| Custom | 5.6 ms | 3,502 | 8.6 ms |

## What it measured

| What | Measured |
|---|---|
| Orders holding two live batch rows when the index shipped | 0 [10] |
| Orders wedged by a failed row holding a label id | 16 [12] |
| Concurrent-batch churn: attempts, against an honest 1–3 | 17–56 [18] |
| Rows force-failed by that churn | 24 of 50 [18] |
| Kill test after a SIGKILL mid-batch | 10 labels, 10 purchase calls [19] |
| Units put back on the shelf by the deadlock | 2 [25] |
| Orders list, generic plan to custom plan, on prod | 639.7 ms to 5.6 ms [28] |

## What I'd change

- Gate the deploy on the kill test the day I wrote it. It existed from 8 May and first held a deploy on 7 August [19][21].
- Take row locks in key order from the first transaction that locks more than one row. Its stack trace was in Sentry from 7 August [23].
- Fail closed from day one on anything that spends money. The idempotency guard let requests through on a Redis error from June to September [11][16].

## Sources

1. My own account, recorded 2026-12-02 — not a measurement. About 14 pickers and packers; under ShippingEasy, labels printed before we knew what was there.
2. `anchorflow` e0ca18220 MIGRATION_PLAN.md — first commit; pain point "Labels must print BEFORE picking (causes verification issues)", 2026-01-27
3. `anchorflow` PRODUCT.md:64@4460c5f9e — "Labels never print before the pack station. Label creation is a money-spending, hard-to-reverse action."
4. `anchorflow` CLAUDE.md:7@4460c5f9e — one developer at a time; main auto-deploys to production
5. `anchorflow` 537d28499 — atomic status claim before label creation, 2026-03-16
6. `anchorflow` 4913d6045 — a deferred rollback could reset a failed order to ready; the Batch API path "had zero concurrency protection", 2026-03-25
7. `anchorflow` b527bd76c — atomic claim in every pack-station ship path, 2026-04-01
8. `anchorflow` internal/repository/order_repo.go:1643@4460c5f9e — `ClaimForShipping`, one conditional UPDATE; zero rows means the claim was lost
9. `anchorflow` c0893ede0 — durable batch jobs; a label lookup at the carrier before any retried purchase; unique index on the label id, 2026-05-08
10. `anchorflow` 3001f96c4 — partial unique index on `batch_jobs(order_id)`; the label index "only fires AFTER the second label is bought"; no driver change needed; verified on prod: 0 orders held more than one non-terminal row, 2026-06-22
11. `anchorflow` 719641efc — idempotency-key replay guard, 120 s in-flight marker (409 while in flight, replay after success); on a Redis error, unguarded passthrough, 2026-06-22
12. `anchorflow` f480cbceb — a failed row squatted the label index; 16 orders wedged in one batch, unstuck by freeing their dead label claims; index made partial, 2026-06-24
13. `anchorflow` 02224b63f — near-double purchase, office Buy against a backlogged driver; interactive ship refuses batch-owned orders; rollback only `WHERE status='production'`, 2026-07-14
14. `anchorflow` e13c30daa — a second packer claimed 27 s later and two people packed one box; a live pack lease now refuses every ship path; the batch-API orchestrator buys without the claim and probes the lease per row, 2026-09-01
15. `anchorflow` ce7d86975 — a driver that lost its lease reported success and kept buying; now it stops, 2026-09-01
16. `anchorflow` df6493340 — the idempotency guard answers 503 instead of proceeding unguarded, 2026-09-01
17. `anchorflow` 23d3b2d98 — the driver claimed 5 jobs and waited for the wave; prod batch of 116 labels with 16 gaps over 2 s; 16 workers; 40 jobs in 6.1 s against a ~50 s serial floor, exactly 40 POSTs, 2026-06-10
18. `anchorflow` 24dcaf1fc — concurrent batches churned: attempts 17–56 (honest range 1–3), 24 of 50 rows force-failed, no money lost; after: attempts max 1, 50/50 persisted, 50 POSTs, 2026-06-10
19. `anchorflow` f05186b9c and internal/services/batch_resume_canary_test.go:26–34@4460c5f9e — SIGKILL canary: 10 distinct labels, 10 POSTs (not 20); "if this fails, ship nothing", 2026-05-08
20. `anchorflow` f83a4898a, 64a55c851 — the container suite "has never run once" because its flag was set nowhere in CI; reverted the same day, 2026-07-27
21. `anchorflow` 661e05d8c — the container suite runs in CI and gates the backend deploy, 2026-08-07
22. `anchorflow` f548f3bf8 — the batch-API kill test's 20 s mock delay; at 14 s, 0 polls in the race window; the floor is asserted, 2026-08-09
23. `anchorflow` 74c9a786d — deadlock at 16:48Z, one cart batch, two identical orders; same stack in Sentry since 08-07; locks taken in product order, 2026-09-04
24. `anchorflow` ffe1b42d4 — the deadlock loser walked away; up to three attempts, jittered, deadlock only, 2026-09-04
25. `anchorflow` 38f3e8227 — a terminal-state webhook released allocations and put 2 units back on the shelf already in the carrier's truck; never release on an order this system shipped, 2026-09-04
26. `anchorflow` docs/HANDOFF.md:94@4460c5f9e — inventory deadlock fixed 09-04; watch for the same stack
27. `anchorflow` ca0231d68 — a pooler-mode setting forced the simple protocol with no pooler in front; turned off, prepared statements return, 2026-04-29
28. `anchorflow` 735a30bfd — generic plan after five executions; 639.7 ms, 319,629 buffers, 276,260 rows dropped by filter, to find fifty; custom 5.6 ms, 3,502 buffers, 8.6 ms to plan; ~92 ready rows in 324k across 13 partitions; 13 of 30 requests over 500 ms in 39 s, 649–928 ms each, measured on prod 2026-08-28
29. `anchorflow` PRODUCT.md:54@4460c5f9e — "There is no staging floor — production is the only floor."

Source is private; available on request.
