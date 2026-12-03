---
title: How one system ran a 12-store company
project: anchorflow
summary: I replaced a 12-store company's shipping software with a system built around how it worked. It labelled 319,584 orders and ran fulfilment, production, inventory and CS.
role: Co-manager of fulfilment; designed, built and ran the system
timeline: 2025-12 to 2026-09
stack: Go, Chi, PostgreSQL 18, Redis, Next.js, TypeScript, Shopify, WooCommerce, ShipStation API, Railway
status: Labelled the floor's orders from 2026-03-18 to 2026-09-15; I left the company on 2026-09-08
order: 1
figure-milestones: The project's phases and milestones, from the alpha in December 2025 to the last AnchorFlow label on 15 September 2026, each with the chapter that tells it.
figure-labels: Every label the floor bought in AnchorFlow, added up day by day by when it was labelled, from 23 March to the last on 15 September; each dot is the total at a month's end.
figure: The company on one system: each department, the screens it used, and what flowed in and out.
---
::brief

- **Problem.** Twelve online stores shipped from one warehouse on ShippingEasy. Reports took half an hour or failed, labels printed before anyone knew the items were on the shelf, and production's rush list lived on sticky notes, by my account [1].
- **What I built.** AnchorFlow: one Go service over PostgreSQL and Redis, with a Next.js app on every screen, that fulfilment, production, inventory, customer service and management all worked in.
- **Key decision.** Buy only the carrier API and build everything else around how each department worked, then go live alongside ShippingEasy on 18 March rather than switch in one day [1][5].
- **Result.** 319,584 orders labelled [14] and $2,164,335 of postage bought through it [15]; by May only 55 shipped orders a month were labelled anywhere else [6].

## The short version

I co-managed fulfilment at an e-commerce company that shipped for 12 online stores out of one warehouse. Everything ran on ShippingEasy. Reports took half an hour or failed, labels misprinted, nobody could see who had done what, and production's priority list lived on a Google Sheet and sticky notes. That is my account of it, and so is every figure I give from memory below; I mark each one. [1]

In December 2025 I plugged ShippingEasy's API key into a small Python app that scanned labels and showed who was picking and packing what. It was on the floor by 23 December [2]. Two weeks later I rewrote it in Go in about two days [3][1]. It was not perfect, but it was more than the company had ever had. Its priority wall turned what had been someone's full-time job into a five-minute task, by my account [1]. That, and how quickly the app had come together, gave management the confidence to negotiate an API-only plan with ShipStation (about $9k a year, my account) and ask whether I could build the real thing [1].

I had already started. The first commit of AnchorFlow is dated 27 January 2026, and it opens with the problems I wanted gone: "Labels must print BEFORE picking", "12 separate store syncs with rate limiting issues" [4]. I spent weeks mapping the backend against the carrier API's specs [1], and the warehouse went live on it on 18 March, seven weeks after that first commit [5]. In May, only 55 shipped orders were labelled anywhere else [6].

This is the story of that system: built around how one company actually worked, until every department ran on it.

## Before: one tool, every department

Each line below is my account of how the department worked on ShippingEasy, paired with what replaced it. [1]

- **Fulfilment** (my department). Batches were assigned by hand, and I put bin locations on packing slips "so we kind of had a chance". Labels were printed before anyone knew whether the items were on the shelf. Afterwards, pickers scanned QR codes on phones and iPads [1], and a label was bought only at the pack station, once the order was in hand [7].
- **Production**. Every morning someone exported an unshipped-products report and parsed it in Excel to decide which apparel to make. From late May a job at 00:05 pushed the night's full demand to production, replacing the daily CSV upload into the production system [8].
- **Priority**. An order missing a unit got a sticky note with the SKU written on it, and a Google Sheet listed what production had to rush. Afterwards, priority went through several designs, among them a ledger that never pushed the same order line twice [24] and, last, the Bridge, which netted demand against stock and work already in progress [25].
- **Customer service**. CS created manual orders in ShippingEasy, and once a manual label was printed that unit became a priority. In AnchorFlow they used its own manual-order form, which pushed the order to the store [9].
- **Inventory**. "How many of this are in the queue?" meant exporting a CSV, pasting it into Excel and building a pivot table for one product, about five minutes each time, by my count [1]. An unshipped-units-by-SKU report answered it for every product at once [10].
- **Management** relied on me to pull ShippingEasy reports. Exports longer than about two weeks could take around 30 minutes, by my account [1]. The year-to-date shipped-products report in AnchorFlow went from 5,292 ms to 87 ms once it was precomputed, measured on the live system [11]. Managers also got the Daily, a 06:00 weekday report on what had happened yesterday and what could ship today [12], and a Slack agent they could ask: 328 questions from people in July and 273 in August [13].

