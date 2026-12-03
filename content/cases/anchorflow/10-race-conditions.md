---
title: Race conditions on the money path
part: Seeing and trusting the work
summary: By the handoff, seven guards stood between a click and a second carrier charge, and a test that killed the process mid-batch asserted 10 labels for 10 purchase calls.
figure: The label-purchase path at the handoff, with each of the seven guards drawn where it sits between a click or a batch and the carrier.
---
::brief

- **Problem.** About 14 pickers and packers by my count [1], a batch driver and the office order page could reach one order's label purchase in the same second. A label pays the carrier's postage and is hard to undo [2].
- **What I built.** Seven guards between a click and a second carrier charge, from one key per ship intent [10] to asking the carrier before any retried purchase [8], several added after a specific failure.
- **Key decision.** Put the claim and the pack lease, a short hold one pack station takes on an order, in one conditional `UPDATE`, so no second caller could slip in between [29]. Every other caller was refused while a packer held the lease [13].
- **Result.** By the handoff, the notes I left for whoever ran AnchorFlow next, all seven guards stood, and a test that killed the process mid-batch asserted 10 labels for 10 purchase calls, with no double charge [18].

On 14 July someone in the office clicked Buy on an order that the batch driver, the background worker that bought a batch's labels in parallel jobs, was backlogged on and had not reached yet. The office won. The driver then treated that claim as its own, "both flows purchasing concurrently": a near-double purchase [12].

