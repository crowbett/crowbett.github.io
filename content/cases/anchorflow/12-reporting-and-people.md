---
title: Reporting and people
part: Seeing and trusting the work
summary: The year-to-date shipped-products report fell from 5,292 ms to 87 ms once precomputed, and packed orders finally carried the name of who packed them.
figure: Orders labelled per day, 23 March to 15 September 2026, with the days the people metrics and the precomputed report arrived.
---
::brief

- **Problem.** By my account, on ShippingEasy, the shipping software the company ran on before AnchorFlow, every report was a CSV I built by hand in Excel, and nothing recorded who had packed an order [1].
- **What I built.** Insights, three tabs of prebuilt reports under ShippingEasy's names [7][1], hourly rollup tables written with the work they counted [14], and a Team tab with one card per station [16].
- **Key decision.** Precompute the shipped-products report instead of re-deriving it on every load, after measuring cheaper fixes and rejecting each [2]. Past days came from a rollup and today from live tables, so a dead worker made it slow, never wrong [2].
- **Result.** The year-to-date report fell from 5,292 ms to 87 ms on production [2], and AnchorFlow named the packer on 319,997 of 382,207 shipped orders in the final database [3].

In May the Products tab of Insights, AnchorFlow's reports, took 15 seconds to load [25]. Reports were supposed to be the easy part. On ShippingEasy a report was something I ran for other people: upper management was not at home in Excel, so when they wanted to know what had shipped, they asked me, and I exported a CSV, waited, and built the answer by hand [1]. By 15 July the year-to-date shipped-products report answered in 87 ms once I precomputed it, down from 5,292 ms, measured on production [2].

The other half of this chapter is people. ShippingEasy could not say who had packed an order [1]. By the end, AnchorFlow named the packer on 319,997 of the 382,207 shipped orders in the final database [3]. That base counts every shipped order, including those whose shipping label was bought outside AnchorFlow. The people being measured could see their own numbers.

## Milestones

::timeline

| Date | Milestone |
|---|---|
| 2026-02-25 | First plan: a build-your-own-report system [4] |
| 2026-02-26 | `printed_by` column records who packed each order [12] |
| 2026-03-07 | Analytics pages rebuilt as Insights, prebuilt reports [5] |
| 2026-04-21 | Unshipped-products report rebuilt; Custom Reports tab removed [9][19] |
| 2026-05-13 | Migration 211 adds hourly rollup tables [14] |
| 2026-07-28 | Team tab rebuilt, one card per station [16] |
| 2026-08-25 | Drill-downs show what each person's number was made of [17] |
| 2026-09-15 | Packing rollup ends: 543,906 units credited to 23 packers [15] |

## Before: every report went through Excel

By my account [1], ShippingEasy had four kinds of report: unshipped products, shipped products, shipped orders and custom reports. They came out as CSV only, so everything went through Excel. Exporting more than about two weeks could take around 30 minutes to load, or fail outright. Inventory did not use ShippingEasy except to ask how many orders or units of a product were in the queue when stock looked low, and every answer was an export, a paste into Excel and a pivot table for one product at a time: about five minutes, asked constantly. And the system had no record of which person had picked or packed anything.

## What I built: reports under the names people knew

My first plan, on 25 February, was the opposite of what shipped. It called for a "flexible, build-your-own-report system. No pre-built dashboards" [4]. On 7 March I rebuilt the analytics pages as Insights, a grid of prebuilt reports [5]. A month later I cut 14 sidebar reports down to five tabs and deleted six unused ones [6]. By the handoff, Insights had three tabs, Orders, Products and Team, and its reports kept ShippingEasy's names: unshipped products, shipped products, shipped orders [7][1]. The vocabulary carried over; the data behind it was replaced. Orders shipped through ShippingEasy had no label, tracking or cost in AnchorFlow, so I filtered them out of every Insights query instead of letting them pollute the numbers [8].

