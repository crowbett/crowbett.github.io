---
title: After the label: tracking, customer service and returns
part: Orders, postage and production
summary: Tracking rebuilt around one judgment function, projected to need ~2–3k carrier calls a day instead of ~144k, and CS orders made explicit priority.
figure: Carrier scans per day on AnchorFlow's parcels, by the day each scan happened; every bar left of the dashed line was fetched back from the carrier after I began storing scans on 12 July.
---
::brief

- **Problem.** Until 12 July an order kept only its latest carrier code, and a missed update froze it for good: on 10 June ~31k orders shipped more than 30 days earlier still sat in non-terminal states [5].
- **What I built.** A tracking engine that asked the carrier only when something had changed, cheapest signal first: the webhook (a message sent the moment something happens), an hourly sweep, then one check per order [8]. Every write went through one judgment function [2].
- **Key decision.** Putting manual orders, the ones customer service created, first by rule: orders numbered `MAN` led every picker, packer and printer queue [14]. The cost: the print-queue query became the database's #3 slowest, at a 282ms mean [15].
- **Result.** The design doc projected carrier calls falling from ~144k a day to ~2–3k, a projection, not a measurement [2]. Measured: by 1 September the scan table held 5.19M rows and grew by about 45k a day [3].

A label (a shipping label bought from a carrier, which pays the postage) is where an order leaves the floor (the warehouse team that picked, packed and shipped the orders) and customer service's work starts: where is it, send another, take it back. By my account about 10 people in customer service used AnchorFlow for exactly that: investigating orders, creating manual orders and reading tracking data [1].

The hard part was knowing where a parcel was without spending the carrier API budget the floor needed to buy labels. I replaced a polling loop with an engine that asked the carrier only when something had changed and sent every write through one judgment function. The design doc projected that the change would cut carrier calls from ~144k a day to ~2–3k [2]. That is a projection, checked against production (here the live system, not the department) on the day I built it, not a measured result. What is measured: by 1 September the table of carrier scans held 5.19M rows, 2.5 GB, and grew by about 45k rows a day [3].

## Milestones

::timeline

| Date | Milestone |
|---|---|
| 2026-02-26 | Manual order creation for customer service [13] |
| 2026-04-28 | Manual orders sorted first in every picker, packer and printer queue [14] |
| 2026-06-10 | Stale-order reconciler built; ~31k shipped orders stuck non-terminal [5] |
| 2026-06-11 | Polling loop turned off; three-layer tracking engine goes live [2][23] |
| 2026-07-08 | Returns rescoped; read-only ReturnGO mirror shipped that night [6][19] |
| 2026-07-12 | Every carrier scan kept, back to the first label [4] |
| 2026-08-24 | Backfill found skipping the international check; 207 orders repaired [24][25] |
| 2026-09-02 | Tracking-number search accepts numbers pasted with the carrier's spaces [11] |

## Before: a printed label and a status code

On ShippingEasy, the shipping software the company ran on before AnchorFlow, customer service created manual orders, and when the CS (customer service) manager printed one of those labels, that unit became a priority for production, the department that made the company's clothes in-house: a unit it had to rush for an order already waiting. I called it "absolutely horrible" [1].

AnchorFlow's own first tracking was thin. Until 12 July each order kept only its latest two-character carrier code, and every scan behind it "has always flowed through the system and been discarded" [4]. That code was written by the carrier's webhook alone, so a dropped webhook froze an order mid-route for good: on 10 June ~31k orders shipped more than 30 days earlier still sat in non-terminal states [5]. The design doc puts the webhook's completion rate at ~25–40% of orders (doc-claimed) and counts 48k orders gone stale in 5 weeks [2].

Returns ran through ReturnGO, a Shopify app with its own customer portal [1][6]. AnchorFlow had a complete returns module of its own, built in February [26]; on 8 July it held "0 rows ever" [6].

## Tracking v2: cheapest signal first

