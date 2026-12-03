---
title: The rate engine and what it cost to run
part: Orders, postage and production
summary: Priority Mail fell from 9.0% of labels in April to 0.2% in July after rate requests began carrying a box size: about $49k a month, by estimate.
figure-cost: The average cost of a Priority Mail label and of a Ground Advantage label in each month, March to August 2026.
figure: Priority Mail as a share of each month's labels, March to August 2026: the April peak, the July low and the August rise.
---
::brief

- **Problem.** Until 7 May, rate requests for each label (the postage bought from a carrier) carried a weight but no box size, so USPS quoted full-price Priority Mail, its faster and far dearer service [20].
- **What I built.** A rate engine, the code that priced every label across the carriers: one `POST /v2/rates` to every carrier, drop rates for packaging the parcel doesn't use, recommend the cheapest [9].
- **Key decision.** On 7 May I sent dimensions before I had box data: a guessed 4×4×6 box, or 9×7×5 above 32 oz or 5 items [20]. That traded a real box for a guess, and the guess bought Priority labels again in August [22].
- **Result.** Priority Mail went from 4,927 labels, 9.0% of April's, to 123, 0.2% of July's [1]: about $49k a month, an estimate, not a measurement [2].

On 7 May I found that one store had bought 1,394 Priority Mail labels in five days, at an average of $17.91 against $7.94 for Ground Advantage [20]. Every label the floor (the warehouse team) bought was a choice between carriers, services and prices, and I had built a rate engine to make it: ask every carrier at once, keep the rates that fit the parcel, buy the cheapest that keeps the delivery promise. But its rate requests carried a weight and no box size, so USPS quoted full-price Priority Mail where a cheaper service would have done.

This chapter is how that leak closed, and how it came back twice. The saving in the brief is an estimate whose assumption I state below [2]; the UPS work produced a projection of $18,421 a month, and it stayed one [3].

## Milestones

::timeline

| Date | Milestone |
|---|---|
| 2026-01-27 | Rate shopping across USPS and UPS in the first commit [7] |
| 2026-02-25 | Rate shop switched to `POST /v2/rates`; it had found nothing before [8] |
| 2026-05-07 | 1,394 Priority labels in 5 days found; guessed box sent [20] |
| 2026-06-10 | Rates shopped and pinned on each order before packing [10] |
| 2026-07-15 | Labels rated on the box the packer picked [21] |
| 2026-08-19 | 367 of 368 Priority labels traced to a boxless pin [22] |
| 2026-08-24 | Sorts moved to the billed total; unused packaging rates filtered out [14][23] |
| 2026-08-26 | Per-packer UPS pilot: six packers, 562 orders a day to 2 September [18] |

## Before: postage nobody could see

By my account, ShippingEasy's reports (ShippingEasy was the shipping software the company ran on before AnchorFlow) were poor and CSV-only, so cost questions went to Excel [4]. The repo doesn't record how ShippingEasy chose rates.

Early on, spend figures came from Stamps.com's reports. On 1 April I excluded the `usps_first_class_mail` service code from rate shopping at 02:02, then reverted it at 02:17: ShipEngine (the carrier API AnchorFlow bought labels through) sends Ground Advantage, the cheaper USPS service, under that old code, and "Stamps.com reports confirm 85% of spending is Ground Advantage" [5]. On 8 April the shipping tab began showing postage against what the customer paid [6].

## The engine: one request, every carrier, cheapest wins

The rate shop is in the first commit, on 27 January: rates across USPS and UPS through ShipEngine, expedited orders limited to three days or fewer, the cheapest rate selected [7]. Until 25 February it found nothing, because it called an endpoint that "returns previously-calculated rates (always empty)"; I switched it to `POST /v2/rates` that day [8].

By the handoff, the notes I left on 9 September for whoever ran AnchorFlow next, one pass decided every label [9]:

