---
title: Labels, printers and the end of the day
part: Taking over the floor
summary: I moved the label purchase from order import to the packer's Enter until none was bought before the pack station, and closed each day's USPS mail in one run.
figure: The five places AnchorFlow bought a label, from earliest in an order's life to latest; the three before the pack station were all retired by April.
---
::brief

- **Problem.** On ShippingEasy, the company's shipping software before AnchorFlow, the label (the postage bought to ship an order) printed before anyone knew what was on the shelf, and by my account labels misprinted [1].
- **What I built.** Label buying moved later, step by step, to the pack station where orders were boxed [2]; a Go agent on each station's PC printed it [25]; one person closed each day's USPS mail in one run [23].
- **Key decision.** No label before the pack station, because "Label creation is a money-spending, hard-to-reverse action" [2]. It reversed my own 25 March path that bought a label on the last scan of the picker, who pulled items off shelves [14].
- **Result.** From 30 June to 14 September the USPS closes filed 765 SCAN forms, the carrier's end-of-day manifests, covering 119,180 labels [3]; in August, 48,242 of 48,314 USPS labels rode a real SCAN form [39].

On ShippingEasy the label came first. It printed with the packing slip before anyone knew whether the items were on the shelf. In AnchorFlow I moved the purchase later, a step at a time, until the product doc could state the rule: "Labels never print before the pack station" [2]. A small Go agent on each pack station's PC put the label on paper, and at the end of the day one person closed out the USPS mail. From 30 June to 14 September the USPS closes filed 765 SCAN forms (the carrier's end-of-day manifest) covering 119,180 labels [3].

## Milestones

::timeline

| Date | Milestone |
|---|---|
| 2026-02-18 | Go print agent replaces QZ Tray, a per-user Java install [25] |
| 2026-02-24 | Finishing a cart stops buying labels [10] |
| 2026-03-03 | Orders import without auto-shipping [11] |
| 2026-04-11 | Labels created only at the pack station [13] |
| 2026-04-16 | Agent 1.8.1 fixes updates that never restarted [41] |
| 2026-06-10 | Serial Pack: label bought on the packer's Enter [15] |
| 2026-06-30 | USPS end-of-day close switched on [7] |
| 2026-07-23 | One-run "Close day" at truck time [21][23] |

## Before: print first, find out later

By my account, labels had to be printed before we even knew what was there, and they misprinted [1]. The first commit of AnchorFlow lists it as a pain point: "Labels must print BEFORE picking (causes verification issues)" [4]. On 13 March the project notes put it in floor terms. Apparel was made in-house, so orders often arrived before their items were ready, and the old workflow "printed labels with packing slips upfront, causing missing labels and overflow when items weren't ready" [5].

There was no SCAN form either. I wrote manifest code on 3 February [6], and it sat unused: on 30 June the `manifests` table was still empty [7].

## When the label is born

AnchorFlow's first design repeated the habit it was built to end. The first commit bought a label when the picker scanned an order's last item [4]. The printer design of 2 February added a purchase on order import, before anyone had touched the order [8]. On 19 February cart picking bought labels for a whole cart when the picker finished it [9].

Then the moment moved later:

- **24 February.** Finishing a cart stopped buying labels. The cart went to the pack station, where the packer scanned each tote (the container on the cart holding one order) and bought its label [10].
- **3 March.** "Orders now import without auto-shipping" [11], before the warehouse went live on 18 March [12].
- **11 April.** The picker's last scan stopped buying labels: "Labels are ONLY created at the pack station, never during picking" [13]. On 25 March I had formalised that very path, "picker scans last item → auto-buy label", so this reversed my own decision [14].
- **10 June.** Serial Pack: the label was bought when the packer presses Enter on the one order in their hands [15].

::figure

The product doc gives the reason: "Label creation is a money-spending, hard-to-reverse action" [2]. My own line in the serial-pack plan was blunter: "pre-batched would also limit our skepticism against ourselves". A pre-bought stack asks packers to trust a decision made minutes ago that they can't question. The plan also found why labels came out of order: "nothing orders BETWEEN bursts", which one label per Enter "dissolves … by construction" [16].

The first serial print was slow ([chapter 2](../picking-and-packing/) has the number). By September a ground label on the one-call path (the label bought in a single carrier call, at the rate pinned earlier) took a median 1.65 s from commit to stored label, measured on production [17].

Bulk printing never went away: an admin could still stage a run and print it at once [18]. The rule the code enforced was "never before the pack station". "Only on Enter" held for serial packing alone.

## Closing the day