The first fix, on 10 June, was a reconciler that re-polled the 500 oldest stale orders every five minutes, in dry run by default [5][2]. Its first production dry run got the code "DE" back from all 500 polls and refused every one as unmapped, because the carrier API's spec documented the wrong alphabet for that field: zero bad writes [7]. The real problem was rate. The loop averaged ~100 calls a minute, 20% of the account's 500-a-minute budget, but it fired its calls back to back at ~300–400 a minute while it ran, and starved the floor's interactive calls on the shared limiter. I turned it off on 11 June [2].

The engine that replaced it the same day had three layers, cheapest first [8]:

- **The webhook**: free, pushed by the carrier.
- **An hourly sweep** of the label list, sorted by last-modified time. Tracking events bumped that time, so everything that changed sat at the top, and the sweep stopped after two pages with nothing new: ~3–6 calls a pass. A nightly full sweep of ~214 calls was the exact backstop [2]. I did not want to sweep 106,928 labels every time, and said so [8].
- **One detail check per order**, only when the sweep flagged it or it fell due: first at the ship date plus the carrier's promised days (default 5; the measured median from ship to delivery was ~5.6 days), then backing off 1, 2 and 4 days. A parcel with no scan after 3 checks was parked as never scanned [2].

Every write, from the webhook, the engine or a backfill, went through one judgment layer and one writer: `ReconcileDecision`, `NormalizeToStatusCode` and `OrderRepo.Update` [2]. The doc's call math is headed "validated against prod 2026-06-11", and it is still a projection: ~144k calls a day for the old loop, ~2–3k for the engine [2]. Even the projection moved within the same change; its first version said ~3–4k a day [8].

On 12 July I started keeping every scan, not just the latest code. The carrier still served full histories back to the first label on 18 March, so the capture reached back over the whole label era [4][9].

::figure

The chart counts scans by when they happened, not when they were stored: 5,472,732 between 23 March and 8 September, never more than 56,857 in a day [9].

## What customer service got

- **A status on the order page.** From 22 June the order page showed In Transit and Delivered. The webhook had already kept codes on 140k+ shipped orders, but nothing drew them [10].
- **Search by tracking number, the way people paste it.** A number with the carrier's spaces found nothing until 2 September. Normalising it made the lookup an index probe at 0.441 ms, against 486 ms for the substring scan I rejected, and covered 298,017 of the 301,253 orders carrying a tracking number [11].
- **Order history.** An order's change log and Shopify timeline were admin-only, so the only way to let CS read them was to make them admins, "which is the habit this whole project exists to undo". On 20 August history became a permission held by 2 roles, which covered all 8 CS accounts [12].

## Decisions

### Manual orders: priority by rule, not by printer

Manual order creation came first, on 26 February: store, customer, address, lines and an optional push to Shopify [13]. On 28 April I made the old habit explicit. Orders numbered `MAN` sorted first in every picker, packer and printer queue, while analytics, history and audit queries stayed untouched; 49 of them were active that day [14]. The rule had a cost, measured three weeks later: the print-queue query had become the #3 slowest in the database, at a 282ms mean, because it sorted on a pattern match over a joined table. I split it into a manual half and a first-in, first-out half [15].

Then the opposite guard: a CS order should not become production demand by accident. From 30 June, CS Hold blocked pick, pack and print and was left out of production demand, "so a held order is never auto-pushed to production" [16]. From 16 July a free replacement was created in CS Hold by default; before, it entered the queue as ready and "could ship before the rep finished editing it" [17]. A size, SKU or quantity edit to an order already on an earlier night's production roster (the job that ran at 00:05 every night and sent production the previous day's order lines) waited for an admin's approval instead of pushing silently [18]. On ShippingEasy a unit became a priority because a label was printed. Each of these rules made a person decide.

### Wrap ReturnGO instead of replacing it

On 8 July I scoped returns again. The native module had no rows; 100% of intake came through ReturnGO's portal; and "None of it flows into AnchorFlow; returns are invisible to the WMS" (the warehouse management system, here AnchorFlow). The spec lists what I would not rebuild: the portal, the policy engine, refunds and return labels. "We never touch Shopify's money path." [6] The mirror shipped that night, read-only into ReturnGO [19], and the write and restock paths that followed were "hard-gated OFF" [20]. By 9 July the mirror held 184 returns. The native module never held a row, and no stock movement was ever a return [21].