## By the numbers

Measured on the final production database, whose dump ran to 8 October 2026; each window is in its source. The first AnchorFlow order shipped on 18 March, and the floor bought its last AnchorFlow label on 15 September.

::stats

| What | Measured |
|---|---|
| orders labelled in AnchorFlow | 319,584 [14] |
| postage bought through it | $2,164,335 [15] |
| orders labelled on the median weekday, April to August | 2,762 [16] |
| orders labelled on the busiest day, 4 May | 5,615 [16] |
| orders received 18 March to 8 October that arrived in the midnight hour | 54.0% [17] |
| median order to label for stock-only orders, by month, placed 20 May to 10 September | 9.4–10.6 h [18] |
| share of labels on Priority Mail, April to July | 9.0% → 0.2% [27] |
| stores (11 Shopify, 1 WooCommerce) | 12 [19] |
| days with a commit, first commit to my last day | 175 of 225 [20] |

Most of the company's orders were supplement subscriptions that renewed just after midnight. 213,739 of the 395,650 orders received by the final dump arrived between 00:00 and 00:59 [17]. Counted instead by placement time, over every not-deleted order to the final dump, 207,347 of the 216,032 orders placed 00:00–00:59 Chicago time (96.0%) carried a subscription tag [26]. That one fact shaped the whole system: a midnight roster of exactly what had come in and what apparel had to be made, a morning wave on the floor, and a day measured in hours from order to label.

By my account about 14 pickers and packers, about 10 people in customer service, 8 to 10 managers and 2 in production used it [1].

::figure labels

The total reached 57,217 labels by the end of April, 186,547 by the end of June and 296,787 by the end of August, and stopped at 319,584 on 15 September [14].

## The company on one system

::figure

AnchorFlow was one Go service over PostgreSQL and Redis, a Next.js app on every screen, and print agents at the pack stations. Orders arrived from the stores by webhook; labels were bought through the ShipStation/ShipEngine API; the night's demand went to production; Slack carried the Daily and an agent that answered questions from the data, and Discord carried the alerts. Every department in the figure worked in the same database, so a question that once took an export and a pivot table became a query.

Some parts of the system sit under no single department above. The box each parcel shipped in is [chapter 4](/cases/anchorflow/packaging-and-the-fit-engine/), and the rate engine that priced it is [chapter 5](/cases/anchorflow/the-rate-engine-and-costs/): it took Priority Mail from 9.0% of labels in April to 0.2% in July [27], which at April's prices is worth about $49k a month, an estimate whose assumption chapter 5 gives [28]. The orders from the 12 stores came in through [chapter 8](/cases/anchorflow/twelve-stores/)'s integration; the floor saw its own numbers on the wall in [chapter 9](/cases/anchorflow/screens-on-the-floor/); [chapter 10](/cases/anchorflow/race-conditions/) covers the guards on buying a label; and [chapter 13](/cases/anchorflow/security-and-permissions/) covers who could do what.

## Timeline

The map shows the five phases of the project and where each milestone falls; the table under it gives the source for each date.

::figure milestones

::timeline

| Date | What happened |
|---|---|
| 2025-12-23 | The Python alpha goes live on the floor [2] |
| 2026-01-05 | The alpha is rewritten in Go [3] |
| 2026-01-27 | First commit of AnchorFlow [4] |
| 2026-03-18 | The warehouse goes live on AnchorFlow, alongside ShippingEasy [5] |
| 2026-05 | Orders labelled outside AnchorFlow fall to 55 for the month, from 16,660 in April [6] |
| 2026-05-21 | The midnight roster fires every night at 00:05, replacing the morning upload [8] |
| 2026-06-10 | Serial Pack Mode: the label is bought only when the packer presses Enter [29] |
| 2026-07-15 | The Daily ships, and labels are rated on the box the packer picked [12][30] |
| 2026-07-21 | The Bridge: production's rush list computed from demand, stock and work in progress [25] |
| 2026-08-25 | Clerk is removed; sign-in runs on my own auth [21] |
| 2026-08-31 | The production database moves to Postgres 18 [31] |
| 2026-09-01 | A read-only audit of the operational surface [22] |
| 2026-09-08 | My last day at the company [20] |
| 2026-09-09 | I write the handoff the next morning [23] |
| 2026-09-15 | The floor's last label on AnchorFlow [14] |

## Terms used in this case study

The warehouse, the company and the code each had their own words. This is what each one means here.