That was the shape of the problem. About 14 pickers and packers by my count [1], the batch driver, the office order page and later an MCP client (an AI model given AnchorFlow's tools through Model Context Protocol) could all reach "buy a label for this order" in the same second, and only one of them could be allowed to win. AnchorFlow's rule was that a label is bought at the pack station, with the box in hand, because buying one spends money and is hard to undo [2]. Two other bugs belong here too: a deadlock that put shipped units back on the shelf, and a query that was fast five times and slow from the sixth.

## Milestones

::timeline

| Date | Milestone |
|---|---|
| 2026-04-01 | Every pack-station ship path claims the order first [6] |
| 2026-05-08 | Kill test written: SIGKILL mid-batch, 10 labels, 10 purchase calls [18] |
| 2026-06-10 | Sixteen batch workers; concurrent-batch churn found and fixed [16][17] |
| 2026-06-22 | Idempotency key: one key per ship intent [10] |
| 2026-07-14 | Near-double purchase; interactive ship refuses batch-owned orders [12] |
| 2026-08-28 | 13 of 30 orders-list requests run over 500 ms [27] |
| 2026-09-01 | Pack lease refuses every ship path; idempotency guard fails closed [13][15] |
| 2026-09-04 | Deadlock fixed: locks taken in a fixed order [22] |

## Before: one developer at a time, and production as the test bench

Moving the purchase to the pack station ([chapter 3](../labels-printers-and-the-end-of-the-day/)) made it concurrent. There was no staging environment: one developer at a time, and every push to main deployed straight to production [3][28]. Real concurrency showed up only on the floor, so several guards below are dated by an incident.

## Seven guards on one label

At the handoff, the first four stood on the path a person takes, from the pack station or the office order page:

1. **The idempotency key.** Lost responses left packers re-clicking Ship and getting an error for an order that had shipped fine. From 22 June the browser sent one key per ship intent: a repeat in flight (a 120 s marker) got a 409; one after success replayed the first result [10]. It began as best effort: on a Redis error it let the request through, "which on a retried click is a second label". From 1 September it refused with a 503 instead [15].
2. **The batch check.** After the 14 July near-double purchase, interactive ship refused while a batch job owned the order, and a failed ship rolled back only `WHERE status='production'`, so a loser could not overwrite a winner's `shipped` [12].
3. **The claim.** One conditional `UPDATE` moved the order to `production` (here an order status held while its label was being bought, not the production department) only while it was still in a shippable status; zero rows affected meant someone else won [4][7]. On 25 March I found the batch path "had zero concurrency protection", and a deferred rollback that could hand a failed order back to `ready` for a second request to ship [5]. By 1 April every pack-station path claimed first [6] (the batch-API path later checked the lease per row instead [13]).
4. **The pack lease, inside the claim.** On 1 September a packer's commit failed, the office fixed the order, a second packer claimed it 27 s later, and the office bought the label while that packer had the box in hand. From then on the claim refused when another pack station held a live lease, for every caller that shared it: the office page, the MCP `ship_order` tool, cart batches and the batch driver [13].

The other three stood on the batch path, where the batch driver's jobs bought the labels:

5. **One live batch job per order.** An audit found that two batches could each hold a live row for the same order, because the duplicate check and the insert ran in separate transactions. A partial unique index on `batch_jobs(order_id)` for unfinished rows closed it. On production, 0 orders held more than one such row when it shipped [9].
6. **The driver's lease.** A stalled driver whose job had been taken over still renewed its lease "successfully" and kept buying labels beside the new owner. From 1 September it got an error and stopped before each carrier call [14].
7. **Ask the carrier first.** When a batch job was retried, the driver asked the carrier whether the shipment already had a label before buying one, so a purchase whose response was lost was recovered, not repeated [8].

A unique index on the carrier's label id sat after all seven, but it is not a guard: it only fires after the second label is bought [9]. It also wedged orders of its own. A transient carrier 404 left a failed row holding a label id, every retry hit the index, and 16 orders in one batch could not ship through any path. I freed their dead label claims by hand, then made the index ignore failed rows [11].

::figure

## Decisions

### Move the rule into the database

Several of these bugs had the same shape: a check in Go, then an action, with room for a second request between the two. I kept moving the rule into Postgres: a conditional `UPDATE` for the claim, a partial unique index for batch rows. The batch index needed no change to the driver, because a duplicate row then failed at insert [9].

At handoff the claim and the pack lease were one statement: the status check and the lease check sit in one `UPDATE`, and zero rows affected means another caller won [29].

```go
	tag, err := r.db.Exec(ctx, `
		UPDATE orders o SET status = 'production', updated_at = NOW()
		FROM stores s
		WHERE o.id = $1
		  AND o.status IN ('ready', 'picked', 'printed', 'partial')
		  AND o.store_id = s.id
		  AND s.org_id = $2
		  AND s.deleted_at IS NULL
		  AND o.deleted_at IS NULL
		  AND (o.pack_claimed_until IS NULL OR o.pack_claimed_until < NOW()
		       OR o.pack_claimed_by LIKE 'batch:%'
		       OR o.pack_claimed_by = $3)
		  -- ... (out-of-stock and fraud-hold checks)
	`, orderID, orgID, stationKey)
	if err != nil {
		return 0, fmt.Errorf("claim for shipping: %w", err)
	}
	if tag.RowsAffected() > 0 {
		return tag.RowsAffected(), nil
	}
```

### Sixteen workers, and the race they exposed

The batch driver claimed 5 jobs and waited for the slowest before claiming more. One production batch of 116 labels showed 16 gaps over 2 s between purchases from that barrier alone. On 10 June I replaced it with continuous claiming across 16 workers; the test ran 40 jobs in 6.1 s, against about 50 s if they had run one at a time, with exactly 40 purchase calls [16]. The same day, two batches ran at once, claimed each other's rows and handed them back. Attempts reached 17–56 against an honest 1–3, and 24 of 50 rows were force-failed. No label was bought and no money was lost; the old barrier had only been slowing a ping-pong that was already there. The fix drives every claimed row, whichever batch it belongs to. Its regression test: attempts at most 1, 50 of 50 persisted, 50 purchase calls [17].

### Prove it by killing the process, then prove the proof runs

On 8 May I wrote a test that kills a real process with SIGKILL mid-batch, boots a second one on the same database, and asserts 10 distinct labels and 10 purchase calls, "not 20 — no double charge". Its comment says "if this fails, ship nothing" [18]. It ran only when an integration-test flag was set, and on 27 July I found the flag was set nowhere in CI, the automated checks run on each push [19]; by 7 August the suite held the deploy [20]. [Chapter 16](../how-i-built-it/) tells how the suite came to run. On 9 August, in its sibling kill test on the batch-API path, a 20 s mock delay looked trimmable: at 14 s the recovering process made 0 polls inside the race window, so the test would pass without testing the race. The test then asserted that minimum delay [21].

## What broke

### The deadlock that made phantom stock

At 16:48 UTC on 4 September, one cart batch held two identical orders, and shipping them deadlocked; Postgres killed one side. The same stack trace had been in Sentry, the service that collected the app's errors, since 7 August [22]. The losing shipment transaction logged the loss and walked away, leaving a shipped order whose "units were in the carrier's truck with on_hand never decremented" [23]. Then Shopify's update webhook, the message a store sends the moment something happens to an order, arrived seconds after our own ship, saw a finished order and released its allocations, putting 2 units back on the shelf that were already on the truck [24].

The cause was lock order. Committing a shipment locked `product_inventory` one allocation at a time, sorted by `allocated_at DESC`, which differs per order. The driver shipped a batch's orders in parallel, so two orders holding the same products could take the rows in opposite order [22].

I fixed it in three commits on the same day. From then on locks were taken in `product_id, warehouse_id, id` order, so "a cycle cannot form" [22]. A shipment transaction that lost a deadlock ran again, up to three attempts, jittered, on deadlock only [23]. And allocations on an order this system shipped were never released: "a wrong release is worse than a late one" [24]. It landed in my last week at the company, which ended on 8 September, with no after measurement; the handoff told the next owner to watch Sentry for the same stack [25].

### The orders list went generic on its sixth run

On 28 August, 13 of 30 orders-list requests in one 39-second window ran over the 500 ms slow-query threshold, at 649–928 ms each [27].

pgx, the Go library the service used to talk to Postgres, sends the list query as a named prepared statement, and after five executions Postgres may switch it to a generic plan [27]. Prepared statements were on at all because of an April fix: a pooler-mode setting had forced the simple protocol though no pooler sat in front, and I turned it off [26]. A generic plan cannot know that `status` is the selective filter: `'ready'` matched about 92 rows in 324k. So it walked the date index across all 13 partitions and dropped 276,260 rows by filter to return fifty [27].

The fix set `plan_cache_mode = 'force_custom_plan'` with `SET LOCAL`, inside the transaction the list query already opened, so no other statement paid to replan. I checked that it does not leak past the commit [27]. Same statement, same parameters, on production [27]:

| Plan | Execution | Buffers | Planning |
|---|---|---|---|
| Generic [27] | 639.7 ms | 319,629 | |
| Custom | 5.6 ms | 3,502 | 8.6 ms |

## What it measured

| What | Measured |
|---|---|
| Orders holding two live batch rows when the index shipped | 0 [9] |
| Orders wedged by a failed row holding a label id | 16 [11] |
| Concurrent-batch churn: attempts, against an honest 1–3 | 17–56 [17] |
| Rows force-failed by that churn | 24 of 50 [17] |
| Kill test after a SIGKILL mid-batch | 10 labels, 10 purchase calls [18] |
| Units put back on the shelf by the deadlock | 2 [24] |
| Orders list, generic plan to custom plan, on production | 639.7 ms to 5.6 ms [27] |

## What I'd change

- Gate the deploy on the kill test the day I wrote it. It existed from 8 May and first held a deploy on 7 August [18][20].
- Take row locks in key order from the first transaction that locks more than one row. The deadlock's stack trace was in Sentry from 7 August [22].
- Fail closed from day one on anything that spends money. The idempotency guard let requests through on a Redis error from June to September [10][15].

The batch driver was one of the jobs that ran with nobody watching; the rest are in [chapter 11](../what-ran-without-a-human/).

## Sources

1. My own account, recorded 2026-12-02 — not a measurement. About 14 pickers and packers; under ShippingEasy, labels printed before we knew what was there.
2. `anchorflow` PRODUCT.md:64@4460c5f9e — "Labels never print before the pack station. Label creation is a money-spending, hard-to-reverse action."
3. `anchorflow` CLAUDE.md:7@4460c5f9e — one developer at a time; main auto-deploys to production
4. `anchorflow` 537d28499 — atomic status claim before label creation, 2026-03-16
5. `anchorflow` 4913d6045 — a deferred rollback could reset a failed order to ready; the Batch API path "had zero concurrency protection", 2026-03-25
6. `anchorflow` b527bd76c — atomic claim in every pack-station ship path, 2026-04-01
7. `anchorflow` internal/repository/order_repo.go:1643@4460c5f9e — `ClaimForShipping`, one conditional UPDATE; zero rows means the claim was lost
8. `anchorflow` c0893ede0 — durable batch jobs; a label lookup at the carrier before any retried purchase; unique index on the label id, 2026-05-08
9. `anchorflow` 3001f96c4 — partial unique index on `batch_jobs(order_id)`; the label index "only fires AFTER the second label is bought"; no driver change needed; verified on prod: 0 orders held more than one non-terminal row, 2026-06-22
10. `anchorflow` 719641efc — idempotency-key replay guard, 120 s in-flight marker (409 while in flight, replay after success); on a Redis error, unguarded passthrough, 2026-06-22
11. `anchorflow` f480cbceb — a failed row squatted the label index; 16 orders wedged in one batch, unstuck by freeing their dead label claims; index made partial, 2026-06-24
12. `anchorflow` 02224b63f — near-double purchase, office Buy against a backlogged driver; interactive ship refuses batch-owned orders; rollback only `WHERE status='production'`, 2026-07-14
13. `anchorflow` e13c30daa — a second packer claimed 27 s later and two people packed one box; a live pack lease now refuses every ship path; the batch-API orchestrator buys without the claim and probes the lease per row, 2026-09-01
14. `anchorflow` ce7d86975 — a driver that lost its lease reported success and kept buying; now it stops, 2026-09-01
15. `anchorflow` df6493340 — the idempotency guard answers 503 instead of proceeding unguarded, 2026-09-01
16. `anchorflow` 23d3b2d98 — the driver claimed 5 jobs and waited for the wave; prod batch of 116 labels with 16 gaps over 2 s; 16 workers; 40 jobs in 6.1 s against ~50 s run one at a time, exactly 40 POSTs, 2026-06-10
17. `anchorflow` 24dcaf1fc — concurrent batches churned: attempts 17–56 (honest range 1–3), 24 of 50 rows force-failed, no money lost; after: attempts max 1, 50/50 persisted, 50 POSTs, 2026-06-10
18. `anchorflow` f05186b9c and internal/services/batch_resume_canary_test.go:26–34@4460c5f9e — SIGKILL canary: 10 distinct labels, 10 POSTs (not 20); "if this fails, ship nothing", 2026-05-08
19. `anchorflow` f83a4898a, 64a55c851 — the container suite "has never run once" because its flag was set nowhere in CI; reverted the same day, 2026-07-27
20. `anchorflow` 661e05d8c — the container suite runs in CI and gates the backend deploy, 2026-08-07
21. `anchorflow` f548f3bf8 — the batch-API kill test's 20 s mock delay; at 14 s, 0 polls in the race window; the floor is asserted, 2026-08-09
22. `anchorflow` 74c9a786d — deadlock at 16:48Z, one cart batch, two identical orders; same stack in Sentry since 08-07; locks taken in product order, 2026-09-04
23. `anchorflow` ffe1b42d4 — the deadlock loser walked away; up to three attempts, jittered, deadlock only, 2026-09-04
24. `anchorflow` 38f3e8227 — a terminal-state webhook released allocations and put 2 units back on the shelf already in the carrier's truck; never release on an order this system shipped, 2026-09-04
25. `anchorflow` docs/HANDOFF.md:94@4460c5f9e — inventory deadlock fixed 09-04; watch for the same stack
26. `anchorflow` ca0231d68 — a pooler-mode setting forced the simple protocol with no pooler in front; turned off, prepared statements return, 2026-04-29
27. `anchorflow` 735a30bfd — generic plan after five executions; 639.7 ms, 319,629 buffers, 276,260 rows dropped by filter, to find fifty; custom 5.6 ms, 3,502 buffers, 8.6 ms to plan; ~92 ready rows in 324k across 13 partitions; 13 of 30 requests over 500 ms in 39 s, 649–928 ms each, measured on prod 2026-08-28
28. `anchorflow` PRODUCT.md:54@4460c5f9e — "There is no staging floor — production is the only floor."
29. `anchorflow` internal/repository/order_repo.go:1648-1675@4460c5f9e — `ClaimForShipping`: the status claim and the live pack-lease check in one conditional UPDATE; a row affected means the claim was won

Source is private; available on request.
