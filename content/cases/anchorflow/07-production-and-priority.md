---
title: Production, the midnight roster and priority
part: Orders, postage and production
summary: Every night a 00:05 report, the midnight roster, told the apparel department exactly what to make. A netting rule I added in June withheld units; after I removed it, units never sent fell from 8.2% to 1.1%.
figure-clock: Each hour's share of all orders that arrived and of all labels bought, Chicago time: the orders came at midnight and the labels in the working day.
figure: Order arrivals by weekday and hour, Chicago time; the dark column on the left is the midnight hour, when supplement subscriptions renewed.
---
::brief

- **Problem.** By my account, the two people in production, the department that made the company's clothes in-house, worked out every morning, by hand, what had come in overnight and which shirts it needed [1].
- **What I built.** The midnight roster, a job at 00:05 Chicago that sent production every unshipped order line from the day before [3], and five designs for priority: the units production had to rush for orders already waiting.
- **Key decision.** On 3 July I deleted the automatic reconciler, which pushed deficits (units still needed) to production itself, and made priority operator-driven: a person decided what to rush [24]. That gave up automatic pushes after the deficit number had oscillated for weeks [22].
- **Result.** After I removed the netter, a June rule that held back units, the share of units never sent to production fell from 8.2% to 1.1% [30]. July was also a slow month, so the fall is not the fix alone [1].

Production was the department that made the company's clothes, in-house and after the order arrived. Most of the company's orders, though, were supplement subscriptions that renewed in the midnight hour: 213,739 of the 395,650 orders that arrived between 18 March and 8 October 2026 came in between 00:00 and 00:59 Chicago time [2]. By my account, the two people in production worked out every morning, by hand, what had come in overnight and which shirts it needed [1].

From late May a job at 00:05 did that work instead. Every night AnchorFlow pushed the midnight roster to the production system, the separate software production worked from: every unshipped line from the day before, for production to make [3]. From 22 May it recorded exactly what it had asked for [6]. Its worst stretch was my own doing: from 10 June to 3 July, a rule I added to the roster held back units that should have gone to production [29][24].

::figure

Each row is a weekday and each column an hour. The busiest cell is Thursday's midnight hour, 31,510 orders between 18 March and 8 October, out of 395,650 in all [2].

::figure clock

Side by side, the two clocks barely overlap. 54.0% of orders arrived in the midnight hour [2], while the floor, the warehouse team that picked, packed and shipped the orders, bought 299,762 of its 319,584 labels (shipping labels bought from a carrier, which pay the postage) between 07:00 and 15:59, and the busiest hour for labels was 08:00, with 16.8% of them [33].

## Milestones

::timeline

| Date | Milestone |
|---|---|
| 2026-02-24 | "production" status removed; every imported order set straight to ready [4] |
| 2026-04-13 | The alpha's priority wall ported into AnchorFlow [9] |
| 2026-05-21 | Midnight roster firing nightly; a double fire mirrors 2,744 lines twice [7] |
| 2026-06-10 | On-hand netting added to the roster [29] |
| 2026-06-28 | One HTTP 500 strands the night's 1,695 orders [21] |
| 2026-07-03 | Netter and automatic reconciler deleted; priority becomes operator-driven [24] |
| 2026-07-21 | The Bridge: a read-only needs compute over production's state [17] |
| 2026-09-01 | Roster deals mystery tees across real colour SKUs [26] |

## Before: a morning report, a spreadsheet and sticky notes

The morning count started from the unshipped-products report of ShippingEasy, the shipping software the company ran on before AnchorFlow, parsed in Excel [1]. Priority was worse. An order missing a unit got a sticky note with the SKU written on it by hand, a Google Sheet listed the priority units, and the production manager checked the sheet and made them. It was "a nightmare" [1].

The make-list reached production as a 15-column CSV that an operator uploaded into the production manager's app [3], which ran on a Raspberry Pi [11]. AnchorFlow did not help at first. On 24 February I removed the "production" status entirely and set every imported order straight to ready [4], so until April the system had no idea that a shirt might not exist yet.

## The midnight roster

The roster's code landed late on 19 May, and by 21 May it was firing every night [3][7]. At 00:05 Chicago it pulled every unshipped order line for the previous day, the full intake rather than a deficit calculation, and posted it to production as JSON in place of the CSV upload [3]. It was one day wide: a line was offered to production exactly once, on the day after its order date, and nothing offered it again [5]. That made it a timestamp of exactly what came in and exactly what apparel had to be made.

