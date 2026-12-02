---
title: Twelve stores and the Shopify integration
summary: I swapped the Shopify integration for the label vendor's connector, restored it about 27 hours later, then rewrote its webhook lock four times.
figure: The path of a Shopify order webhook by September 2026, with four checks at the door, then a lock and a claim table that decide whether an order is new.
---
The company sold through twelve online stores: eleven on Shopify and one on WooCommerce [2]. Eleven of them sent orders, unevenly. Over the orders received to 8 October, the largest sent 49.7%, the top three 80.9% and the top five 96.5%, and four stores sent under 1% each [3]. Nearly every order the floor picked came through the store integration, and for about 27 hours in March 2026 I gave it away: I deleted it in favour of the label vendor's connector, then restored it the next afternoon [9][10].

Keeping it meant keeping its hardest problem: receiving each order exactly once. The lock that guarded it was rewritten four times between 26 March and 9 June [18][19][20][22], and the fix that held was to stop trusting the lock and let the database refuse a second claim on the same order [22].

## Before: twelve syncs on someone else's clock

By my account, ShippingEasy was slow and clunky, and labels were printed before we knew what was on the shelf [1]. The first AnchorFlow commit wrote the store problem down: "Sync lag (labels print before orders appear in system)" and "12 separate store syncs with rate limiting issues (120 req/min)", with orders arriving by polling on a 30s lag [4]. Its answer was webhooks, and a Shopify client with OAuth and webhooks landed the same evening [5].

The early integration trusted the network. Fulfillment and tracking went back to Shopify "as a best-effort async call" whose failures were only logged [6]. Duplicates were handled by a ledger of Shopify's delivery ids, the `X-Shopify-Webhook-Id` header, from 25 February [7].

## Twenty-seven hours on the vendor's connector

On the morning of 12 March, the week before go-live, I wrote a design to replace the direct integration with ShipStation/ShipEngine's Order Sources: stores connected in the vendor's dashboard, orders read through its API, writeback handled for us. Its case was "Single API key. No per-store credentials. No token refresh." [8] By 11:11 it was implemented, and the commit "Removed ~9,300 lines of Shopify client, sync service, OAuth handlers" [9].

At 13:05 the next day a new design appeared, a rebuild, with the line "Replaces: ShipEngine Order Sources approach (removed)". Within about an hour the Shopify client was back from git history and the vendor's order-source code was gone [10]. The commits record no reason. By my account, the vendor's Shopify order source was poor, and a full Shopify module of our own could be tailored to how the company worked. Restoring it "ended up being the right choice" [1].

The tailoring shows in what the module became: by 1 September `shopify_sync.go` was 4,281 lines and the most-churned file in the repository, with 83 touches since June. I split it into nine files by what it did: order ingest, bundle expansion, product sync, webhook registration, fulfillment writeback, reconciliation, digital-line fulfillment, and importing orders shipped elsewhere [11].

## One order, exactly once

::figure

Four checks sit at the door, in the order the handler runs them: the signature, an age limit of six hours, the delivery-id ledger, and a check that the delivery was minted for the store it addressed [23]. The last came from the 1 September security audit, after a delivery signed for one store was shown to verify when replayed at another store's URL, if both stores shared the fallback client secret [24]. Behind the door, a lock and a claim table decide whether an order is new. The lock took four rewrites.

- **26 March.** Concurrent webhooks for one order could both pass a check-then-create, so I serialized them with a Postgres advisory lock [18].
- **27 March.** The blocking lock hit the 10s `lock_timeout`, so it became a try-lock that returned at once [18].
- **7 April.** Session advisory locks "leak across pooled connections" under PgBouncer's transaction pooling, so the lock moved to Redis `SET NX` [19].
- **2 May.** The Redis lock failed fast. Shopify retries and upsell apps fire bursts for one order, so the second webhook of every burst went to a dead-letter table: "15,590 unresolved entries had accumulated", and about 12-15 live orders were missing upsell items the packer never saw [20]. The lock became blocking, with a 25s wait. Replaying the backlog then returned "984/1000 failures": an update for an unknown order redirected to create, which tried to take the lock it already held [21].
- **9 June.** The lock value became an ownership token, released by compare-and-delete, and its TTL went from 30s to 120s [22].

