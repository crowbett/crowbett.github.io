---
title: Picking and packing
part: Taking over the floor
summary: The floor picked in waves by QR scan, oldest order first, and serial packing ran 40.0 s order to order.
figure-weekday: The same labels summed by weekday; no label was ever bought on a Sunday.
figure: Every label AnchorFlow bought, by weekday and hour in Chicago time; the dense block is the floor's working week.
---
::brief

- **Problem.** By my account, the warehouse on ShippingEasy (the company's shipping software before AnchorFlow) wasn't organised: I assigned batches by hand, labels, the postage bought per order, printed up front, and nothing could say who picked or packed what [1].
- **What I built.** Wave picking by QR scan, a batch of orders on one cart of totes (one container per order), oldest first; and Serial Pack Mode, which bought each label only when the packer pressed Enter [1][2][3].
- **Key decision.** Oldest order first, not the shortest walk: I replaced a "smart wave" that cut visits to bins (shelf locations) but left old orders behind with strict date order, giving up the shorter walk [21][22].
- **Result.** 2,417 of 2,432 pick sessions, each one cart's run, were waves [4]. On 21 August serial packing ran a median 40.0 seconds order to order over 1,249 orders [5].

Every morning the floor (the warehouse team) pulled the night's orders off the shelves, packed them and labelled them. In AnchorFlow the floor picked in waves. A picker scanned QR codes on a phone or an iPad and walked a cart of totes through the bins, oldest order first. A packer at a PC bought the label only once the order reached the pack station, where it was boxed [1][2]. From 10 June, in Serial Pack Mode, the label did not exist until the packer pressed Enter with the order in hand [3].

Both halves became the floor's routine. 2,417 of the 2,432 pick sessions over the system's life were waves [4], and on 21 August serial packing ran a median of 40.0 seconds order to order over 1,249 orders [5].

::figure

The figure is the floor's working clock: 319,584 labels, and the busiest cell, Tuesday at 08:00, holds 11,221 [6]. The 08:00 hour was the peak (53,619 labels over the life), 12:00 was lunch (15,121), Monday was the heaviest day (76,162 against 52,560 on Friday), and no label was ever bought on a Sunday [6].

::figure weekday

Summed by weekday, the week ran downhill from Monday: 76,162 labels on Mondays, 70,548 on Tuesdays, 57,857 on Wednesdays, 57,732 on Thursdays, 52,560 on Fridays and 4,725 on Saturdays [6].

## Milestones

::timeline

| Date | Milestone |
|---|---|
| 2026-02-19 | First picking engine: waves on an iPad, with a pack station [8] |
| 2026-02-24 | Picking split from packing; labels bought per tote at packing [9] |
| 2026-03-16 | Picking rebuilt on cart sessions, the floor's wave [11] |
| 2026-04-07 | "Smart wave" ships, choosing orders to minimise bin visits [21] |
| 2026-04-11 | Labels created only at the pack station [2] |
| 2026-06-10 | Serial Pack Mode: label bought on the packer's Enter [3] |
| 2026-08-13 | Unused waves engine deleted, 11,180 lines [30] |
| 2026-08-21 | Serial packing measured at 40.0 s order to order [5] |

## Before: batches by hand, labels first

By my account, when I started, the floor on ShippingEasy wasn't organised at all. I worked out how to assign batches by hand and put bin locations on the packing slips "so we kind of had a chance". Labels and slips printed together, up front, and the system couldn't say who had picked or packed what [1].

The project notes I wrote on 13 March blamed the labels printed up front, as [chapter 3](../labels-printers-and-the-end-of-the-day/) tells. Their answer was an "inventory-aware picking system" that only surfaced orders the shelf could fill [7].

## The wave: carts, totes and a phone

I built the first picking engine on 19 February: wave picking with an iPad screen, orders grouped by bin and SKU (one product's stock code), and a pack station beside it [8]. Five days later I split picking from packing. "Pickers no longer create shipping labels on wave complete": the cart went to the pack station, and packers labelled one tote at a time [9]. It became a written rule: "Labels never print before the pack station" [10].

On 16 March, two days before go-live (the first day the floor shipped with AnchorFlow), I rebuilt picking around cart sessions [11][12]. A session put a wave on a cart of 25 slots, 1 to 5 open-topped for orders that fill a whole tote or more and 6 to 25 covered [10], and walked the picker through the bins in order. This is what the floor called a wave, and the code kept the word: the glossary defines a wave as "a picker-assigned batch of orders" and says to write "wave", never "pick list" [13]. Pickers' sessions showed on a wave board [14].

The session engine ran 2,432 sessions (15 of them Quick Pick, a one-order-at-a-time mode) on 14 carts, 2,239 of them completed, with a median completed session of 9.9 minutes net of pauses and 168,903 picked-item rows [4]. Over the 20 working days before 24 August, the floor's usual day was 16.2 carts [15]. Of the 382,207 orders shipped by the final dump (2026-10-08), including those labelled outside AnchorFlow, 54,902 (14.4%) carry a picker's name [16]; much of the stock lived at the pack stations, which my first pack-station design put at about 70% of volume (doc-claimed) [8].

## Serial Pack Mode: the label born on the packer's Enter

By 11 April labels were created at the pack station and nowhere else: "Labels are ONLY created at the pack station, never during picking" [2]. But orders that never rode a cart were still packed from bursts of labels bought ahead of the packer. On 10 June I wrote down the principle I wanted instead: "the label does not exist until the packer commits to the order physically in hand. Nothing to match, nothing printed 'hopefully in order.'" [3]

Serial Pack Mode was one page with one big order card. The queue was a live query, not a stored batch; in the plan I said "I don't want to walk into 70 pre-batched supplement batches", because a new product could drop or something could run out [3]. The only stored state was a 90-second lease on the order in front of the packer, claimed oldest-first with `FOR UPDATE SKIP LOCKED` so two stations never saw the same order. The existing batch-job table was rejected as the reservation because "any queued row WILL be driven (auto-purchased)" [3]. It ran alongside the cart flow rather than replacing it [3].

The first print on production took 6.5 seconds from Enter to paper. I cut a batch-API detour and sent the paper before the fulfilment was written back to Shopify, for an expected 2 to 2.5 seconds (projected) [17]. Within two weeks floor feedback changed it: "the packer controls the pace", so Enter stopped auto-advancing [18]. On 21 August serial packing measured 40.0 seconds order to order over 1,249 orders, against 46.0 over 654 from carts [5]. Over the system's life, 42,684 orders timed in serial mode had a median of 44 seconds, and 23,204 timed from carts 54 [19]. Both clocks measure a cycle, the pack plus the walk to the printer and the turn to the next box, not time spent packing [5].

## Decisions

### QR codes, and never scan the product
The situation on 3 March: "Workers use phones as primary scanners. Phone cameras are unreliable with 1D barcodes" [20]. The design doc recorded an overlay migration: QR alongside the old barcodes, legacy strings still parsed until a final cutover phase. Every code carried its type, `cart:`, `tote:`, `bin:` or `station:`, so a scan in the wrong place was refused by name ("Expected bin QR code, got tote"), and a phone paired with a pack station's screen by scanning it [20]. Products were not scanned individually by design: "Bin location scanning identifies what's being picked" [20].

### Oldest order first, not the shortest walk
On 7 April I shipped a "smart wave": a greedy optimiser that chose up to 25 orders to minimise unique bin visits [21]. Within two weeks it was leaving old orders behind: "Bin optimization was skipping old orders in favor of bin locality, leaving stale orders behind", and a cluster-first re-sort meant the oldest single orders "never appeared in the first wave" [22]. I replaced it with strict date order, "Oldest ships first, no exceptions" [22]. The optimiser's file opens with the rule: "Oldest-order-wins is a hard rule" [23]. Walk order inside a wave stayed, as a separate concern: one comparator sorts stops by bin, puts unbinned stops last, and orders the packing-slip lines the same way [24]. When serial packing grew a same-product-runs option, it met the same rule, and I turned it off by default [25].

### QC as a ledger, not a gate
On 13 July I added a QC lane: scan a cart, tap through each tote against its order, and log wrong, missing or extra items. It was "logging-only by design". Each problem went to a warehouse error ledger, attributed to whoever picked or packed the order, and nothing was stopped [26]. Within a day I dropped the per-item verify mode, and the next morning cut the reasons to "exactly the floor vocabulary — wrong_item, missing_item, extra_item" and removed the scan gate [26]. Over its life the lane ran 839 checks covering 21,023 totes and 57,811 items; 126 checks failed, and the ledger holds 88 wrong items, 85 missing, 33 extra and 40 packing errors [27]. The ledger is trusted only from 14 July, so any error rate before then is zero only because nothing was logged [28].

## What broke: three engines for one floor

By August the codebase had grown three picking engines [1]; the floor's wave ran on one of them, the session engine. The second was Quick Pick, a one-order-at-a-time mode with its own service code, which ran 15 sessions [4]; its screen came out on 20 April, along with an old wave page [29]. The third was the engine I had built first, in February, literally named waves: its own tables, 12 routes, a 1,476-line service and a 753-line repository [30]. The cart sessions had replaced it before go-live, and I never deleted it.

It was not inert. It had an alert check for stuck waves and its own permission keys, the pack station carried four branches guarded on it, and on 22 July I was still fixing its stop order alongside the live engine's [30][24]. On 13 August I measured it on production. Every pick had gone through the session path; the waves engine held "0 waves, 0 wave_orders, ever", and 0 of 14 carts referenced a wave [30]. Shortly after noon, Quick Pick's routes went out among 36 that nothing called [31]. That afternoon I removed the waves engine end to end, and migration 374 dropped its four tables; the commit deleted 11,180 lines across 46 files [30].

The deletion nearly broke something live. Serial pack's eligibility fence still held a subquery against the active-waves table, always empty but still there. The testcontainer integration suite caught it, failing on the dropped table [30]. After the deletion there was one engine, and "wave" meant what the floor meant by it.

## What it measured

| What | Measured |
|---|---|
| pick sessions in wave mode, over the life | 2,417 of 2,432 [4] |
| median completed pick session, net of pauses | 9.9 min [4] |
| carts on a usual day, 20 working days to 24 August | 16.2 [15] |
| orders shipped by 2026-10-08 carrying a picker's name | 54,902 of 382,207 (14.4%) [16] |
| order to order on 21 August, serial and cart | 40.0 s and 46.0 s [5] |
| median order to order over the life, serial and cart | 44 s and 54 s [19] |
| QC checks, totes and items checked | 839, 21,023, 57,811 [27] |

## What I'd change

- Delete a replaced engine the week it is replaced. The waves engine outlived the 16 March rebuild by five months and still took fixes in July [24].
- Time every pack path. On 21 August, 352 of 2,238 packed orders carried no timing source, so the medians cover timed orders only [5].

Where the label was bought, and how it reached paper, is [chapter 3](../labels-printers-and-the-end-of-the-day/).

## Sources

1. My own account, recorded 2026-12-02 — not a measurement. The unorganised floor, batches by hand and bins on packing slips on ShippingEasy; phones and iPads for picking, PCs at pack stations, QR codes on carts, bins and totes; three picking engines by August.
2. `anchorflow` c71b3112b internal/services/pick_service.go — "Labels are ONLY created at the pack station, never during picking", 2026-04-11
3. `anchorflow` ba8a1c294 docs/plans/2026-06-10-serial-pack-mode.md — Serial Pack Mode: live queue, 90-second lease, oldest-first, "the label does not exist until the packer commits", "70 pre-batched supplement batches", 2026-06-10
4. `anchorflow` final production database, aggregate query — 2,432 pick sessions on 14 carts (2,239 completed): 2,417 in wave mode, 15 in quick mode; median completed session 9.9 min net of pauses; 168,903 picked-item rows; 2026-03-24 to 2026-09-15, measured 2026-12-02
5. `anchorflow` c4b7e5e78 — order to order measured on production 2026-08-21: serial 40.0 s over 1,249 orders, cart 46.0 s over 654; 352 of 2,238 packed orders untimed; committed 2026-08-22
6. `anchorflow` final production database, aggregate export of labels by weekday and hour — 319,584 labels; Tuesday 08:00 holds 11,221; the 08:00 hour 53,619, the 12:00 hour 15,121; Monday 76,162, Tuesday 70,548, Wednesday 57,857, Thursday 57,732, Friday 52,560, Saturday 4,725, Sunday 0, measured 2026-12-02
7. `anchorflow` de0cee89b .planning/PROJECT.md:45-47 and :67 — "Old workflow printed labels with packing slips upfront"; "Inventory-aware picking system", doc-claimed, 2026-03-13
8. `anchorflow` d1f51df02 — first wave engine (migration 031_waves) with an iPad picking screen, and a pack station for "station-binned orders (~70% of volume)", doc-claimed, 2026-02-19
9. `anchorflow` eb0b1be1e — "Pickers no longer create shipping labels on wave complete", 2026-02-24
10. `anchorflow` PRODUCT.md:41 and :64 @4460c5f9e — carts with 25 slots (1–5 open-top, 6–25 covered); "Labels never print before the pack station"
11. `anchorflow` cc62c4993 — picking rebuilt on cart-based sessions, 2026-03-16
12. `anchorflow` internal/coverage/registry.go:80 @4460c5f9e — first AnchorFlow shipped order 2026-03-18, "The ShippingEasy cutover"
13. `anchorflow` internal/_glossary.md:15 and :78 @4460c5f9e — a wave is "a picker-assigned batch of orders"; "Pick list" — say "wave"
14. `anchorflow` f22987099 — "the wave board learns a session was paused", 2026-08-10
15. `anchorflow` c1f93c4c2 — usual day 16.2 carts over the 20 working days in the prior 30 days, measured on production 2026-08-24
16. `anchorflow` final production database, aggregate query — 54,902 of 382,207 shipped orders (14.4%) carry a picker, orders shipped by the final dump on 2026-10-08, including those labelled outside AnchorFlow, measured 2026-12-02
17. `anchorflow` e31efe302 — first serial print measured 6.5 s Enter to paper on production; 2 to 2.5 s expected (projected), 2026-06-11
18. `anchorflow` 19a9a69cc — "Per floor feedback: the packer controls the pace", auto-advance removed, 2026-06-23
19. `anchorflow` final production database, aggregate query — pack timing over the life: serial 42,684 orders, median 44 s; cart 23,204 orders, median 54 s, to 2026-09-15, measured 2026-12-02
20. `anchorflow` fc12ee52f docs/plans/2026-03-03-qr-code-redesign-design.md — "Workers use phones as primary scanners"; typed cart, tote, bin and station codes; overlay migration, 2026-03-03
21. `anchorflow` 0aaa24b6c — smart wave: up to 25 orders chosen to minimise unique bin visits, 2026-04-07
22. `anchorflow` 951e3cb7b, a9d6ca5cd — strict oldest-first wave selection; "Oldest ships first, no exceptions", 2026-04-20 and 2026-04-21
23. `anchorflow` internal/services/pick_batch_optimizer.go:2 @4460c5f9e — "Oldest-order-wins is a hard rule"
24. `anchorflow` 316bd1bf2 — one bin-walk comparator, unbinned stops last, shared by picking, the packing slip and the waves engine, 2026-07-22
25. `anchorflow` 9153ad921 — serial pack "strict oldest-first — sticky off by default", 2026-06-23
26. `anchorflow` 1472121cd, 944e842d5, 08ab8f22e — cart QC lane and warehouse error ledger, "Logging-only by design"; per-item mode dropped; three reasons, 2026-07-13 and 2026-07-14
27. `anchorflow` final production database, aggregate query — 839 QC checks covering 21,023 totes and 57,811 items, 126 failed; ledger: 88 wrong_item, 85 missing_item, 33 extra_item, 40 packing, 2026-07-13 to 2026-09-14, measured 2026-12-02
28. `anchorflow` internal/coverage/registry.go:192 @4460c5f9e — "Pick/pack mistakes are recorded only since 2026-07-14"
29. `anchorflow` 196d415a0 — Quick Pick screen and the legacy wave page removed, 2026-04-20
30. `anchorflow` b720c5d4c — waves engine removed, measured on production: 0 waves, 0 wave_orders, 0 of 14 carts; 12 routes, WaveService 1,476 lines, WaveRepo 753, a stuck-wave alert check, four wave-guarded pack-station branches; migration 374 drops four tables; the dropped table caught by the testcontainer integration suite; 46 files, 11,180 lines deleted by `git show --stat`, 2026-08-13
31. `anchorflow` 9ee528ed1 — 36 caller-less routes removed, including Quick Pick ("whole feature coded, zero UI"), 2026-08-13

Source is private; available on request.