- **The floor.** The warehouse team that picked, packed and shipped the orders, and the room they worked in.
- **Fulfilment.** Picking, packing and shipping orders; the department I co-managed.
- **Label.** A shipping label bought from a carrier, USPS or UPS. Buying it pays the postage, so a labelled order is one that has been paid to ship.
- **Pick, pack and the wave.** Picking pulls an order's items off the shelves; packing boxes it at a pack station, where AnchorFlow bought the label. A wave is a batch of orders picked together on one cart, oldest first.
- **Tote.** A container on the picking cart that holds one order.
- **Serial Pack Mode.** The pack screen that shows one order at a time and buys its label only when the packer presses Enter.
- **Rate engine.** The code that priced every label across the carriers and took the cheapest rate that kept the delivery promise.
- **Priority Mail and Ground Advantage.** Two USPS services. Priority Mail is faster and cost far more per label.
- **Production.** The department that made the company's clothes in-house, after the orders arrived.
- **The production system.** The separate software production worked from. AnchorFlow sent it what to make.
- **The midnight roster.** The job that ran at 00:05 every night and sent production every order line that came in the day before.
- **Priority** (not Priority Mail). An order that was waiting on a piece of clothing production had not made yet. The priority list was the units production had to rush. It began as sticky notes and a Google Sheet, then went through five designs: a wall, an export and a button, a machine reconciler, a manual pusher with a ledger, and the Bridge.
- **Deficit.** The units still needed: demand, minus stock on hand, minus units already being made.
- **The Bridge.** The console, from July 2026, that computed the deficit and sent production its rush list.
- **The wall.** A TV on the warehouse wall showing the floor's live numbers.
- **The Daily.** A report posted to Slack at 06:00 on weekdays: what happened yesterday and what could ship today.
- **The Slack agent.** An AI assistant in Slack that answered managers' questions from the database.
- **MCP.** Model Context Protocol, a standard way to give an AI model tools. AnchorFlow's MCP server let a manager's own Claude read the data with that manager's permissions.
- **ShippingEasy.** The shipping software the company ran on before AnchorFlow.
- **ShipStation and ShipEngine.** The carrier API that AnchorFlow bought labels through.
- **Webhook.** A message a store sends the moment something happens, such as a new order.
- **Lease and claim.** A short hold one pack station takes on an order, so that no other station or process can buy its label at the same time.
- **Leader.** The one running copy of the service allowed to run timed jobs, so that each job runs once.
- **PITR.** Point-in-time recovery: restoring the database as it stood at a chosen moment.
- **The fit engine and the ladder.** The code that suggested a box at the pack station. The ladder asked the store's rules first, then a 3D fit, then the boxes packers had used before.
- **The alpha.** The small app I built on ShippingEasy's API in December 2025, before AnchorFlow existed.
- **Go-live.** 18 March 2026, the first day the floor shipped with AnchorFlow.
- **My last day.** 8 September 2026, my last day at the company. I wrote the handoff the next morning, and the floor kept labelling on AnchorFlow until 15 September.
- **The handoff.** The notes, open issues and deadlines I left on 9 September for whoever ran AnchorFlow next.
- **SKU.** Stock-keeping unit: the code for one product in one size and colour.
- **Production, the environment.** The live system the floor shipped on, as opposed to a test copy. Where a chapter means this rather than the department, it says so.
- **Shadow mode.** New code running beside the old path, recording what it would have done without being allowed to act.
- **Doc-claimed.** A figure stated in a project document, not one I measured.
- **"By my account".** From my own memory, not a measurement. Every such figure says so.
- **CS.** Customer service.

## Chapters

Sixteen chapters, each one part of the system: what the company did before, what I built, the decisions, what broke, and what it measured.

::chapters

## How I worked

I built it with Claude Code as my pair programmer throughout. I chose the problems, designed the system, reviewed the changes, ran the deploys and the database, and was on the floor while it ran. My first rule for working with the model became "inference is not measurement", because it would assume and fill gaps with things that sounded right. Every number in these pages is measured, from the repository or the final production database, and cites its source; the few that are mine say so.

## Sources