After each successful push the roster minted one `order_units` row per unit, as proof that the ask landed [6]. On 21 May the roster fired twice in one night, and production mirrored 2,744 order lines twice [7].

By August the system was asking production for 107,363 units a month, against 102,355 in July [8]. Production stopped parsing reports; by my account the list "automatically appeared in their app" [1].

## Five designs for priority

Priority was the workflow for missing apparel units: orders already waiting on a shirt that had not been made, asked for ahead of the normal run. Between April and August it went through five designs.

1. **A wall** (13 April). I ported the priority wall of the alpha, the small app I built on ShippingEasy's API in December 2025, the screen that had convinced management ([chapter 1](../from-a-dashboard-to-a-system/)) [9]. On 24 April I deleted it, because production's job list now showed the whole pipeline: "The priority wall existed only because we lacked that visibility" [10].
2. **An export and a button** (24 and 28 April). AnchorFlow computed the deficit, demand minus inventory minus what was already in the pipeline, and showed it on screen [10]. A Push to Production button replaced the CSV download [11].
3. **A machine reconciler** (11 May). A worker computed deficits and pushed them into production's priority queue itself [12]: every 60 seconds as first built, then that same night once a day at midnight, as production was used to, then every 60 seconds again from 19 May [12][13]. Its mirror table logged 4,057 pushes, and 3,310 of them ended cancelled [14].
4. **A production-blind manual pusher** (3 July). An admin reviewed open apparel demand and pushed it, and a ledger keyed on the order line meant a daily re-run never pushed the same line twice [15]. It carried 418 units in July and 47 in August [16].
5. **The Bridge** (21 July). A read-only needs compute over local mirrors of production's state [17]: deficit = demand − on hand − in flight − pending priority [18]. A person pressed Compute, then pushed. Until 10 August its make-list was a CSV that someone retyped into the priority queue; from then it pushed directly, sending the deficit allocated oldest order first, never the raw demand [19].

On 20 August, 60 of the Bridge's 71 deficit units turned out to have been rostered within four days with nothing yet built; counting units already asked for took the deficit from 71 to 11 [20].

## Decisions

### Lose a night or send it twice

The double fire forced a choice about the roster's bookmark, the date it had last sent. I claimed it before posting, because AnchorFlow could not tell a post production had committed from one it never received: "Loss-of-day is recoverable… double-write is the bug" [7]. On 28 June one HTTP 500 from production came back after the claim had already advanced, and the night's 1,695 orders were stranded until the next day's fix [21]. The missed-roster alert checked when the job last ran, which the claim had just updated, so nothing noticed [21]. The fix on 29 June reversed the trade: retries with backoff, advance only after a successful push, catch up as many as 7 days, and leave double fires to production's own idempotency [21].

### Take the machine out of priority

By July the deficit number had oscillated for weeks, partly because hand pushes made straight to production were recorded nowhere the engines read [22]. The alternative I built on 2 July was a SKU-level engine behind a flag, on the argument that per-order keys slip whenever an interchangeable unit ships to a neighbouring order [23]. On 3 July I chose neither: I deleted the automatic reconciler along with the roster's netter, 2,158 lines, and made priority operator-driven: a person decided what to rush [24].

### Deal mystery tees into colours

This was my idea. A mystery tee is one SKU per size with no components in Shopify; the customer doesn't pick the colour, and higher tiers held several shirts. By my account, production had to guess how many to make and in which colours [1]. The production system never tracked the mystery SKU itself: it had been pushed 7 nights running, 337 units, and never appeared in production's in-flight feed [25].

On 1 September the roster began dealing each mystery line round-robin across real colour SKUs, with a cursor per mystery SKU that carried across the night: 7 units over 3 colours dealt 3/2/2 [26]. My plan had been to refuse a line longer than its colour set, but lines of 74 and 40 units existed in the previous 90 days, and refusing one would cost the whole night's push, so colours repeated instead [27]. On the first dealt night production staged 102 units across 12 colour rows, 34 of them navy [28]. By my account it "solved a massive pain" [1].

## What broke: the rule that ate our units

**Symptom.** Units went missing. By my account, "I was SO confused where all of our units were and why we were missing so much" [1]. Orders waited on shirts production had never been asked to make.