On 30 June I switched the manifest code on. A "Close out for pickup" button, open to carrier managers, put every unmanifested USPS label onto forms of up to 500 [7]. The screen said "No manifests yet" because the UI read the wrong response shape, and the chunks ran one after another until the request timed out with "~1000 of ~1800" labels manifested [19]. All 15 forms that day sat "frozen at status='created'", because nothing recorded acceptance [20].

Then the close multiplied. By 23 July the driver was being handed 19–37 SCAN forms a day. Labels bought between 15:00 and 17:00 often never reached a form (386 of 581 on 21 July), and about 40% of closes happened after the truck had gone [21]. Part of the splitting was upstream. Labels bought with an inline ship-from address were filed under hidden per-address warehouse records, so one 228-label close came back as 8 forms. Sending an explicit `warehouse_id` fixed it, and ShipStation's support confirmed the mechanism [22].

On 23 July I cut over to "Close day & print SCAN forms": one person, one print run, at truck time [21][23]. Over the 30 days to 21 August the median form was filed at 14:57 Chicago time [24].

## Decisions

### A Go agent on every station, not a Java plug-in

The first printing path was QZ Tray, a per-user Java install that turned HTML into ZPL (the command language of the Zebra label printers) through headless Chrome [8]. On 18 February I replaced it with a Go binary that dials out to the server over a WebSocket and sends raw ZPL to the Zebra printer [25]. The commit pitched "a single binary per warehouse"; in practice it became one per pack-station PC, 11 agents by May [25][26]. The server never talked to a printer: if an agent was offline, its jobs waited in `print_queue` [27]. From 25 February the agent updated itself, verifying a SHA-256 checksum before swapping the binary [28]. The same day I found ZPL going to "Microsoft Print to PDF", "which accepted it silently"; from then setup filtered out virtual printers [29].

### Printer ownership is a table

On 22 June, 3 of ~1,200 jobs printed at the wrong station, across 2 operators. The server had matched a job's printer name against every connected agent's self-reported printer list and round-robined between them, so a PC that briefly saw a neighbour's network printer could win [30]. I routed each job only to the printer's owner of record, and the next day made ownership its own table, `printer_bindings` [30][31]. A stray print then traced to a cold cache ~7 minutes after a deploy. From then a cold cache failed closed, because "a DB that can't serve bindings can't serve label content either, so there's nothing to misprint, only to defer" [32]. From 1 July the server compared the agent that acknowledged each print with the owner it had routed to, and alarmed on a mismatch [33].

### PDF from the carrier, ZPL to the printer

The label format flipped three times: the default went from ZPL to PDF on 27 February, the pack station went back to ZPL on 10 March, and the default went to PDF for good on 14 April, when I found that "When requesting ZPL, ShipStation only generates a tracking strip" [34][35][36]. That stub, ~300-800 bytes with no address block, had printed blank [37]. From then the server asked the carrier for a PDF and rasterised it into ZPL for the Zebra. The same converter cropped the USPS SCAN form onto a thermal label, so the day's forms printed at a station's Zebra [38][21].

### Tomorrow's labels wait for tomorrow

A single close was only safe with next-day stamping. Once the day's first close had run, a label bought afterwards carried the next business day's ship date and could not join that day's forms [23][21]. In August, 48,242 of 48,314 USPS labels rode a real SCAN form, against 48,278 of 60,576 in July [39]. The plan projected ~4–7 forms a day [21]; from the cutover to the last form on 14 September the close filed 388 forms over 37 days, 10.5 a day [40].

## What broke

### An update that never came back

Version 1.8.0 of the agent updated itself and stopped. "ApplyUpdate called os.Exit(0) which Windows SCM treats as clean stop", so Windows never restarted the service, and "agents that auto-updated never came back online" [41]. On 16 April, version 1.8.1 exited with os.Exit(1) so Windows restarted it, set restart-on-failure at install, and repaired that setting on every start. Stations already dark got a manual PowerShell upgrade script [41].

The updater had a quieter failure too. On 4 August I found that "v1.9.0 and v1.10.0 were published and never reached a single agent" [42]. The installer job ran on Linux and had failed on every tag, so tagging a release published nothing; v1.7.0 to v1.10.0 had been uploaded by hand [43]. No server screen showed a station's version; from then agents reported it when they connected [42].

### The printer loop that blinded Sentry

On 12 August a station was deleted and re-enrolled under a new name. Its printer binding went with it, but four users' default printer still carried the old name. One job inherited it on 19 August, and the 5s retry sweep "logged an error plus a Sentry event ~17k times a day" (Sentry is the error-reporting service) [44]. On 20 August I typed the case as unroutable, so the job failed where an operator could see it [44]. By then the quota was gone: "6,213 identical events in a day", and "Sentry has been dark since 2026-08-20T02:10Z" [45]. The 1 September audit found 6,213 of 6,220 events in 14 days came from that one loop [46]. On 1 September I throttled the capture to once an hour per printer [45].