Inventory's pivot became one table. The unshipped-products report, rebuilt on 21 April, aggregated units pending, order count and the oldest order's age per SKU (stock-keeping unit), with search, a store filter and CSV export kept as an option rather than the only output [9]. In July it gained a per-store split and a breakdown of each SKU's backlog into held, short, both or neither. It also stopped printing an on-hand figure for SKUs that did not track inventory: 10 of the 12 biggest backlog SKUs were untracked, and their stored 0 meant "not counted", not "none in the building" [10].

::figure

Every one of these reports reads the same stream of labels. Over the label era (23 March to 15 September) the floor, the warehouse team that picked, packed and shipped orders, bought 319,584, at most 5,615 in a day, on 4 May [11]. The figure marks the two reporting changes this chapter turns on: the hourly people metrics and the precomputed shipped report.

## What I built: who did what

Attribution started from nothing. On 26 February I added a `printed_by` column "to track which user packed each order" [12], and on 2 April a `picked_by` column, with both names shown on the order [13]. On 13 May migration 211 added hourly rollup tables for orders, shipments, picks and packs, each row written in the same transaction as the work it counted [14]. Over its life, from 1 May to 15 September, the packing rollup credited 543,906 units across 226,489 orders to 23 packers [15].

The Team tab, rebuilt on 28 July, put one card per station on one screen: each person's share, a sparkline on a shared day axis, a delta and a real personal best [16]. On 25 August I added what a number was made of: a drill-down under each name by product category, store and cart. Each breakdown summed to the tile above it by construction. Across August the packing tiles and their breakdowns read 9,984 against 9,992, 14,144 against 14,181 and 12,055 against 12,063, the gap being the few orders with no packer recorded [17].

By my account about 14 pickers and packers used it, and 8 to 10 managers wanted sub-second reporting [1]; [chapter 9](../screens-on-the-floor/) tells what seeing their own numbers meant to the floor. The shipped-products rollup alone holds 770,319 units across 3,817 SKUs, 18 March to 15 September, one row per SKU, store and day [18].

## Decisions

### Prebuilt reports, not a report builder

The plan's goal was that every department could use its data, and its answer was a report builder [4]. On 7 March I moved to prebuilt reports instead [5], and on 21 April removed the Custom Reports tab as "unused surface area" [19]. The final database holds 0 saved custom reports [20]. The builder's engine stayed behind the API, which is why a bug in it was still being fixed on 2 September: order-level metrics were summed over item rows, so revenue came out multiplied by the number of lines [21].

### Precompute what grows with the business

The shipped-products report re-derived every answer from raw order lines on every page load: 1,849 ms for the 30-day default and 5,292 ms for year to date, and it slowed as order volume grew [2]. I measured the cheaper fixes first and rejected each one: rewriting the postage join gained 1.29x, parallel query 1.14x, partition pruning did not apply because an April order can ship in July, and the database was 94% idle, so hardware was not the problem [2]. Precomputing was the only change that worked: 87 ms for year to date and 48 ms for 30 days [2].

What mattered was the shape, not the multiple. The rollup grew by about 370 rows a day, with the SKUs shipped, not the order count [2]. Past days came from the rollup and today from the live tables, joined at a watermark so that a dead worker makes the report slow but never wrong. Days are bucketed in Chicago time because the server ran on UTC [2]. Before I wired it in, I checked it on production: live and precomputed agreed on all 2,303 rows over the same snapshot [2].

### Counts for people, not rates

I held surfaces that measure named people to a higher bar than surfaces that measure work, and wrote down that "a confident zero is worse than an em dash" [22]. That ruled out pace numbers. The hourly packing table's `seconds_active` was 0 on all 3,702 rows in 90 days, so there was no clocked time to divide by. A picker with 182 items inside a 0.6-hour span would have shown 311 items an hour beside a full-timer's 158 [16]. The Daily, the 06:00 report, made the same call: pack clocks covered 21.9% of orders, and 677 units in 28 minutes would have read as 1,455 units an hour beside a full shift's 343 [23]. So the Team tab showed counts and shares, and on the wall, a TV on the warehouse wall showing the floor's live numbers, a person "compares only to their own history", with no column ranking one person against another [24].

## What broke