**Diagnosis.** On 10 June I had added on-hand netting to the roster [29]. Agreed with production, it subtracted shelf stock from the night's demand: each order's own allocations first, then the SKU's free pool, on hand minus allocated, greedily in roster order. A netted line was "neither pushed nor minted" [29], so production never heard of it. The commit that deleted it says it "over-credited and stranded units for ~2 weeks" [24]. My reading of the code now: it read the free pool every night but never reserved what it credited, so the same shelf units could excuse a new night's orders while the orders they had excused the night before still waited [29]. And because the roster was one day wide [5], a line it netted was never offered again.

For units still unshipped at their roster, in SKUs production made, the share never sent to production was 6.2% for order dates 05-25 to 06-09, 8.2% while the netter ran, and 1.1% from 07-02 to 08-09 [30]. Units never sent and then shipped more than four days after the order ran 36 to 64 a day from 06-04 to 06-09, 126 on 06-10, and 143 to 195 a day from 06-16 to 06-30 [30]. It is a proxy: lines pushed later as priority also mint, which lowers the never-sent share.

**Fix.** On the night of 1 July, 520 units sat pending in production's priority queue from pushes made by hand [22]. On 3 July I deleted the netter, and the roster went back to sending "the full un-netted book" [24]. On 10 July the priority deficit still read 1,160 units, or 1,048 once units already pushed were credited by SKU [31]. I remember it as around 1,000 priority units [1]. July was also a slow month, so production and the floor caught up [1]; the fall to 1.1% [30] is not the fix alone.

## What it measured

| What | Measured |
|---|---|
| Orders arriving 00:00–00:59 Chicago, 18 Mar–8 Oct | 213,739 of 395,650, 54.0% [2] |
| Units asked of production | 102,355 in July, 107,363 in August [8] |
| Order lines mirrored twice by the double fire | 2,744 [7] |
| Orders stranded by one HTTP 500 | 1,695 [21] |
| Reconciler pushes that ended cancelled | 3,310 of 4,057 [14] |
| Units through the manual pusher | 418 in July, 47 in August [16] |
| Units never sent, before / during / after the netter | 6.2% / 8.2% / 1.1% [30] |
| Never sent and shipped late, worst days | 143 to 195 a day [30] |
| Median order to label by month, orders placed 20 May–10 Sep, stock-only vs made-to-order | 9.4–10.6 h vs 46.7–96.3 h [32] |

## What I'd change

- Run the netter in shadow first, logging what it would have withheld next to the never-sent count, before letting it remove a single line.
- Make every ask provable from the other side on day one. Production answered HTTP 200 even for SKUs it did not know [25]; the check that caught it came in September.

The roster was one of the jobs that ran on a clock, which is [chapter 11](../what-ran-without-a-human/).

## Sources

