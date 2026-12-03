---
title: From a dashboard to a system
part: Taking over the floor
summary: Seven weeks from first commit to go-live on 18 March 2026, run beside ShippingEasy store by store, until May left 55 orders labelled anywhere else.
figure: Orders labelled in AnchorFlow and elsewhere each month: ShippingEasy still carried most of March and part of April, then almost nothing.
---
::brief

- **Problem.** Every shipping label, which pays the postage, came out of ShippingEasy, the company's shipping software before AnchorFlow [10]. By my account it was slow, could not say who did what, and printed labels before anyone knew the items were there [1].
- **What I built.** AnchorFlow, a system in Go with hand-written SQL on Postgres [13], which ran beside ShippingEasy while the stores came over one at a time [14].
- **Key decision.** Shadow mode per store, not per org: a store's orders arrived while label buying stayed off, so stores went live singly rather than all at once. The move took weeks: eight stores by 21 April [14][20].
- **Result.** Seven weeks from first commit to go-live on 18 March [10][19]. In April, 16,660 shipped orders were still labelled elsewhere; in May, 55 were [22].

I made the first commit of AnchorFlow on 27 January 2026, and the warehouse went live on it on 18 March, seven weeks later [10][19]. It ran beside ShippingEasy while the stores came over one at a time. In April, 16,660 shipped orders were still labelled elsewhere; in May, 55 were [22].

Until then the company shipped for 12 online stores out of one warehouse, and every label came out of ShippingEasy [10]. I co-managed fulfilment (picking, packing and shipping orders). By my account it was slow, its reports took around 30 minutes or failed, it could not say who had done what, and labels were printed before anyone knew whether the items were on the shelf [1]. This chapter is how a small app on ShippingEasy's API turned into the system the company ran on, and how it went live without stopping the floor, the warehouse team that picked, packed and shipped the orders.

## Milestones

::timeline

| Date | Milestone |
|---|---|
| 2025-12-23 | The alpha, my Python app on ShippingEasy's API, goes on the floor [3] |
| 2026-01-05 | Go rewrite of the alpha begins [5] |
| 2026-01-27 | First commit of AnchorFlow [10] |
| 2026-03-13 | Per-store shadow mode ships [14] |
| 2026-03-18 | Go-live: first order shipped through AnchorFlow [19] |
| 2026-04-21 | Eight stores labelling in AnchorFlow [20] |
| 2026-05 | Only 55 shipped orders labelled elsewhere [22] |
| 2026-08-31 | Production database moved to Postgres 18 [33] |

## Before: an app on someone else's API

In December 2025 I plugged ShippingEasy's API key into a Python app on Railway. Its first commit is dated 11 December [2], and on 23 December I reset its pick and pack stats "for launch" on the floor [3]. Packers scanned the label ShippingEasy had already printed, and the app recorded who picked and packed what. ShippingEasy's API identified no person, so every per-worker number was the app's own [29]. By my account it was not perfect, but it was "more than we ever thought we had" [1].

The API set the ceiling. It allowed 120 requests a minute, and the 12 stores had to be synced separately [10]. It silently ignored sort parameters, so the alpha had been "relying on non-existent sorting". Orders printed while a sync ran were missed too; the fix started each window at the previous sync's start minus two minutes, because "Missing orders is NOT acceptable" [6]. Status filters it did not recognise were ignored, and different filters all returned the same 16,907 orders [7].

The key was not purely read-only. In January the alpha pushed customer service's manual orders into ShippingEasy [8], which by my account was a demonstration for management of "what we could do if we had the power" [1].

## From the Go alpha to a plan

By my account, a developer friend told me Python wasn't ideal for this backend and to use Go, and I soon found out why [1]. The Python app's last weeks raised the Gunicorn timeout to 300 seconds and fell back to polling because "Railway doesn't support WebSocket upgrade" [4]. On 5 January I began the Go rewrite against the same database; its first commit claims 104 API routes ported [5], and by my account it took about two days [1]. Its README, doc-claimed, put one endpoint at about 4 ms against 45 ms in Python, and memory at about 30 MB against 200 MB [5].

By my account the alpha's priority wall, a warehouse screen listing the clothing units production (the department that made the clothes in-house) had to rush for orders already waiting, was what convinced management: priority had been someone's full-time job and became a five-minute task. That, and how quickly the app had come together, led the company to negotiate an API-only ShipStation/ShipEngine (the carrier API AnchorFlow would buy labels through) plan at about $9k a year, and around 1 February to ask whether I could build the real system. I said yes [1].