I only mirrored ReturnGO's data and never used AnchorFlow's own returns path; perfecting returns was on my list, but I left first [1]. Of the 331 return lines mirrored by 9 July, 45 were flagged restockable [21]. The reusable ones went back by hand: one of our best pickers restocked them to the shelf, so a same-day order for that product could ship without production making an extra, by my account [1].

### Refuse a delivery claim rather than trust it

Consolidated international mail is handed from USPS to a US hub, where the USPS leg scans "Delivered". Delivered is terminal, so the order left polling and every queue; on 15 July, 214 live orders claimed delivery on a US-hub scan alone. Postal code was rejected as the test, because "Sweden, Germany and France also use 5 digits". The carrier fills the state field only for US addresses, so from then an international delivery backed only by a US scan resolved to in transit until the destination post spoke [22].

## What broke

**The dry-run fence that orphaned orders.** About 30 minutes after I flipped the engine live on 11 June, the checked-but-not-rescheduled ratio was wrong: 354 checked, 1 backed off, 83 stuck. A fence kept dry run from re-seeding orders it had already verified as delivered, because dry run could not write their status. It ran unconditionally, so after the flip those 83 sat frozen in transit with no next check. The fix made the fence follow the dry-run flag. No data repair was needed: the next seed tick picked up all 83 [23].

**The backfill that skipped the judgment.** On 24 August I found that the tracking backfill passed the carrier's raw status straight to the judgment function, skipping the international check the engine applied at the same point. Its header claimed "Same trap, same guards as the worker"; it had neither. 208 international orders carried exactly that false delivery, $27,090 of product, and the backfill was how more of them would have been made [24]. The repair selected 207 orders in 16 countries, excluding one cancelled order with the same signature, demoted them to in transit and handed them back to the engine [25]. None had shipped since 1 August, so the July guard held. The repair deliberately did not choose the corrected status: "Re-deriving the status here would be a second opinion on the same question, and those drift." [25]

## What it measured

| What | Number |
|---|---|
| Carrier calls a day, old loop to engine (projected) | ~144k to ~2–3k [2] |
| Orders orphaned by the dry-run fence, then re-seeded | 83 [23] |
| Carrier scans, 23 March to 8 September | 5,472,732 [9] |
| Scan table on 1 September | 5.19M rows, 2.5 GB [3] |
| Tracking-number lookup, probe vs substring scan | 0.441 ms vs 486 ms [11] |
| International false deliveries repaired | 207 orders, 16 countries [25] |
| Returns mirrored by 9 July; native returns ever | 184; 0 [21] |

## What I'd change

- Count the engine's real calls a day after the flip. The repository keeps the projection, so this chapter's headline number is still one.
- Put the international check inside the judgment function, so no caller can skip it. The backfill could, and its own header said it couldn't.
- Bring reusable returns into the system. The hand restock worked, but nothing in the stock ledger marks a unit as a return [21].

CS Hold kept orders out of production demand; production itself is [chapter 7](../production-and-priority/).

## Sources