1. My own account, recorded 2026-12-02 — not a measurement. Production's morning report and Excel, the sticky notes and Google Sheet, two people in production, the alpha's priority board and management, mystery tees as my idea, how I found the netter, "around 1,000 priority units", July as a slow month.
2. `anchorflow` final production database, aggregate export of order arrivals by weekday and hour — 213,739 of 395,650 orders (54.0%) arrived 00:00–00:59 Chicago time; busiest weekday-hour cell 31,510, 2026-03-18 to 2026-10-08, measured 2026-12-02
3. `anchorflow` 9e30c30f7 — midnight roster at 00:05 CDT replaces the operator-driven 15-column CSV upload; all unshipped order lines for the day, not deficit math, 2026-05-19
4. `anchorflow` ead65e064 — production status removed; imported orders land in ready, 2026-02-24
5. `anchorflow` 55ad7d2b4 — the roster is one day wide: a line is offered to production exactly once, on the day after its order date, 2026-08-20
6. `anchorflow` 6c423b8e2 — mint `order_units` after each roster push; duplicate priority pushes without it, 2026-05-22
7. `anchorflow` 854aaf926 — roster double fire mirrored 2,744 order_items twice; watermark claimed before the POST, "Loss-of-day is recoverable", 2026-05-21
8. `anchorflow` final production database, aggregate query — `order_units` minted (units asked of production): 102,355 in July 2026, 107,363 in August, measured 2026-12-02
9. `anchorflow` 0f6eb5486 — priority production system with wall locations 1–100, 2026-04-13
10. `anchorflow` 5a31727f7 — priority wall deleted (~1,750 LOC); Production Export with deficit = demand − inventory − pipeline, 2026-04-24
11. `anchorflow` 522de5907 — Push to Production button replaces the manual CSV download, by webhook to the production manager's Pi, 2026-04-28
12. `anchorflow` 5d8fb719b — automatic priority reconciler and `priority_pushes` mirror, 2026-05-11
13. `anchorflow` 9af5ff3d6, cbae50980 — reconciler once a day at midnight, mirroring production's CSV cadence (2026-05-11); moved to a 60 s ticker (2026-05-19)
14. `anchorflow` final production database, aggregate query — `priority_pushes`: 4,057 rows, 3,310 cancelled, 715 fulfilled, 32 pending, 2026-05-12 to 2026-06-24, measured 2026-12-02
15. `anchorflow` 02cc27598 — production-blind manual priority pusher; `priority_sends` ledger unique per order line, 2026-07-03
16. `anchorflow` final production database, aggregate query — `priority_sends` units pushed: 418 in July 2026, 47 in August, measured 2026-12-02
17. `anchorflow` 3f9931eb0, dd59e8abf — needs compute over a local mirror of production's in-flight snapshot, and the Bridge console, 2026-07-21
18. `anchorflow` internal/services/bridge_needs.go:586@4460c5f9e — deficit = demand − on hand − in flight − pending priority
19. `anchorflow` 906565021 — the Bridge pushes its make-list to priority instead of a hand-keyed CSV; deficit allocated oldest-order-first, never the demand, 2026-08-10
20. `anchorflow` a0992efd4 — asked lane: 60 of 71 deficit units rostered within four days; deficit 71 → 11 units, 2026-08-20
21. `anchorflow` ca7da29c2 — one HTTP 500 advanced the watermark and stranded 1,695 orders on 2026-06-28; retries, advance-on-success, 7-day catch-up, missed-roster alert fixed, 2026-06-29
22. `anchorflow` c7583985f — hand pushes recorded nowhere the engines read; 520 pending units on the night of 2026-07-01; "the oscillation the deficit number showed for weeks", 2026-07-02
23. `anchorflow` 0c4edb2e9 — SKU-level deficit engine behind a flag, off by default, 2026-07-02
24. `anchorflow` 2d544e5ea — automatic reconciler and roster on-hand netter deleted, 2,158 lines removed by `git show --stat`; "over-credited and stranded units for ~2 weeks"; roster pushes "the full un-netted book", 2026-07-03
25. `anchorflow` 8dae58108 — mystery SKU pushed 7 consecutive nights (337 units) and never seen in production's feed; production answers 200 for unknown SKUs, 2026-09-01
26. `anchorflow` b0d6140e3 — roster deals mystery lines round-robin across colours; 7 units over 3 colours is 3/2/2, 2026-09-01
27. `anchorflow` 4e36769c0 — refusing long lines rejected: lines of 74 and 40 units in the 90 days to 2026-09-01
28. `anchorflow` f51ecafc8 — first dealt roster: production staged 102 units across 12 colour rows, 34 navy, 2026-09-02
29. `anchorflow` fb2ce47ad — on-hand netting before the midnight push; netted lines "neither pushed nor minted", 2026-06-10
30. `anchorflow` final production database, aggregate query — units unshipped at their roster, never sent to production: 4,362 of 69,956 (6.2%) for order dates 05-25 to 06-09, 5,951 of 72,611 (8.2%) for 06-10 to 07-01, 1,272 of 115,708 (1.1%) for 07-02 to 08-09; never sent and shipped more than 4 days after ordering: 36 to 64 a day 06-04 to 06-09, 126 on 06-10, 143 to 195 a day 06-16 to 06-30, measured 2026-12-02
31. `anchorflow` 2d202351a — priority deficit 1,160 → 1,048 ("1160 -> 1048") once pushed units are credited by SKU, measured on production, 2026-07-10
32. `anchorflow` final production database, aggregate query — orders placed 2026-05-20 to 2026-09-10, median order to label by month: 9.4 to 10.6 hours with no production units, 46.7 to 96.3 hours with production units, measured 2026-12-02
33. `anchorflow` final production database, aggregate export of labels by weekday and hour — 319,584 labels; 299,762 bought 07:00–15:59 Chicago time; the 08:00 hour 53,619 (16.8%), measured 2026-12-02

Source is private; available on request.