The same 9 June commit made the lock matter less. When I partitioned `orders` by month in March [33], Postgres could no longer enforce the unique index on store and Shopify order id, because it left out the partition key. From then on an exists-check behind the lock was the only protection, and it searched only the last 90 days, so a webhook for an older order could re-create it. Production held 16 duplicate orders from before the lock, created 2 ms apart [22].

## Decisions

### Shadow mode per store, not per org

The cutover requirement I wrote on 13 March said "Shadow/observer mode per org" [12]. Every store sat in one org, so a per-org switch would have moved all of them at once. I built it per store instead: a `shadow_mode` flag under which label purchase is refused while orders still arrive by webhook and stay visible, so a store goes live when its flag is turned off [13]. It landed that evening, and the same night webhook dedup was changed to fail closed with a 503, so Shopify would retry rather than risk a duplicate [14]. The warehouse went live on 18 March [15]. Store by store, the first AnchorFlow label went out between 18 March and 3 June, with six stores live by 31 March [16]. In April, 16,660 shipped orders were still labelled outside AnchorFlow; in May, 55 [17].

### The database is the referee, not the lock

Each lock rewrite fixed the last failure and exposed the next; the alternative to a fifth lock was a constraint. On 9 June I added `order_external_claims`, an unpartitioned table keyed on store and Shopify order id, written in the same transaction as the order and backfilled with about 175k rows. A second create now fails with a duplicate error and is routed to the update path. The commit states the new contract: "Expiry is now a liveness backstop only — correctness comes from the claim table." [22]

### Assume webhooks get lost

Shopify's delivery is best-effort, and an order whose `orders/create` was dropped may never send another webhook. On 10 June I added an hourly sweep that asks each store for orders by `updated_at` rather than `created_at`, through the same serialized queue as the Sync button [27]. The outbound direction had followed the same rule since 21 April, when the best-effort writeback became a Redis-backed queue with backoff at 1m, 5m, 15m, 1h and 6h, a dead letter on the fifth failure, and a 30-minute sweep that re-queues recent shipments with no Shopify fulfillment [28].

### WooCommerce on the same pipeline

On 3 June I connected WooCommerce as a second platform on the same `stores` and `orders` tables, sharing the post-create pipeline with Shopify, with an SSRF guard on the store URL an operator types in. For a store where AnchorFlow fulfilled only some products, I added a SKU allowlist and a writeback that leaves a tracking note only, "so the other fulfiller's items and the order status are untouched" [29]. The one WooCommerce store sent 4 orders, between 3 June and 27 August [2]. A full platform for very few orders; it was cheap only because the pipeline was shared.

## What broke

### Twin subscriptions

On five stores, every order update on the busiest path was processed twice. Webhook registration was create-only: it asked which topics a store was missing, never how many it had. Eight duplicate subscription rows built up across five stores between 18 March and 27 May, each a live Shopify subscription delivering in parallel with its twin [30]. Each twin has its own id, so the delivery-id ledger saw two different deliveries and processed both. Measured on 18 August across those five stores: 62,831 deliveries in 24 hours, 35,127 of them (55.9%) arriving under a second after the previous delivery of the same store and topic, against 0-31% for the stores holding a single subscription [31].

Registration now deletes extras and keeps the original [30], migration 390 put a unique index on store and topic [31], and the subscription audit moved to run at boot: it had been a bare six-hour ticker that every deploy reset, so on a day with five deploys it never ran. "A repair that only runs when nobody deploys is not a scheduled repair." [32] The repository holds no measurement after the fix.

### The five-minute gate