I had already started. AnchorFlow's first commit restates the alpha's bugs as requirements: "Sync lag (labels print before orders appear in system)", "Ghost orders stuck in 'ready' status", "Labels must print BEFORE picking (causes verification issues)" [10]. By my account the plan was mine alone, and it was not a migration: the Go alpha "was left in the dust", and for weeks I mapped the new backend by myself against the ShipStation API's specs [1]. The alpha kept running beside it. Its last commit is dated 25 March, the 831st since the rewrite began [9].

## From sandbox to production

The first plan ran five phases over ten weeks, ending with "Parallel run with ShippingEasy" and "Full cutover" [10]. In February I moved the label client to ShipStation's v2 API on the 9th, reverted it the next morning, and landed it for good on the 20th [12]. The steps to production, the live system the floor shipped on, were these.

1. **13 March.** A planning doc set the target: "start with 1-2 pilot stores running in parallel with ShippingEasy" [15]. That evening shadow mode shipped, a flag on each store that let its orders arrive and show while refusing to buy labels [14].
2. **16 March.** A go-live hardening plan: "Fix all 11 audit findings (5 must-fix, 6 should-fix)", with "No new features" [16]. I made 123 commits that day [17].
3. **18 March.** Go-live. The first order shipped through AnchorFlow at 21:35:25 UTC [19].
4. **Store by store.** Counting each store's first AnchorFlow label, the first came over on 18 March, six by 31 March and eight by 21 April [20].
5. **26–27 March.** Orders shipped through ShippingEasy had no label, tracking or cost in AnchorFlow, so I filtered them out of every report query; the next day the shadow-mode warnings came off the stores page [21].

::figure

In March, 2,293 orders were labelled in AnchorFlow and 7,029 elsewhere. In April it was 54,933 against 16,660. From May to August the monthly count labelled elsewhere was 55, 49, 87 and 12, against 68,981, 60,364, 61,364 and 48,786 in AnchorFlow [22].

On 17 March, the day before go-live, one commit of 33 audit fixes reached production at 08:18 and was reverted at 08:32 [18], a story [chapter 16](../how-i-built-it/) tells in full.

## The data model

The final database held 149 logical tables: 145 plain tables and 4 partitioned parents, whose 69 monthly partitions make 218 [23]. They carried 21,202,667 rows and 1,447 indexes in 12,298,016,447 bytes [23]. The schema lived in numbered migrations: 467 files, with production at version 478 at handoff, the notes I left on 9 September for whoever ran AnchorFlow next [26]. All SQL was hand-written through pgx, with no ORM [13]. Rows were scoped by store, with `store_id → org_id` as the join [27].

A week before go-live I partitioned `orders` by month on `created_at`, then `order_items`, `audit_log` and `stock_movements` [24]. The migration wrote down its two costs: the Shopify-order unique index lost its uniqueness, because a partitioned table's unique index must include the partition key, and foreign keys into `orders` were "intentionally NOT re-added" [25]. The first cost came due in June, when a claims table had to restore database-enforced dedup [28]; [chapter 8](../twelve-stores/) tells that story.

## Decisions

### Go, chi and pgx, and most of the plan dropped

The 27 January plan named PostgreSQL 16, Redis, Asynq, sqlc, React 18, a Hetzner or DigitalOcean VPS, and BoxHero for inventory. Its `go.mod` required only chi and pgx [10]. Within a week the frontend became Next.js as its own service and the hosting became Railway [11]. sqlc and Asynq never shipped [13]. The repo records no comparison with another language; my reason was the alpha, where by my account Go's advantages showed within days [1]. The core held: at the end `go.mod` read Go 1.27.0, chi v5.3.2 and pgx v5.10.0 [13].

### Shadow mode per store, not per org

The requirement read "Shadow/observer mode per org" [30]. The stores were consolidated into one warehouse pipeline [27], so a per-org switch would have moved all of them at once. I put the flag on the store instead: "Operator flips shadow_mode off to go live on a per-store basis" [14]. The flag shipped on the evening of 13 March, the first store went live on 18 March, and eight were labelling in AnchorFlow by 21 April [14][20].

### An audit plan instead of a roadmap

On 13 March I also wrote a ten-phase roadmap [31]. I shipped on the narrower 16 March audit plan instead [16]. The roadmap was deleted on 10 April: "Roadmap was created 2026-03-14 but never executed" [31].

## What broke: the Postgres 18 move

Production ran Postgres 17 by May [32]. On 31 August I moved it to 18, and the first path failed. At 17:49 my notes said Railway now did in-place major upgrades; at 18:57 I found the control was not on our account, so the move became a dump and restore into a new service: "Documented capability is not available capability" [33].