1. Build the shipment on the box the packer chose, falling back to a guessed size when there is no box data.
2. Ask every carrier in one `POST /v2/rates`, through a cache and a circuit breaker.
3. Drop rates for packaging the parcel doesn't use.
4. Apply carrier policy: no media mail (a USPS rate the floor can't use for general merchandise); UPS Ground only for a qualifying box and an opted-in packer; next-day air only for paid speed.
5. Sort on the billed total and recommend the cheapest.

One function, `selectPinnedOrCheapest`, made the final call for every path that bought a label [9]. On 10 June the engine moved ahead of the packer: a worker shopped each order before it was packed and pinned the carrier, service and price on it, and I built a path that bought a pinned order with a single `POST /v2/labels` call [10]. Because the pin came before packing, it was priced on the guessed box, which is how Priority Mail came back in August.

A page called the rate calculator, a managers' quote tool added on 13 May, was something else; I deleted it on 13 August as an orphan "reachable only by typed URL", 3 commits ever [11].

## What it cost to run

Running the system cost far less than postage.

- **Hosting.** By my account Railway usually ran about $50–70 a month for the whole system [4].
- **Sign-in.** Clerk handled sign-in from February until I replaced it in August [12], as [chapter 13](../security-and-permissions/) tells. By my account that saved $100 a month [4].
- **CI.** The one bill the repo measures: August's 693 pushes to main, each a ~24-job CI run, cost $237 in GitHub Actions minutes [13].
- **The carrier API.** The largest line was the API-only plan the company negotiated with ShipStation/ShipEngine, about $9k a year by my account [4].

## Decisions

### Compare what a label bills, not what it advertises

Every comparison sorted on the base rate; the surcharge field "was parsed and referenced nowhere in the repo" [14]. USPS puts nothing in that field, so the bug cost nothing while we bought USPS only. UPS puts residential, rural and fuel charges there, and they "ran 25-58% of the base on every UPS quote measured" on 24 August [14]. On one 22×10×10 parcel, UPS Ground's base of $7.74 beat Ground Advantage's $11.72, but the billed totals were $12.50 against $11.72 [14]. On base, we would have bought the dearer label and logged a saving.

I made every sort use the billed total and checked it against a purchased label: a quote of 7.74 + 2.90 = 10.64, billed at 10.61 [14]. The order page followed two days later, after the first pilot UPS label read $7.74 for a label that cost $13.15 [15].

### Route UPS on box volume, not weight

The UPS plan, measured on the live account on 19 August, found the gap: USPS prices a flat $8.89 for any parcel up to 1,728 cubic inches (one cubic foot) and falls off a cliff above it, while UPS barely moves [3]. The 14×14×14 cooler box cost $21.67 by USPS and $12.56 by UPS [3].

The alternatives the doc records:
- **Weight**, the existing 48 oz gate, was wrong both ways: a 10×10×10 at 3 lb passed and UPS lost by $3.55; a 14×14×14 at 2.9 lb failed and UPS won by $9.11 [3].
- **Zone** didn't change the answer for the largest box: the 24×15×15 won 55/55 real parcels across zones 2-8 [3].
- **A list of box names** would miss the next duplicate box the catalogue held under permuted dimensions [3].

I chose volume over 1,728, each side rounded up as USPS bills it. Below the cliff, UPS won 31% of 577 parcels but by about a dollar, so I closed that lane [3]. Across five oversize boxes the doc projects $18,421 a month. That is measured quotes times volume: a projection [3].

### The pilot is a person, and it fails closed

The two candidate stores carried ~97% of qualifying volume, so "opting one in is not a pilot, it is the entire rollout on day one" [16]. I made the switch a per-packer permission instead. A failed lookup read as not opted in, because "a carrier choice must never be made by a DB timeout", and failing closed printed the USPS label the floor always printed [17]. From 26 August to 2 September, the six packers holding it moved 562 orders a day [18]. The handoff note records stage 1 as shadow-only and stage 2, the first store, as blocked on an account decision [3][19]; the per-packer pilot ran alongside it.

## What broke

### Priority Mail, three times

**Symptom.** On 7 May I found 1,394 Priority Mail labels in 5 days at one store, averaging $17.91 against $7.94 for Ground Advantage [20]. **Diagnosis.** The shipment sent to the carrier carried weight and no dimensions, and without dimensions USPS cannot quote Priority Mail Cubic, a cheaper Priority rate priced by box size, so it fell back to full Priority. **Fix.** Send dimensions. But I had no box data yet, so the fix sent a guess: a 4×4×6 box, or 9×7×5 above 32 oz or 5 items [20].

::figure

**After.** Priority Mail was 1.4% of labels in March and 9.0% in April, then 3.7% in May, 0.6% in June and 0.2% in July, before rising to 0.8% in August [1].

The guess came back twice. From 15 July labels were rated on the box the packer picked [21], but the rate pinned before packing still used the guess. On 19 August I found that 367 of 368 Priority labels in the previous 30 days had been bought on a boxless pin; on 271 orders checked, we paid $29.94 a label while Ground Advantage was quoted at $17.86 on 271 of 271 [22]. The fix: a pin beat a cheaper rate only when the customer named a service level. Five days later came the third leak: ShipEngine returns a carrier's whole packaging menu, so a 14×14×14 came back with a flat-rate envelope at $11.12, was selected against it, and was billed $62.83; 75 of the 79 oversize labels since 20 August had bought Priority this way [23]. I filtered out rates for packaging we don't ship. August's Priority labels averaged $32.72 [1].

**The estimate.** April's Priority labels averaged $18.06 against $7.77 for Ground Advantage [1]. If each label that left Priority between April and July could have gone Ground Advantage, the gap is about $49k a month [2]. It is not a measurement: volume and product mix changed over those months too, and no table recorded what each April parcel would have cost on Ground Advantage.

::figure cost

The gap held every month. From March to August a Priority label averaged between $11.93 (June) and $32.72 (August), and a Ground Advantage label between $7.45 (July) and $8.52 (June) [1].

### The ledger that argued the opposite

The shadow comparison first went only to the logs, and the host's log API "offers no filter or aggregate", so the numbers meant to prove the rollout "could not be read back at all". On 24 August I gave it a table, in integer cents [24].

**Symptom.** On the pilot's first real UPS label, that ledger recorded UPS losing by $5.81 [25]. **Diagnosis.** The USPS side benchmarked against the cheapest `usps_` rate, almost always media mail, which the floor can't use for general merchandise. Against the Ground Advantage label we would actually have bought, UPS had won by $4.65 [25]. 252 of the first 254 rows were wrong and none could be repaired, because the quotes behind them were never stored [25]. The same day the table held 375 rows describing 63 parcels, one order writing 91 rows in 15 minutes, because every page open, rate refresh and box tap re-rated the order [26]. **Fix.** Benchmark against the service the engine would really have bought, and keep one row per parcel under a unique index, the dedupe checked as lossless first [25][26].

## What it measured

| What | Number |
|---|---|
| Priority Mail share of labels, April → July | 9.0% → 0.2% [1] |
| Priority Mail labels, April → July | 4,927 → 123 [1] |
| Weight-only bleed at one store | 1,394 labels in 5 days, $17.91 vs $7.94 [20] |
| Boxless Priority pins | 367 of 368 in 30 days; $29.94 vs $17.86 [22] |
| Packers routing UPS | 6, moving 562 orders a day [18] |

Not measured, so not in the table: the Priority Mail drop at about $49k a month, an estimate [2], and the UPS oversize lane's $18,421 a month, a projection [3].

## What I'd change

- Store the full quote pool with every label. The 254 ledger rows were lost for want of it [25], and it is why the $49k is an estimate [2].
- Never let a guessed box reach a purchase. The 7 May fix put an invented box into the rate request [20], and that same guess bought Priority labels again in August [22].

Once a label was bought, the parcel still had to reach the customer, and sometimes come back: [chapter 6](../after-the-label/).

## Sources

1. `anchorflow` final production database, aggregate export of labels by month and service — `usps_priority_mail` share of labels: March 2026 33 of 2,289 (1.4%); April 4,927 of 54,928 (9.0%), average $18.06 against $7.77 for `usps_ground_advantage`; May 2,562 (3.7%); June 388 (0.6%); July 123 of 61,409 (0.2%); August 407 of 48,831 (0.8%), average $32.72; Priority average by month from March $15.61, $18.06, $17.08, $11.93, $19.16, $32.72, Ground Advantage $7.82, $7.77, $7.55, $8.52, $7.45, $8.41; measured 2026-12-02
2. Estimate, not a measurement: (4,927 − 123) Priority labels × ($18.06 − $7.77) is about $49k a month, assuming each could have gone Ground Advantage; inputs from item 1
3. `anchorflow` docs/UPS_CARRIER_ROLLOUT.md@4460c5f9e — measured 2026-08-19: USPS flat $8.89 up to 1,728 cu in; 14×14×14 $21.67 vs $12.56; the 48 oz gate: 10×10×10 at 3 lb lost $3.55, 14×14×14 at 2.9 lb won $9.11; 24×15×15 55/55 across zones 2-8; sub-cliff 31% of 577 by about a dollar; five boxes, $18,421/month projected; stage 2 is a one-store pilot
4. My own account, recorded 2026-12-02 — not a measurement. ShippingEasy reports CSV-only, exports over about two weeks taking around 30 minutes; Railway usually about $50–70 a month; Clerk replaced to save $100 a month; the API-only ShipStation/ShipEngine plan at about $9k a year.
5. `anchorflow` ec9c98ffb, a3580b43f — `usps_first_class_mail` excluded at 02:02, reverted at 02:17: "Stamps.com reports confirm 85% of spending is Ground Advantage", 2026-04-01
6. `anchorflow` efc0c9dd0 — shipping tab's revenue view replaced with postage cost vs shipping paid, with margins, 2026-04-08
7. `anchorflow` 0432421cb — first commit of the shipping service: rate shopping across USPS and UPS via ShipEngine, expedited filtered to three days or fewer, cheapest rate selected, 2026-01-27
8. `anchorflow` 657f74201 — rate shopping called an endpoint that "returns previously-calculated rates (always empty)"; switched to `POST /v2/rates`, 2026-02-25
9. `anchorflow` internal/services/shipping_service_rates.go@4460c5f9e — `GetRatesForPackaging` (line 213), `selectPinnedOrCheapest` (line 368), `shippableRates` (line 1010), `allowedCarrierRates` (line 1035)
10. `anchorflow` 4c3f29ba4, ae160eb57 — real shopped rates pinned before packing; one-call `POST /v2/labels` path for pinned orders, behind a flag that defaulted off, 2026-06-10
11. `anchorflow` d77ee5552, 4bd46ed1e — the rate calculator page added 2026-05-13; deleted 2026-08-13 as an orphan "reachable only by typed URL", 3 commits ever
12. `anchorflow` 85b94c786 docs/own-auth-build-plan.md, 79eb81ac0 — Clerk "Pro $25 + B2B $100 ≈ $125/mo", the add-on forced by 30 staff crossing a 20-member limit (2026-08-24); Clerk removed from the backend, 2026-08-25; 3d95adfc2 — Clerk authentication middleware added, 2026-02-02
13. `anchorflow` b461ace80 — August 2026: 693 pushes to main, ~24-job CI fan-out each, $237 in Actions minutes, 2026-09-01
14. `anchorflow` 1aa3427f8 — compare billed, not base; UPS surcharges "ran 25-58% of the base"; a 22×10×10 at base $7.74 vs $11.72, billed $12.50 vs $11.72; 7.74 + 2.90 = 10.64 quoted, 10.61 billed, 2026-08-24
15. `anchorflow` 6eccac527 — order page shows billed, not base: first pilot UPS label read $7.74, cost $13.15, 2026-08-26
16. `anchorflow` 8b3d634d7 — two candidate stores carry ~97% of qualifying volume; the UPS pilot is a person, not a store, 2026-08-24
17. `anchorflow` 17ebdbc80 — UPS routed for opted-in packers from a permission; a failed lookup fails closed to USPS, 2026-08-26
18. `anchorflow` internal/services/shipping_service_ups_verdicts.go:66-67@4460c5f9e — six packers holding the UPS flag move 562 orders/day, 2026-08-26 to 2026-09-02
19. `anchorflow` docs/HANDOFF.md:96@4460c5f9e — "UPS: stage 1 shadow-only is live, stage 2 blocked on an account decision"
20. `anchorflow` b3d9741ff — weight-only rating bought 1,394 Priority labels in 5 days at $17.91 vs $7.94; dimensions then sent as a 4×4×6 box, or 9×7×5 above 32 oz or 5 items, 2026-05-07
21. `anchorflow` e60c5f1fe — rate and buy labels on the box the packer actually picked, 2026-07-15
22. `anchorflow` c44ff52f7 — 367 of 368 Priority labels in 30 days bought on a boxless pin; $29.94 paid vs Ground Advantage $17.86 on 271 of 271, measured on production, 2026-08-19
23. `anchorflow` 4ec3368ba — phantom flat-rate rows: selected against $11.12, billed $62.83; 75 of the 79 oversize labels since 2026-08-20 bought Priority this way, 2026-08-24
24. `anchorflow` 9d42d653a — the host's log API "offers no filter or aggregate", so the shadow numbers "could not be read back at all"; a table in integer cents (migration 405), 2026-08-24
25. `anchorflow` 5e6647af7 — ledger benchmarked against media mail: recorded UPS losing by $5.81 when it won by $4.65; 252 of the first 254 rows wrong and unrepairable, 2026-08-26
26. `anchorflow` 84e182148 — ledger held 375 rows for 63 parcels, one order 91 rows in 15 minutes, every order-detail open, rate refresh and box tap re-rating it; one row per parcel (migration 442), dedupe checked lossless, 2026-08-26

Source is private; available on request.