On 28 April I added replay protection that refused any webhook whose `X-Shopify-Triggered-At` was more than five minutes old [25]. That header is the event time and does not change on redelivery, and Shopify retries a failed delivery 8x over 4 hours. So every retry of a webhook fired during a restart or outage longer than five minutes was refused [26]. On 28 May two orders created minutes after a backend restart were lost this way, and stayed invisible until the customer called 13 days later; production logs showed the same burst of rejections after every deploy [26]. On 10 June I widened the gate to 6 hours, leaving replays of processed deliveries to the ledger [26], and added the hourly sweep for anything retries can't cover [27].

## What it measured

| What | Measured |
|---|---|
| stores connected | 12: 11 Shopify, 1 WooCommerce [2] |
| orders from the largest store, top three, top five | 49.7%, 80.9%, 96.5% [3] |
| lines removed for the vendor's connector | ~9,300 [9] |
| time until the integration was restored | 26 h 55 min [10] |
| shipped orders labelled outside AnchorFlow, April and May | 16,660 and 55 [17] |
| webhooks dead-lettered by the fail-fast lock | 15,590 [20] |
| replay failures from the lock self-deadlock | 984 of 1,000 [21] |
| duplicate orders from before the lock | 16, created 2 ms apart [22] |
| twin-timed deliveries, five stores, 24 hours | 35,127 of 62,831 (55.9%) [31] |
| time a lost order stayed invisible under the five-minute gate | 13 days [26] |

## What I'd change

- Add the claim table the day I partitioned `orders`. The unique index went away with partitioning, and until June a lock stood in for a constraint.
- Make registration compare what Shopify holds with what we expect from the first day. Twin subscriptions delivered from March to August because nothing counted them.
- Test a retry before shipping a gate. The fix came with a test that a 4-hour-old retry is accepted [26]; it should have come with the gate.

## Sources

