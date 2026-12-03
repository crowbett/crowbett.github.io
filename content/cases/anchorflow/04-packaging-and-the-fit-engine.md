---
title: Packaging and the fit engine
part: Taking over the floor
summary: In July none of 5,534 products had dimensions. Rules came first; a 3D fit engine and shape history were each graded against packers' own picks before they spoke.
figure: An order walks down the ladder and stops at the first rung that is sure; a silent rung hands it down, and every answer is graded against the box the packer picked.
---
::brief

- **Problem.** Until 7 May, rate requests (the asks to the carrier for a price) carried a weight and no box size, so one store bought 1,394 Priority Mail labels in five days at an average of $17.91, against $7.94 for USPS Ground Advantage, the slower, cheaper service [1].
- **What I built.** A ladder suggesting a box at the pack station, where orders were boxed: my rules, then a 3D fit engine, then the shipping history of the floor (the warehouse team) [27]; each graded against the box the packer picked [8].
- **Key decision.** Silence over a guess: a rung spoke only when sure, because "A suggestion that's right half the time trains packers to ignore it" [7]. It gave up coverage: mixed orders, 9.9% of volume, first got nothing [7].
- **Result.** Apparel-only orders went live at 84.9% over 698 shipments [4]. At handoff (my notes of 9 September for whoever ran AnchorFlow next), live fit agreement was 82.9% on a replay of past shipments [5].

The box a parcel ships in sets what its label costs, and for most of 2026 AnchorFlow did not know the box. Until 7 May, rate requests carried a weight and no dimensions; at one store, weight-only rating bought 1,394 Priority Mail labels in five days at an average of $17.91, against $7.94 for Ground Advantage [1], a leak told in [chapter 5](../the-rate-engine-and-costs/). The fix that day declared every parcel as one of two hardcoded sizes, which was wrong in both directions: a 24x18x6 carton went out declared as a 9x7x5 [2]. And on 15 July, none of the 5,534 products in the catalogue had dimensions recorded [3].

From that day I built a ladder that suggested a box at the pack station: rules I dictated off the floor, then a 3D fit engine wherever no rule applied, then the floor's own shipping history; as first built, an order none of them answered got no suggestion. Until 27 August the fit engine went live one kind of order at a time, only after a shadow grade, run without showing packers anything, against the boxes packers actually chose cleared a 70% bar. Apparel-only orders cleared it at 84.9% over 698 shipments [4]. At handoff, live fit agreement was 82.9%, measured on a replay [5].

## Milestones

::timeline

| Date | Milestone |
|---|---|
| 2026-05-07 | Every parcel declared as one of two hardcoded sizes [2] |
| 2026-07-15 | Rules rung live; the packer's box recorded for the first time [6][7] |
| 2026-07-17 | Fit engine runs in shadow, then live on hard-good mixes [10][11] |
| 2026-07-21 | Apparel-only goes live at 84.9% over 698 [4] |
| 2026-08-12 | Extreme-point packer reaches production; cooler cavity model added [21][26] |
| 2026-08-27 | Shape history added, then fallback rungs for every order [19][23] |
| 2026-09-08 | Replay keeps the fit engine ahead of shape history [24] |

## Before: the box lived in the packer's head

Before 15 July nothing in software chose a box. The packer chose it, and nothing wrote it down: migration 307, that day, was the first time a shipment recorded which package it left in [6]. There were no product dimensions to compute with and no pick history to learn from. What the floor did have was people who knew the answers, me among them.

## 15 July: rules first, then capture