The risk was settings, not data. A before-and-after check captured every non-default setting, role, extension and partition count in 102 lines, and the 18 `ALTER SYSTEM` statements became a runnable file [34]. That file caught its own bug: reading `pending_restart` in the same session as `pg_reload_conf()` returned "ZERO ROWS" for a cluster that owed three restart-tier settings [34]. The nightly offsite dump pinned a Postgres 17 client that would have refused an 18 server, so its fix landed before the cutover [35]. The rehearsal measured nine minutes of data movement, 450 s of dump and 81 s of restore, not the 45–90 I had projected [36].

The live cutover took a write freeze of about 33 minutes [37]. Two settings had been dropped in transcription; I found them missing and applied them that night [38]. The move also lifted a limit. Parallel query had been pinned off by a shared-memory ceiling on the old service; with 18's `min_dynamic_shared_memory`, the top-products query fell from 2,803 ms to 886 ms on two workers [39].

## What it measured

| What | Measured |
|---|---|
| Alpha on the floor | 23 December 2025 [3] |
| First commit to go-live | 27 January to 18 March 2026 [10][19] |
| Labelled elsewhere, April then May | 16,660, then 55 [22] |
| Tables, logical and counting partitions | 149 and 218 [23] |
| Rows across the logical tables | 21,202,667 [23] |
| Postgres 18 rehearsal | 450 s dump, 81 s restore [36] |
| Postgres 18 write freeze | about 33 minutes [37] |
| Top-products query on 18 | 2,803 ms to 886 ms [39] |

## What I'd change

- Record each store's go-live when its shadow flag flips. I didn't, and the dates in this chapter were reconstructed from the final database [20].
- Test a platform feature on the real account before writing a plan around it, as the Postgres 18 notes ended up saying [33].

The floor's first work on the new system was picking and packing, which [chapter 2](../picking-and-packing/) covers.

## Sources