1. My own account, recorded 2026-12-02 — not a measurement. ShippingEasy's pains; why I restored the Shopify module (the vendor's Shopify order source was poor; our own could be tailored to the company); restoring it "ended up being the right choice".
2. `anchorflow` final production database, aggregate query — 12 stores: 11 Shopify, 1 WooCommerce; 11 sent orders; the WooCommerce store sent 4 orders, 2026-06-03 to 2026-08-27, measured 2026-12-02
3. `anchorflow` final production database, aggregate query — orders per store by rank: largest 49.7%, top three 80.9%, top five 96.5%; four stores under 1%; not-deleted orders 2026-03-18 to 2026-10-08 each, measured 2026-12-02
4. `anchorflow` e0ca18220 MIGRATION_PLAN.md — "Sync lag (labels print before orders appear in system)", "12 separate store syncs with rate limiting issues (120 req/min)", order sync by polling with a 30s lag, 2026-01-27
5. `anchorflow` 28e2ce936 — Shopify order sync with OAuth and webhooks, 2026-01-27
6. `anchorflow` 408ad284a — fulfillment and tracking pushed to Shopify "as a best-effort async call", 2026-02-23
7. `anchorflow` 6179d1d61 — Shopify webhook dedup by `X-Shopify-Webhook-Id` (migration 042, `webhook_deliveries`), 2026-02-25
8. `anchorflow` 9066fb648 — ShipEngine Order Sources design: "Single API key. No per-store credentials. No token refresh.", 2026-03-12
9. `anchorflow` 559d21b36 — migrate to ShipEngine Order Sources; "Removed ~9,300 lines of Shopify client, sync service, OAuth handlers", 2026-03-12 11:11
10. `anchorflow` 046f3b78c, 798c6bd48, 881539cb2 — rebuild design ("Replaces: ShipEngine Order Sources approach (removed)"), Shopify client restored from git history, sync rewired and order sources removed, 2026-03-13 13:05 to 14:06; 26 h 55 min after 559d21b36 (about 27 hours)
11. `anchorflow` 9e84a3a3c — `shopify_sync.go` at 4,281 lines and 83 touches since June, split into nine files by cluster, 2026-09-01
12. `anchorflow` 9889ef9f8 .planning/REQUIREMENTS.md — "CUT-01: Shadow/observer mode per org", 2026-03-13
13. `anchorflow` 0271c55e4 — per-store `shadow_mode`: labels refused, orders still ingested; "Operator flips shadow_mode off to go live on a per-store basis", 2026-03-13 21:18
14. `anchorflow` 3ed9ba7eb — webhook dedup fails closed (503, Shopify retries), 2026-03-13
15. `anchorflow` internal/coverage/prompt.go:16@4460c5f9e — "went live at the ShippingEasy cutover on 2026-03-18"
16. `anchorflow` final production database, aggregate query — first AnchorFlow label per store: 2026-03-18 to 2026-06-03, six stores by 2026-03-31, measured 2026-12-02
17. `anchorflow` final production database, aggregate export of shipped orders labelled outside AnchorFlow by month — 16,660 in April 2026, 55 in May, measured 2026-12-02
18. `anchorflow` ac6bf7c55, 8aaaa2078 — advisory lock against duplicate orders from concurrent webhooks (2026-03-26); try-lock after the blocking lock hit the 10s `lock_timeout` (2026-03-27)
19. `anchorflow` d3de2c826 — webhook locks to Redis `SET NX`; advisory locks "leak across pooled connections" under PgBouncer, 2026-04-07
20. `anchorflow` 76a96107e — fail-fast Redis lock dropped bursts into `failed_webhooks`: "15,590 unresolved entries had accumulated", ~12-15 live orders missing upsell items; blocking lock with a 25s wait, 2026-05-02
21. `anchorflow` 69f32566d — replay "984/1000 failures" from the update-to-create redirect re-taking its own lock, 2026-05-02
22. `anchorflow` 31b4626ef — `order_external_claims` (migration 256), backfilled ~175k rows; 16 duplicate orders created 2 ms apart; 90-day exists-check window; lock ownership token, TTL 30s to 120s; measured on production, 2026-06-09
23. `anchorflow` internal/handlers/sync.go:973-1048@4460c5f9e — the webhook handler's checks in order: HMAC signature, deliveries older than 6 hours refused, delivery-id ledger failing closed, shop domain bound to the addressed store
24. `anchorflow` 96e900ca1 — "A delivery signed for store A replayed at store B's URL verified"; shop domain bound to the store, from the 2026-09-01 security audit
25. `anchorflow` 2563d7f51 — reject Shopify webhooks older than 5 minutes (replay protection), 2026-04-28
26. `anchorflow` a532834b6 — gate widened from 5 minutes to 6 hours; `X-Shopify-Triggered-At` "does NOT refresh on redelivery"; Shopify retries 8x over 4 hours; two orders created after a restart on 2026-05-28 invisible until the customer called 13 days later; new test that a 4-hour-old retry is accepted, 2026-06-10
27. `anchorflow` a614ba649 — hourly order reconciliation sweep by `updated_at`, "webhooks are not guaranteed", 2026-06-10
28. `anchorflow` 599e0527a — durable writeback: Redis queue, backoff 1m/5m/15m/1h/6h, dead letter on the 5th failure, 30-minute reconcile sweep, 2026-04-21
29. `anchorflow` d183b0e34, 4c533b1d4 — WooCommerce connected on the shared pipeline with an SSRF guard; per-store SKU allowlist and partial writeback as a tracking note, 2026-06-03
30. `anchorflow` f85cc02cd, 4d40e061e — webhook registration was create-only; eight duplicate subscription rows across five stores, 2026-03-18 to 2026-05-27; registration now deletes extras and keeps the original, 2026-08-18
31. `anchorflow` internal/database/migrations/390_shopify_webhooks_one_per_topic.up.sql:1-40@4460c5f9e — 62,831 deliveries in 24h across five stores, 35,127 (55.9%) under a second after the previous delivery of the same store and topic, against 0-31% for single-subscription stores, measured on production 2026-08-18; unique index on store and topic
32. `anchorflow` 187d01df5 — the webhook audit runs at boot; a 6h ticker reset by every deploy never fired on a day with five deploys; "A repair that only runs when nobody deploys is not a scheduled repair.", 2026-08-18
33. `anchorflow` e832359a3 — orders partitioned by monthly range on `created_at`, 2026-03-11

Source is private; available on request.