The first rung went in that afternoon. A rule was data: a SKU (one product's stock code) or a product tag, an inclusive quantity window, and a package. I dictated them from the floor, and with no pick history at all they covered about 54% of ship volume [7]. The resolver spoke only when it was certain. The order had to be one family, a rule had to cover its exact unit count, and mixed orders, 9.9% of volume, got no suggestion at all [7]. The commit says why: "A suggestion that's right half the time trains packers to ignore it, so silence is the feature." [7]

Mixed orders came back the same evening. I answered 23 real combinations by hand, and my answers turned out to be an algorithm rather than a lookup table: "pick the smallest package everything fits in; some items force a rigid box" [3]. That is a packing problem, and packing needs sizes, so I encoded the outcomes as rules over the set of item classes in an order, with a note that "When dims exist, these rules become the training labels rather than wasted work." [3]

Two more pieces landed before midnight. Each shipment froze the suggestion that was on screen beside the box the packer picked, with no foreign key, so rule edits could not rewrite history [8]. And labels were rated and bought on the box the packer picked rather than on the two-size guess [2].

::figure

## The fit engine, one slice at a time

On 17 July the agreement report went in, grading each rule by how often packers took its box, with my bar written into the code: at least 70% consensus before a shape may show "Suggested" [9]. That evening the fit engine's first version ran in shadow, only where every rule was silent [10]. Tests pinned it to the live rules first: four tinctures fit the Tincture Box, a box with a four-pocket divider, five do not. Its physics was conservative on purpose, because "A wrong-big miss costs cents; a wrong-small miss is a repack." [10]

It went live slice by slice, each a shadow grade against frozen packer picks:

- Hard-good mixes at 82.2% over 499 shipments, the same evening [11].
- All-supplement orders, which first graded 55.3%. Modelling the Tincture Box's divider as four pockets took them to 73.3% [12].
- Hats with supplements or hard goods at 75.0% (n=52). Hats with shirts stayed in shadow at 66.5% [13].
- Apparel-only at 84.9% (n=698) on 21 July, while mixed apparel graded 53.7% (n=905) and stayed in shadow [4].

The gate decided on the whole order, because "a garment and a supplement are each live alone and must not be live together" [4]. Missing dimensions were filled in by hand: 86 tee SKUs with none were given the 7.75 x 6.75 x 0.25 that 3,864 tees already shared [4].

## Decisions

### Silence over a guess

On the first day, my 15 SKU rules for supplements followed family patterns exactly, so one rule per family looked like it could replace fifteen [14]. Asked directly, I said the sub-families were "not uniform... but A LOT of them are", and the shortcut was rejected: "A rule that's right for most and wrong for an unenumerable minority is exactly the badge that teaches packers to stop reading badges." [14] By 20 July, ten rules cleared a graduation bar of at least 98% agreement over at least 50 shipments, covering 2,914 shipments; the tincture tag alone was 1,566 at 99.7% [15]. From 16 July to 15 September, 68,214 live labels were stamped as answered by a rule, and the packer took that box on 65,989 [16].

### Freeze the suggestion, and keep a control group

A packer who saw "9x7x5 Suggested" and picked a 10x10x10 overrode the rule; one who saw nothing and picked the same box was just data. "The override IS the experiment, and it's invisible unless the suggestion is frozen at commit time." [8] On 20 July I added a control group: a fixed 3% of orders, chosen by a hash of the order ID, never saw a suggestion, because an enforced rule (one the packer had to follow) "reports ~100% forever whether it is right or has quietly drifted" [17]. Then it went unread. On 12 August I found 1,125 held-out rows that nothing graded, counted as ordinary silence [18]. I switched it off on 27 August, with a comment that it "MUST BE REVIVED WHEN ENFORCEMENT SHIPS" [19].

### Change the packer only on a replay

The first engine packed in shelves, a heuristic that "abandons every cubic inch still free in a layer the moment that layer closes" [20]. On 25 July I added an extreme-point packer behind a seam, with production unchanged, and graded both on the same baskets (an order's set of items): 64.1% to 66.8% over 4,198 silent shipments [20]. It went to production on 12 August after a 30-day replay: on the 6,228 baskets where rules were silent, agreement rose from 60.7% to 67.1%, and where the two packers disagreed the new one was right 472 times to 79 [21].

### Shape history: cut the catch-all, then add fallbacks under their own names

By late August the fit engine's silence had causes no geometry could touch. Over 30 days, 1,557 shipments had an unmeasured SKU, 1,116 an unclassed one, and 959 were mixed apparel:Yet the floor was consistent on those baskets, 93.7% on unmeasured ones and 96.9% on unclassed [22]. On 27 August I added shape history: what the floor last shipped for this basket, a mode over a ladder of basket keys, rebuilt nightly [23]. On an offline replay over 25,021 shipments, train and test disjoint in time, the same items in the same quantities scored 98.6%, the same classes and quantities 89.1%, and the same set of classes 67.0%; that third tier stayed out of the trusted rungs [22]. A catch-all, the house default for any basket, scored 0.5%: "It existed to guarantee a 100% suggestion rate and it guaranteed a 100% suggestion rate — of noise." I cut it, and the ladder was allowed to decline [22].

The same afternoon, at 15:56, I reversed half of that. I wanted every package to get an answer ("the whole goal is 100% suggest/enforced rate"), and I added fallback rungs below the trusted ones: the fit engine outside its live slices at 56.2%, then classes, unit-count band and the house default at 63.1%, 10.5% and 0.2%. What separated them from the cut tier was the stamp: each rung wrote its own source on the shipment, so its accuracy was graded apart from the trusted numbers [19]. From 28 August to 15 September, shape history answered 1,471 shipments and was taken on 1,056; the open fit rung answered 1,904 and was taken on 1,355 [16]. On 8 September a replay settled the order of the top rungs: on fit baskets the floor's own history agreed 86.6% and the engine 87.9%, so "The shape rung does not belong ahead of fit." [24]

At handoff the ladder was one function: each rung returned nothing when it was not sure, and the order fell to the next [27].

```go
	if len(rules) > 0 {
		sug, err = s.matchWithRules(ctx, orgID, units, total, rules)
	} else {
		sug, err = s.fitSuggest(ctx, orgID, units)
	}
	if err != nil || sug != nil {
		return sug, err
	}

	sug, err = s.shapeSuggest(ctx, orgID, units)
	if err != nil || sug != nil {
		return sug, err
	}

	sug, err = s.fitOpenSuggest(ctx, orgID, units)
	if err != nil || sug != nil {
		return sug, err
	}
	return s.shapeFallback(ctx, orgID, units)
```

## What broke

### The pilot that recorded nothing

The selector first went to admins only [6], and by evening there was nothing to grade: 0 suggestion-and-pick pairs across 220,328 shipments, because admins don't pack [25]. At 21:56 I flipped the single gate so every packer saw the selector [25]. The first frozen suggestion was recorded at 07:15 the next morning [16].

### The cooler was a brick

Cooler orders were dark. All four cooler SKUs failed classification, so the engine bailed before it loaded dimensions and never spoke on 2,494 cooler orders [26]. Dimensions alone would have been worse: as a solid brick, a cooler with supplements escalated to a 24x15x15 at $3.52, where the floor had put 358 of 360 measured cooler shipments in a 14x14x14 at $1.72 [26]. I taped the cooler's usable cavity, 11 x 8.25 x 8.5 inches, and on 12 August the engine learned to pack inside it. Graded on those 360 shipments, the brick model agreed 96.7% and the cavity model 99.4% [26]. Coolers stayed in shadow.

## What it measured

| What | Measured |
|---|---|
| products with dimensions, 15 July | 0 of 5,534 [3] |
| fit engine go-live, apparel-only | 84.9% over 698 [4] |
| extreme-point packer, 30-day replay | 60.7% to 67.1% of 6,228 [21] |
| shape history, offline replay | 98.6%, 89.1%, 67.0% over 25,021 [22] |
| rule-stamped labels, 16 Jul–15 Sep: answered, taken | 68,214, 65,989 [16] |
| fit-stamped labels, 16 Jul–15 Sep: answered, taken | 11,961, 9,048 [16] |
| live fit agreement at handoff, replay | 82.9% [5] |

## What I'd change

- Measure products on the way in. The fit engine waited on a tape measure or a convention, and 1,557 shipments were still silent for want of a dimension over 30 days measured in late August [22].
- Settle the coverage question first. I wrote that the ladder may decline and asked for a 100% suggestion rate on the same day; the stamps kept the numbers honest, but the control group was the price [19].

The box the packer picked then went into the rate request, which is [chapter 5](../the-rate-engine-and-costs/).

## Sources

1. `anchorflow` b3d9741ff — rate requests sent weight only; at one store 1,394 Priority Mail shipments in 5 days at $17.91 avg vs $7.94 avg for Ground Advantage; two-size heuristic, 2026-05-07
2. `anchorflow` e60c5f1fe — labels rated and bought on the box the packer picked; before, two hardcoded sizes, "a 24x18x6 carton shipped declared as 9x7x5", 2026-07-15
3. `anchorflow` 5f8479a76 — class-set rules from 23 real combos; "ZERO of 5,534 products have dimensions recorded"; rules to become training labels, 2026-07-15
4. `anchorflow` d30ef3a95 — apparel-only live at 84.9% (n=698), clearing the 70% bar; mixed apparel 53.7% (n=905) stays shadow; 86 tee SKUs given 7.75 x 6.75 x 0.25, the convention 3,864 tees shared, 2026-07-21
5. `anchorflow` docs/HANDOFF.md:98@4460c5f9e — "Live fit agreement was 82.9% measured on the replay", 2026-09-09
6. `anchorflow` b9b522373 — packer packaging selector, admin pilot; migration 307 adds packaging_type_id to order_shipments, 2026-07-15
7. `anchorflow` 011ed8211 — packaging rules (migration 309) cover ~54% of ship volume with zero pick history; mixed orders (9.9%) get no suggestion; "silence is the feature", 2026-07-15
8. `anchorflow` 4fb7e4d11 — suggestion frozen beside the pick, no foreign key (migration 313); "saw '9x7x5 Suggested' and picked 10x10x10 -> they OVERRODE us", 2026-07-15
9. `anchorflow` 7cca2c6d3 — Suggestions agreement report; "≥70% qualifies a shape to show Suggested", 2026-07-17
10. `anchorflow` 732977311 — fit engine v1 in shadow, only where rules are silent; anchor tests "4 tinctures fit the Tincture Box, 5 don't", hat+tincture to Multi Box; "A wrong-big miss costs cents", 2026-07-17
11. `anchorflow` b8b213235 — fit engine live on the hardgood-mix slice, shadow-graded 82.2% over 499 shipments, 2026-07-17
12. `anchorflow` 796deaea5 — Tincture Box as four pocket slots; all-supplement 55.3% to 73.3%, 2026-07-17
13. `anchorflow` 7cdbd7ddd — hat with supplements or hard goods 75.0% (n=52) live; shirt-mixed hat orders stay shadow at 66.5%, 2026-07-18
14. `anchorflow` aadcb2102 — one family rule to replace 15 SKU rules, rejected, 2026-07-15
15. `anchorflow` 7f910f5e4 — rule graduation at ≥98% over ≥50 shipments; ten rules qualify covering 2,914 shipments; the tincture tag 1,566 at 99.7%, 2026-07-20
16. `anchorflow` final production database, aggregate query — live labels with a picked box, by suggestion source, 2026-07-16 to 2026-09-15: rule 68,214 answered, 65,989 taken; fit 11,961 and 9,048; shape 1,471 and 1,056; fit_open 1,904 and 1,355; first suggestion recorded 2026-07-16 07:15, measured 2026-12-02
17. `anchorflow` 2146ee433 — permanent 3% holdout; an enforced rule "reports ~100% forever"; measured 3.04% over 200k IDs, 2026-07-20
18. `anchorflow` 0d3597218 — the holdout was write-only: 1,125 rows, counted as silence, 2026-08-12
19. `anchorflow` cce0a1cdf — the pyramid, 2026-08-27 15:56: "the whole goal is 100% suggest/enforced rate"; fit_open 56.2%, shape kinds, band and org 63.1%, 10.5%, 0.2%, each with its own suggested_source; holdout set to 0, "MUST BE REVIVED WHEN ENFORCEMENT SHIPS"
20. `anchorflow` 8f92c7a8a — extreme-point packer behind a seam, not wired; 64.1% to 66.8% over 4,198 silent shipments; 0 of 28 anchors change, 2026-07-25
21. `anchorflow` d5e1c5e67 — extreme-point packer into production after a 30-day replay: silent 6,228, 60.7% to 67.1%; right 472:79 where they disagree, 2026-08-12
22. `anchorflow` internal/services/packaging_shape_history_test.go:25–63 and internal/services/packaging_shape_key.go:1, 21–27@4460c5f9e — 30-day silence (1,557 unmeasured, 1,116 unclassed, 959 mixed apparel); floor 93.7% and 96.9% consistent; tiers 98.6%, 89.1%, 67.0% over 25,021 shipments, train/test disjoint, offline replay; org mode 0.5%, cut; a 100% suggestion rate "of noise"
23. `anchorflow` 68691632a — shape history (migration 452), rebuilt nightly, 2026-08-27
24. `anchorflow` 64a379cac — snapshot replay by rung; on fit baskets history 86.6% vs engine 87.9%, 2026-09-08
25. `anchorflow` 4237f5ad4 — selector launched floor-wide at 21:56; the admin pilot recorded 0 rows across 220,328 shipments, 2026-07-15
26. `anchorflow` 112b63220 — cooler cavity model: four cooler SKUs dark on 2,494 orders; brick to a 24x15x15 ($3.52) vs 358 of 360 in a 14x14x14 ($1.72); cavity 11 x 8.25 x 8.5; 96.7% to 99.4% over 360, 2026-08-12
27. `anchorflow` internal/services/packaging_suggestion_service.go:69-87@4460c5f9e — the ladder at handoff: the store's rules (or the live fit slices when it had none), then shape history, then open fit, then the shape fallbacks; each rung returns nil when unsure

Source is private; available on request.