### Insights → Products took 15 seconds

In May the Products tab took 15 seconds to load [25]. Three causes were stacked. Sixteen empty future monthly partitions were planned and scanned on every query. The partitions had never been analysed, so row estimates were 14× off. And a sort spilled 22 MB to disk under the default 8 MB of working memory [25]. I dropped the empty partitions, ran ANALYZE and raised the working memory for the product queries. Buffer hits fell from 2.4M to 69k and the query's execution from 2,079 ms to 1,189 ms [25]. Better, but still more than a second, and the shipped report kept growing with every order until I precomputed it.

### A KPI that counted an order twice

The out-of-stock report's Blocked Orders tile summed each SKU's order count in the browser, so an order blocked by two SKUs counted twice: 4,596 against 4,129 distinct orders at the time of the fix [26]. The fix returned one deduplicated total from the server, reconciled against production at 12,077 units and 4,133 orders both ways. The same change rewrote the low-stock query from 6.3 s to 1.05 s [26].

## What it measured

Because every order carried its placement time and its label time, the database could say how long an order waited. Orders that needed no production (no clothing made in-house by the production department) were labelled in a median of 9.4 to 10.6 hours, month by month for orders placed 20 May to 10 September, and 99.4% to 99.6% were labelled within a day from July on [27]. Orders that needed apparel made took a median of 46.7 to 96.3 hours [27].

July looks like the best month on every measure: a median of 25.1 hours from order to label, and 41.4% labelled the same day [28]. It was also a quieter month, with 56,076 labelled orders placed against 66,247 in May [28]. By my account the floor simply caught up [1]. I don't count July as an engineering result.

| Measure | Result |
|---|---|
| Shipped products, year to date | 5,292 ms → 87 ms [2] |
| Shipped products, 30 days | 1,849 ms → 48 ms [2] |
| Insights → Products query execution | 2,079 ms → 1,189 ms [25] |
| Low-stock report | 6.3 s → 1.05 s [26] |
| Shipped orders naming a packer, of 382,207 in the final database | 319,997 [3] |
| Units credited to packers, May to September | 543,906 [15] |
| Stock-only orders, median order to label | 9.4–10.6 h [27] |

## What I'd change

- Clock the work before measuring people. `seconds_active` was never written, so no honest rate could be shown [16].
- Audit exports as exports from day one. When I checked, production held 0 EXPORT rows since 1 August, because every export had been stored as a read [29].
- Precompute any report that grows with order volume as soon as it exists, rather than after it slows down.

In the end managers asked most of their questions not of a report but of an agent: [chapter 14](../the-ai-agent-and-mcp/).

## Sources