## What it measured

| What | Measured |
|---|---|
| Real SCAN forms, 30 June to 14 September | 765, covering 119,180 labels [3] |
| USPS labels on a real SCAN form, August | 48,242 of 48,314 [39] |
| SCAN forms a day before the one-run close | 19–37 [21] |
| SCAN forms a day after it | 10.5 (388 over 37 days) [40] |
| Ground label, one-call path, commit to stored, median | 1.65 s [17] |
| Jobs printed at the wrong station, 22 June | 3 of ~1,200 [30] |
| Sentry events from one unbound printer in a day | 6,213 [45] |
| Print agents on the floor, May | 11 [26] |

## What I'd change

- **Make the fleet visible on day one.** The agent updated itself from February, but the server could not see a station's version until August [28][42].
- **Sign the binary and roll back a bad start.** The agent checked a checksum the server sent, and restored the old binary only if the new one could not be moved into place [28][47]. A version that installed and then crashed stayed installed.
- **Record failed reprints.** A reprint went straight to the agent and wrote no `print_queue` row, so one that reached no printer left no trace. I named the fix on 3 September and left it as an open decision [48].

What a label cost depended on the box it was bought for, which is [chapter 4](../packaging-and-the-fit-engine/).

## Sources

1. My own account, recorded 2026-12-02 — not a measurement. Labels printed before we knew what was there; labels misprinting on ShippingEasy.
2. `anchorflow` PRODUCT.md:64@4460c5f9e — "Labels never print before the pack station. Label creation is a money-spending, hard-to-reverse action."
3. `anchorflow` final production database, aggregate query — 765 real SCAN forms (one synthetic seed row excluded) covering 119,180 labels, ship dates 2026-06-30 to 2026-09-14, measured 2026-12-02
4. `anchorflow` e0ca18220 MIGRATION_PLAN.md and internal/services/pick_service.go — first commit; "Labels must print BEFORE picking (causes verification issues)"; a label created when an order's last item is picked, 2026-01-27
5. `anchorflow` de0cee89b .planning/PROJECT.md — orders "frequently arrive before items are ready"; "Old workflow printed labels with packing slips upfront, causing missing labels and overflow when items weren't ready", 2026-03-13
6. `anchorflow` e59a60a5c — carrier manifest client and service, 2026-02-03
7. `anchorflow` f6a36d83c — USPS end-of-day SCAN form close-out, "Close out for pickup", chunked at 500 per form; "manifests table currently empty", 2026-06-30
8. `anchorflow` b16ed4a1e docs/plans/2026-02-02-zebra-printer-integration-design.md — label purchased on order import; QZ Tray, HTML rendered to ZPL, 2026-02-02
9. `anchorflow` d1f51df02 internal/services/wave_service.go — labels created for every picked order when a cart's picking completes, 2026-02-19
10. `anchorflow` eb0b1be1e — "Pickers no longer create shipping labels on wave complete"; per-tote labels at the pack station, 2026-02-24
11. `anchorflow` 5ae81e68f — "Orders now import without auto-shipping", 2026-03-03
12. `anchorflow` internal/coverage/registry.go:77-80@4460c5f9e — the ShippingEasy cutover, first AnchorFlow shipped order on 2026-03-18
13. `anchorflow` c71b3112b internal/services/pick_service.go — "Labels are ONLY created at the pack station, never during picking", 2026-04-11
14. `anchorflow` bba90b6cd — "picker scans last item → auto-buy label", 2026-03-25
15. `anchorflow` ba8a1c294 — Serial Pack Mode, the label bought on the packer's Enter, 2026-06-10
16. `anchorflow` ba8a1c294 docs/plans/2026-06-10-serial-pack-mode.md — §1 "pre-batched would also limit our skepticism against ourselves"; §3 "nothing orders BETWEEN bursts … Serial mode dissolves this by construction", 2026-06-10
17. `anchorflow` 94f426292 — one-call ground labels p50 1.65s commit to persist, measured on production 2026-09-02 to 2026-09-04
18. `anchorflow` 0c2248c8b — staged pack batches: an admin stages and prints a run, 2026-06-29
19. `anchorflow` 7755478af — "No manifests yet"; sequential chunks timed out, "manifested ~1000 of ~1800", 2026-06-30
20. `anchorflow` 4f4af42dc — "6/30: 15 forms, all frozen at status='created'", 2026-07-01
21. `anchorflow` 3d2a05e97 docs/superpowers/plans/2026-07-23-scanform-consolidated-close.md — 19–37 SCAN forms a day handed to the driver; labels created 15:00–17:00 stranded (07-21: 386/581); ~40% of closes after the truck; one person, one print run, at truck time; ~4–7 forms a day projected; the SCAN form cropped and re-encoded as 4x6 ZPL; measured 2026-07-23
22. `anchorflow` 99e9d1eb5 — hidden per-address warehouse records split SCAN forms, one 228-label close returned 8 forms; explicit warehouse_id, mechanism confirmed by ShipStation support, 2026-07-23
23. `anchorflow` c2acb29ed — consolidated close-day cutover with post-close next-day ship_date stamping, 2026-07-23
24. `anchorflow` 12b687b41 — trailing 30 days: 237 manifests, median 14:57 Chicago, measured on production 2026-08-21
25. `anchorflow` e671297d7 — Go print agent replaces the per-user QZ Tray Java install with "a single binary per warehouse"; WebSocket and raw ZPL, 2026-02-18
26. `anchorflow` ab58ac40c — "Once all 11 agents report v1.9.0", 2026-05-13
27. `anchorflow` docs/runbooks/print-pipeline.md:27@4460c5f9e — the backend never pushes to a printer; an offline agent's jobs queue in print_queue
28. `anchorflow` 663ce6592 — agent auto-update: download, verify SHA256 checksum, restart, 2026-02-25
29. `anchorflow` 6f6b91cb6 — ZPL sent to "Microsoft Print to PDF", "which accepted it silently"; virtual printers filtered, 2026-02-25
30. `anchorflow` 9745c0ced — round-robin among self-reporting agents, "3 of ~1,200 jobs misrouted today across 2 operators"; route only to the owning agent, 2026-06-22
31. `anchorflow` 978b2c1c0 — route by authoritative printer_bindings, never self-report, 2026-06-23
32. `anchorflow` afddf75c9 — cold binding cache "~7 min after a deploy"; fail closed, 2026-06-24
33. `anchorflow` 900029b89 — alert when the acking agent is not the routed printer's owner, 2026-07-01
34. `anchorflow` a92e6f214 — default label format changed from ZPL to PDF, 2026-02-27
35. `anchorflow` 0b38cda9e — ZPL instead of PDF at the pack station, 2026-03-10
36. `anchorflow` 9a337fabf — "When requesting ZPL, ShipStation only generates a tracking strip"; labels requested as PDF, 2026-04-14
37. `anchorflow` aa82527b1 — tracking-strip stub "~300-800 bytes, no address block", "printed blank", 2026-04-16
38. `anchorflow` internal/services/pdf_to_zpl.go:32, 145@4460c5f9e — a label PDF rasterised to ZPL; a cropped SCAN form region rendered to ZPL with a header
39. `anchorflow` final production database, aggregate query — USPS labels (GlobalPost excluded) on a real SCAN form: 48,278 of 60,576 in July 2026, 48,242 of 48,314 in August, measured 2026-12-02
40. `anchorflow` final production database, aggregate query — real SCAN forms after the 2026-07-23 close-day cutover, to 2026-09-14: 388 forms over 37 days, 10.5 a day, 83,732 labels, measured 2026-12-02
41. `anchorflow` 4effbc508 — v1.8.0 "ApplyUpdate called os.Exit(0) which Windows SCM treats as clean stop … agents that auto-updated never came back online"; v1.8.1 uses os.Exit(1), 2026-04-16
42. `anchorflow` 95d793a8a — "v1.9.0 and v1.10.0 were published and never reached a single agent"; agents report their version on connect, 2026-08-04
43. `anchorflow` 96af70fdd — installer job on ubuntu-latest failed on every tag, so the release had no assets, 2026-08-04
44. `anchorflow` 9f3d4fd20 — station re-enrolled under a new name while four default printers kept the old one; the 5s sweep "logged an error plus a Sentry event ~17k times a day"; unroutable jobs now fail, 2026-08-20
45. `anchorflow` ade7e96e3 — "6,213 identical events in a day", "Sentry has been dark since 2026-08-20T02:10Z"; capture throttled to once per hour per printer, 2026-09-01
46. `anchorflow` docs/audits/2026-09-01-ops-surface-audit.md:19@4460c5f9e — "6,213 of 6,220 events in 14d are that loop"
47. `anchorflow` internal/printagent/updater_windows.go:20-30@4460c5f9e — the old binary renamed to .old and restored only if the install fails
48. `anchorflow` 95da8b352 — a reprint writes no print_queue row; the record left as an open decision, 2026-09-03

Source is private; available on request.