1. My own account, recorded 2026-12-02 — not a measurement. About 10 people in CS used AnchorFlow for order investigation, manual orders and tracking data; on ShippingEasy a CS manual label printed by the CS manager became a priority ("absolutely horrible"); returns stayed on ReturnGO, a Shopify app, which I only mirrored, never using AnchorFlow's own returns path, and perfecting returns was on my list when I left; one of our best pickers restocked reusable returns by hand.
2. `anchorflow` docs/tracking-engine-v2.md@4460c5f9e — call math "validated against prod 2026-06-11", projected ~144k/day to ~2–3k/day; v1 re-polled 500 orders every 5 minutes, ~100 calls/min, 20% of a 500/min budget, ~300–400/min bursts, disabled 2026-06-11; webhook completes ~25–40% of orders; 48k orders stale in 5 weeks; ~3–6 calls per pass; ~214-call nightly sweep; default 5 days, median ship to delivered ~5.6 days; back-off 1, 2, 4 days; parked after 3 checks
3. `anchorflow` c4b93d4c7 — tracking_events 5.19M rows / 2.5 GB, ~45k rows/day, 2026-09-01
4. `anchorflow` a0182b165 — per-scan carrier history persisted; the scan array "has always flowed through the system and been discarded"; full histories back to the oldest label (2026-03-18), 2026-07-12
5. `anchorflow` c44ba6b7e — reconciler for stale tracking_status, dry-run by default; webhook-only status, ~31k shipped >30 days non-terminal, 2026-06-10
6. `anchorflow` 6f42f2717 docs/superpowers/specs/2026-07-08-returngo-returns-console.md — native RMA stack "0 rows ever"; returns 100% through ReturnGO; "We never touch Shopify's money path", 2026-07-08
7. `anchorflow` 24ee33306 — first prod dry run: all 500 polls returned "DE", each refused as unmapped, zero writes; the API spec is wrong, 2026-06-10
8. `anchorflow` 8b26e7dfe — tracking engine v2: webhook, sweep and scheduled checks; "I don't want to sweep 106,928 labels every time"; first estimate ~3–4k calls/day, 2026-06-11
9. `anchorflow` final production database, aggregate export of carrier tracking events per day by occurrence — 5,472,732 scans 2026-03-23 to 2026-09-08, at most 56,857 in a day, measured 2026-12-02
10. `anchorflow` 69d93def9 — In Transit / Delivered on the order page; 140k+ shipped orders already carrying codes, 2026-06-22
11. `anchorflow` 28bf451bd — tracking number pasted as the carrier shows it: 0.441 ms probe vs 486 ms ILIKE scan; covers 298,017 of 301,253 orders with a tracking number, 2026-09-02
12. `anchorflow` 85cf34ff8 — order history as a permission, granted to 2 roles covering 8 CS accounts, 2026-08-20
13. `anchorflow` b0911fb69 — manual order creation form with push to Shopify, 2026-02-26
14. `anchorflow` de88f8fb5 — MAN-prefix orders first in picker, packer and printer queues; 49 active at the time, 2026-04-28
15. `anchorflow` 3ea606f40 — print-queue list was the #3 slowest query, 282ms mean; split into MAN and FIFO halves, 2026-05-19
16. `anchorflow` 0a2291208 — cs_hold status, excluded from priority demand, 2026-06-30
17. `anchorflow` 82047b833 — replacements created at a chosen status, default CS Hold, 2026-07-16
18. `anchorflow` 5791c5aba — edits to already-rostered orders staged for admin approval, 2026-07-06
19. `anchorflow` 627fe8d4e — ReturnGO mirror into rmas, read-only into ReturnGO, 2026-07-08
20. `anchorflow` 7e191eeaa — returns console; write and restock paths "hard-gated OFF", 2026-07-08
21. `anchorflow` final production database, aggregate query — 184 ReturnGO returns created by 2026-07-09 with 331 lines, 45 restockable; 0 native returns and no return stock movements at the final dump, 2026-10-08; measured 2026-12-02
22. `anchorflow` d836bd6df — 214 international orders claiming delivery on a US-hub scan; postal code rejected ("5 digits"), 2026-07-15
23. `anchorflow` dad1906ad — dry-run seed fence orphaned 83 orders after the live flip; caught ~30min later (354 checked, 1 backed off), 2026-06-11
24. `anchorflow` 81567f03f — the tracking backfill skipped the international check; 208 orders with a false delivery, $27,090 of product, 2026-08-24
25. `anchorflow` 0d0ceef23 — 207 orders in 16 countries demoted to in transit; none since August 1, 2026-08-24; 5803b4ad5 — the cohort unfrozen on 2026-08-24
26. `anchorflow` 8460195aa — inventory and RMA (returns) features added, 2026-02-03

Source is private; available on request.