1. My own account, recorded 2026-12-02 — not a measurement. ShippingEasy's four report types (unshipped products, shipped products, shipped orders, custom), CSV-only output, ~30-minute or failed exports over ~2 weeks, management relying on me, inventory's ~5-minute pivot, no user tracking; ~14 pickers and packers who loved seeing their own data; ~8–10 managers who wanted sub-second reporting and used the MCP and Slack bot ("stared and questioned and used the data for hours"); July a slow month.
2. `anchorflow` f7a547cb0 — Shipped Products rollup: year to date 5,292 ms → 87 ms, 30 days 1,849 ms → 48 ms; rejected fixes 1.29x and 1.14x; DB 94% idle; ~370 rows/day; 2,303 rows verified both ways, measured on production, 2026-07-15
3. `anchorflow` final production database, aggregate query — 319,997 of 382,207 shipped orders carry a packer (`printed_by`); packer-credited orders shipped 2026-03 to 2026-09-15 (none in October), status at the final dump, measured 2026-12-02
4. `anchorflow` a1dd18657 — data-visibility design: goal "every department can see and use data"; "Flexible, build-your-own-report system. No pre-built dashboards.", 2026-02-25
5. `anchorflow` 56c802d18 — Insights rebrand with prebuilt reports in a card grid, 2026-03-07
6. `anchorflow` dd786a91c — 14 sidebar reports cut to 5 tabs; 6 unused reports deleted, 2026-04-06
7. `anchorflow` web/components/insights/tabs/ and web/components/insights/reports/@4460c5f9e — three tabs (Orders, Products, Team); unshipped-products, shipped-products and shipped-orders reports
8. `anchorflow` 784351f04 — ShippingEasy orders (no label, tracking or cost) excluded from all Insights queries, 2026-03-26
9. `anchorflow` 46b77d232 — unshipped products per SKU: units pending, order count, oldest age, store filter, CSV export, 2026-04-21
10. `anchorflow` 1f339dbdb — backlog by SKU with per-store split; on-hand withheld, 10 of the 12 biggest backlog SKUs untracked, 2026-07-29
11. `anchorflow` final production database, aggregate export of labels per day — 319,584 labelled orders, 2026-03-23 to 2026-09-15; maximum 5,615 on 2026-05-04, measured 2026-12-02
12. `anchorflow` b0911fb69 — `printed_by` column (migration 049) "to track which user packed each order", 2026-02-26
13. `anchorflow` 6b935cef0 — `picked_by` on orders; picker and packer shown on order detail, 2026-04-02
14. `anchorflow` cd64e47b1 — migration 211, hourly rollup tables upserted in the same transaction as the source write, 2026-05-13
15. `anchorflow` final production database, aggregate query — `metrics_packs_hourly`, service accounts excluded: 543,906 units, 226,489 orders, 23 packers, 2026-05-01 to 2026-09-15, measured 2026-12-02
16. `anchorflow` 987b4dfe5 — station-partitioned Team leaderboard; `seconds_active` 0 on all 3,702 rows in 90 days; 182 items in a 0.6 h span renders 311 items/hr beside 158, 2026-07-28
17. `anchorflow` 2b6fc7358 — per-person breakdowns; August tiles vs breakdowns 9,984 vs 9,992, 14,144 vs 14,181, 12,055 vs 12,063, 2026-08-25
18. `anchorflow` final production database, aggregate query — `shipped_product_daily`: 54,699 rows, 770,319 units, 3,817 SKUs, 2026-03-18 to 2026-09-15, measured 2026-12-02
19. `anchorflow` acdcd7847 — Custom Reports tab removed: "Was unused surface area", 2026-04-21
20. `anchorflow` final production database, aggregate query — 0 rows in `custom_reports`, measured 2026-12-02
21. `anchorflow` 2b443827f — custom reports summed order-grain metrics over item rows, "revenue came out × line count", 2026-09-02
22. `anchorflow` PRODUCT.md:92–93@4460c5f9e — "a confident zero is worse than an em dash"; surfaces that measure named people held to a higher bar
23. `anchorflow` 9486cf4ce — the 06:00 morning report; floor timing excluded: pack clocks cover 21.9% of orders, 677 units in 28 min renders 1,455 u/hr beside 343, 2026-07-15
24. `anchorflow` web/components/kiosk/DESIGN.md:395-396@4460c5f9e — "no deficit columns; a person compares only to their own history"
25. `anchorflow` 5e4799321 — Insights → Products 15 s: 16 empty future partitions, estimates 14× off, 22 MB sort spill at 8 MB; buffer hits 2.4M → 69k, 2,079 ms → 1,189 ms, 2026-05-11
26. `anchorflow` 07959a8e9 — Blocked Orders deduplicated (4,596 vs 4,129); 12,077 units / 4,133 orders reconciled; low stock 6.3 s → 1.05 s, 2026-07-10
27. `anchorflow` final production database, aggregate query — orders placed 2026-05-20 to 2026-09-10: no production units, median order to label 9.4 to 10.6 hours by month, 99.4% to 99.6% within one day from July; with production units, median 46.7 to 96.3 hours, measured 2026-12-02
28. `anchorflow` final production database, aggregate query — labelled orders by month placed: May 66,247, July 56,076; July median order to label 25.1 hours, 41.4% labelled the same day, measured 2026-12-02
29. `anchorflow` 490f7a1ee — exports stored as reads: 0 EXPORT rows since 2026-08-01, 2026-09-03

Source is private; available on request.