1. My own account, recorded 2026-12-02 — not a measurement. Team sizes, report times, the five-minute pivot, the priority wall's effect and the ~$9k/year API plan.
2. `worker-dashboard` (the Python alpha) 08fac2e, 9e7c954 — pick and pack stats reset "for launch" on the floor, 2025-12-23
3. `worker-dashboard-go` d13b39a — the alpha rewritten in Go (Gin), 104 API routes ported, as claimed in the commit message, 2026-01-05
4. `anchorflow` e0ca18220 MIGRATION_PLAN.md — first commit; pain points "Labels must print BEFORE picking" and "12 separate store syncs with rate limiting issues (120 req/min)", 2026-01-27
5. `anchorflow` internal/coverage/registry.go:78-80 and internal/coverage/prompt.go:16 @4460c5f9e — the ShippingEasy cutover on 2026-03-18, first AnchorFlow shipped order at 2026-03-18 21:35:25Z
6. `anchorflow` final production database, aggregate query — shipped orders labelled outside AnchorFlow, by month: 16,660 in April 2026, 55 in May, measured 2026-12-02
7. `anchorflow` fc12ee52f, c71b3112b — QR codes for bins (2026-03-03); "Labels are ONLY created at the pack station, never during picking" (2026-04-11)
8. `anchorflow` 9e30c30f7, 854aaf926 — midnight roster push at 00:05 replaces the operator-driven CSV upload, code landed 2026-05-19; firing nightly by 2026-05-21
9. `anchorflow` b0911fb69 — manual order creation, and tracking which user packed each order, 2026-02-26
10. `anchorflow` 46b77d232 — unshipped-products report by SKU, rebuilt 2026-04-21
11. `anchorflow` f7a547cb0 — Shipped Products rollup, year to date 5,292 ms to 87 ms, measured on production, 2026-07-15
12. `anchorflow` 9486cf4ce — The Daily, a 06:00 weekday report on yesterday and today, 2026-07-15
13. `anchorflow` final production database, aggregate query — Slack agent sessions asked by people: 328 in July 2026, 273 in August, measured 2026-12-02
14. `anchorflow` final production database, aggregate export of labels per day — 319,584 labelled orders (label set, not deleted), by labelled time 2026-03-23 to 2026-09-15; running total 57,217 by 2026-04-30, 186,547 by 2026-06-30, 296,787 by 2026-08-31, measured 2026-12-02
15. `anchorflow` final production database, aggregate export of labels and postage per day — postage $2,164,335.61 over the 319,584 labelled orders, measured 2026-12-02
16. `anchorflow` final production database, aggregate export of labels per day — weekdays April to August 2026: median 2,762 orders labelled a day; maximum 5,615 on 2026-05-04, measured 2026-12-02
17. `anchorflow` final production database, aggregate export of order arrivals by weekday and hour — 213,739 of 395,650 orders (54.0%) arrived 00:00–00:59 Chicago time, 2026-03-18 to 2026-10-08, measured 2026-12-02
18. `anchorflow` final production database, aggregate query — orders with no production units, placed 2026-05-20 to 2026-09-10: median order to label 9.4 to 10.6 hours by month, measured 2026-12-02
19. `anchorflow` final production database, aggregate query — 12 stores: 11 Shopify, 1 WooCommerce, measured 2026-12-02
20. `anchorflow` main history — commits on 175 of the 225 days from 2026-01-27 to 2026-09-08 (my last day at the company), in 1,651 distinct clock-hours, measured 2026-12-02 by `git log`
21. `anchorflow` 85b94c786, 0708bc4fd — first-party auth landed behind a flag on 2026-08-24; Clerk ripped out of the frontend on 2026-08-25
22. `anchorflow` e23e15a4e docs/audits/2026-09-01-ops-surface-audit.md — the read-only ops-surface audit, 2026-09-01
23. `anchorflow` docs/HANDOFF.md@4460c5f9e — the handoff, "Last verified: 2026-09-09"
24. `anchorflow` 02cc27598 — the manual priority pusher and its `priority_sends` ledger, deduplicated per order line, 2026-07-03
25. `anchorflow` 3f9931eb0, dd59e8abf — the needs compute over production's in-flight work behind the Bridge, and the Bridge console, 2026-07-21
26. `anchorflow` final production database, aggregate query — of the 216,032 orders placed 00:00–00:59 Chicago time, 207,347 (96.0%) carried a subscription tag; every not-deleted order to the final dump of 2026-10-08, measured 2026-12-02
27. `anchorflow` final production database, aggregate export of labels by month and service — `usps_priority_mail` share of labels: March 2026 33 of 2,289 (1.4%); April 4,927 of 54,928 (9.0%), average $18.06 against $7.77 for `usps_ground_advantage`; May 2,562 (3.7%); June 388 (0.6%); July 123 of 61,409 (0.2%); August 407 of 48,831 (0.8%), average $32.72; measured 2026-12-02
28. Estimate, not a measurement: (4,927 − 123) Priority labels × ($18.06 − $7.77) is about $49k a month, assuming each could have gone Ground Advantage; inputs from item 27
29. `anchorflow` ba8a1c294 docs/plans/2026-06-10-serial-pack-mode.md — Serial Pack Mode: "the label does not exist until the packer commits", 2026-06-10
30. `anchorflow` e60c5f1fe — labels rated and bought on the box the packer picked, 2026-07-15
31. `anchorflow` docs/stack-roadmap-2026-08-28.md:66-67@4460c5f9e — production moved to Postgres 18.6 by dump and restore, 2026-08-31

Source is private; available on request.