1. My own account, recorded 2026-12-02 — not a measurement. ShippingEasy's report times and failings, the friend's advice, the two-day rewrite, the manual-order demo, the priority wall's effect, the ~$9k/year API plan, being asked around 1 February, and the plan being mine.
2. `worker-dashboard` (the Python alpha) history — first commit 2025-12-11, measured 2026-12-02 by `git log`
3. `worker-dashboard` 08fac2e, 9e7c954 — pick and pack stats reset "for launch" on the floor, 2025-12-23
4. `worker-dashboard` b18b111, 998ffc8, 72185b9 — Gunicorn timeout raised to 300 s; "Switch to polling-only Socket.IO (Railway doesn't support WebSocket upgrade)", 2025-12 to 2026-01-03
5. `worker-dashboard-go` d13b39a, README.md — Go/Gin rewrite on the same database, "104 API routes migrated", 2026-01-05; README comparison ~45 ms to ~4 ms, ~200 MB to ~30 MB (doc-claimed)
6. `worker-dashboard-go` 04bfe70, f2842cb — "ShippingEasy API ignores sortBy/sortOrder parameters. We were relying on non-existent sorting"; orders printed during the sync were missed; next window from the sync start minus a 2-minute overlap, "Missing orders is NOT acceptable", 2026-01-26
7. `worker-dashboard-go` 7ad1898 — unrecognised status filters ignored: "all returned identical 16907" (16,907 orders), 2026-02-16
8. `worker-dashboard-go` e8c33fa — manual orders created by POST into ShippingEasy, 2026-01-06
9. `worker-dashboard-go` main history — 831 commits, 2026-01-05 to the last commit 31430c5 (a kiosk fix) on 2026-03-25, measured 2026-12-02 by `git log`
10. `anchorflow` e0ca18220 MIGRATION_PLAN.md, go.mod — first commit, 2026-01-27: pain list; "12 separate store syncs with rate limiting issues (120 req/min)"; PostgreSQL 16, Asynq, sqlc, React 18, Hetzner/DigitalOcean, BoxHero; five phases over 10 weeks ending "Parallel run with ShippingEasy" and "Full cutover"; go.mod requires only chi and pgx
11. `anchorflow` 50102054e, 68125f5ee — Next.js frontend; Railway deploy configs, 2026-02-02
12. `anchorflow` 19df6b38a, 078de88c4, 8e4461749 — ShipStation v2 client 2026-02-09, reverted 2026-02-10, landed 2026-02-20
13. `anchorflow` go.mod and docs/runbooks/architecture-walkthrough.md:15 @4460c5f9e — Go 1.27.0, chi v5.3.2, pgx v5.10.0, no sqlc or Asynq; "PostgreSQL 18 (pgx, no ORM)"
14. `anchorflow` 0271c55e4 — per-store `shadow_mode` refuses label purchase; "Operator flips shadow_mode off to go live on a per-store basis", 2026-03-13
15. `anchorflow` de0cee89b .planning/PROJECT.md:49 — "start with 1-2 pilot stores running in parallel with ShippingEasy", 2026-03-13
16. `anchorflow` 2f64ea674 — go-live hardening plan: "Fix all 11 audit findings (5 must-fix, 6 should-fix)", "No new features", 2026-03-16
17. `anchorflow` main history — 123 commits on 2026-03-16, measured 2026-12-02 by `git log`
18. `anchorflow` 38b7f0086, 673f2fa86, 9f51f7281 — 33 audit fixes across 75 files at 08:18, reverted at 08:32, reapplied at 08:40, 2026-03-17
19. `anchorflow` internal/coverage/prompt.go:16 and internal/coverage/registry.go:77-80 @4460c5f9e — went live "at the ShippingEasy cutover on 2026-03-18"; first shipped order 2026-03-18T21:35:25Z
20. `anchorflow` final production database, aggregate query — first AnchorFlow label per store, in order: first 2026-03-18, sixth 2026-03-31, eighth 2026-04-21, measured 2026-12-02
21. `anchorflow` 784351f04, 03e5a6412 — ShippingEasy orders ("no label_id, tracking, or shipping cost in our system") excluded from insights, 2026-03-26; shadow mode warnings removed, 2026-03-27
22. `anchorflow` final production database, aggregate export of shipped orders labelled in AnchorFlow and elsewhere by month — AnchorFlow / elsewhere: Mar 2,293 / 7,029; Apr 54,933 / 16,660; May 68,981 / 55; Jun 60,364 / 49; Jul 61,364 / 87; Aug 48,786 / 12, measured 2026-12-02
23. `anchorflow` final production database, aggregate query — 149 logical tables (145 plain, 4 partitioned parents), 69 leaf partitions, 218 base tables; 21,202,667 rows; 1,447 indexes; 12,298,016,447 bytes, measured 2026-12-02
24. `anchorflow` e832359a3, eb497a50d — `orders`, then `order_items`, `audit_log` and `stock_movements`, partitioned by month on `created_at`, 2026-03-11
25. `anchorflow` internal/database/migrations/082_partition_orders.up.sql:154,200 @4460c5f9e — unique index made non-unique for the partition key; FKs to `orders` "intentionally NOT re-added"
26. `anchorflow` docs/HANDOFF.md:71 @4460c5f9e — 467 migration files, prod at version 478
27. `anchorflow` PRODUCT.md:31 @4460c5f9e — the stores "consolidated into a single warehouse pipeline", with `store_id → org_id` as the scoping join
28. `anchorflow` 31b4626ef, internal/database/migrations/256_order_external_claims.up.sql:3-10 — unique index lost at partitioning; prod "carries 16 duplicate orders"; claim table restores database-enforced dedup, 2026-06-09
29. `worker-dashboard` d481388 — per-worker picks, packs and units from the app's own activity log; workers scanned the tracking number on the label ShippingEasy had printed, and ShippingEasy's API identified no person, 2025-12-15 (repo not on hand; checked against the precursor-alpha dossier)
30. `anchorflow` 9889ef9f8 .planning/REQUIREMENTS.md:49 — "CUT-01: Shadow/observer mode per org", 2026-03-13
31. `anchorflow` cf1a8d4d1, d510da11a — roadmap of 10 phases, 2026-03-13; deleted 2026-04-10, "Roadmap was created 2026-03-14 but never executed"
32. `anchorflow` f433540b1 — CI bumped to Postgres 17 "to match prod", 2026-05-11
33. `anchorflow` ad92dec68, 8b9873935 — in-place upgrade claimed at 17:49, then "the in-place upgrade isn't on this account … Documented capability is not available capability" at 18:57, 2026-08-31
34. `anchorflow` a496f4769, 8b1dfbb3e — before/after snapshot, 102 lines against prod; 18 ALTER SYSTEM statements as a file; `pending_restart` "returned ZERO ROWS" for a cluster owing three restart-tier settings, 2026-08-31
35. `anchorflow` 643669d50 — "the nightly dump would have died the moment prod hit 18", 2026-08-31
36. `anchorflow` 9b8653e1c — rehearsal: "9 minutes of data movement measured (450s dump + 81s restore), not the 45-90 projected" (nine minutes; 450 s and 81 s; 45–90), 2026-08-31
37. `anchorflow` docs/stack-roadmap-2026-08-28.md:66-67 @4460c5f9e — dump/restore into the new service, 18.6, "~33 min write freeze", 2026-08-31
38. `anchorflow` 6c950884d — two settings dropped in transcription, applied to the live 18 cluster that night, 2026-08-31
39. `anchorflow` 4ac6e554f — PG18's min_dynamic_shared_memory retires the /dev/shm constraint that pinned parallel workers to 0; measured on prod 18.6: GetTopProducts 2,803ms serial vs 886ms with 2 workers (2,803 ms to 886 ms), 2026-08-31

Source is private; available on request.
