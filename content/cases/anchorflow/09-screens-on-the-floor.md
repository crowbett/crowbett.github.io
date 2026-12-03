---
title: Screens on the floor
part: Seeing and trusting the work
summary: The wall TV went through fourteen design rounds between 7 and 24 August, under one rule: a person compares only to their own history.
figure: The wall's design rounds from 7 August to 9 September, read left to right and top to bottom; the outlined frame is the look on main at the end, the dashed one never merged.
---
::brief

- **Problem.** ShippingEasy, the shipping software the company ran on before AnchorFlow, could not track users, so nobody on the floor (the warehouse team) could see their own work, by my account [1].
- **What I built.** AnchorFlow's own wall, a TV on the warehouse wall showing the floor's live numbers, which went up on 7 August 2026 [3], and a home dashboard rebuilt across 112 commits [8].
- **Key decision.** A person compares only to their own history [26]. The wall ranked on units [25], never drew the leader bigger [26], and showed today only, accepting a board that "is empty most evenings and every weekend" [23].
- **Result.** Fourteen design rounds on main by 24 August, and a fifteenth paused on a branch [4][5]. By my account the pickers and packers loved seeing their own data [1]; no table here measures that.

On the morning of 21 August I looked at the wall, the TV on the warehouse wall that showed the floor's live numbers, and wrote: "it just looks like every other dashboard. the goal was 1 of 1" [13]. It had gone up on 7 August [3]. The floor, the warehouse team that picked, packed and shipped the orders, had first seen its own work in January, on a podium leaderboard sized for all 11 workers, run by the alpha, the small app I built on ShippingEasy's API before AnchorFlow [2]. ShippingEasy itself could not track users, by my account [1].

By 24 August the wall had been through fourteen design rounds on main, and a fifteenth, a rebuild on a branch, was paused at the handoff (the notes I left on 9 September for whoever ran AnchorFlow next) [4][5]. By my account, the pickers and packers loved seeing their own data [1]. No table in this chapter can measure that.

## Milestones

::timeline

| Date | Milestone |
|---|---|
| 2026-01 | The alpha's podium leaderboard goes up on a floor TV [2] |
| 2026-04-02 | Home dashboard becomes a launchpad of 4 action cards [9] |
| 2026-08-04 | The command centre that lasted, from one open-orders pass [10] |
| 2026-08-07 | AnchorFlow's own wall goes up, with its liveness lamp [3] |
| 2026-08-10 | Today-only board chosen, empty evenings and weekends accepted [23] |
| 2026-08-21 | Judged on the real output; Asphalt chosen [13][19] |
| 2026-08-24 | Fourteenth round on main; first cards get graphical forms [4][20] |
| 2026-09-02 | Main TV rebuild starts on a branch, then paused [5] |

## Before the wall

The January board belonged to the alpha. In AnchorFlow's first months my attempts at a live screen did not last. A hidden live view went through three looks in one night, a radar, a pipeline and a generic one, and I rejected all three; the commit that pulled it on 25 April says so in one line [6]. A wallboard TV mode for the dashboard shipped on 4 June and was gone the next day [7].

## The dashboard, rebuilt until it held

The home dashboard was the first screen everyone saw, and I kept rebuilding it: 112 commits touch its file by the handoff [8].

- **2 April.** I turned a static analytics page into a launchpad of 4 action cards: "First day at the warehouse? You see 4 cards telling you what to do. Tap one. Go." The same night it became a dense command centre of 6 sections [9].
- **June.** Tiles you could drag and pin, and the one-day wallboard mode. On 30 June I removed the drag-and-drop for a static KPI (key figure) grid [7].
- **4 August.** The command centre that lasted, built from one open-orders pass "so no two bands can disagree". It ran for admins for a day, then went to everyone, because "Two live dashboards would mean two sets of numbers to keep honest" [10].

From 4 August the dashboard kept names off [10]. Three days later, on 7 August, the names went somewhere else: the wall [3]. By the handoff the dashboard was two objects, a table of stores and a shipped trend, under a header that still carries the rule: "No named people anywhere — per-person output lives on the Team tab only." [11]

## The wall, round by round

The repo records the room as "facts about the room and the hardware, not design decisions", established "by measurement and by failures on the glass": a fixed 1920×1080 canvas, no input device, and a screen "read at ten feet, mid-stride, by people walking past" [12]. The room was bright, where "blacks go grey; browser contrast ≠ room contrast" [13].

::figure

- **7 August.** A dark ranked table that drew its own liveness lamp, "because a wall display that silently freezes is worse than one that is obviously broken" [3].
- **9 August.** One scorecard per packer, because the table put five numbers on every row and "a passer-by had to parse all of them to find the one they came for" [14]. That evening I asked for a light board. The commit from Claude Code, the AI coding tool I built with, retracted its own earlier comment, "a light board on a wall TV is glare", as "my inference about a room I have never seen, from someone who has" [15]. It is the plainest case of a rule I kept: inference is not measurement.
- **17 to 20 August.** Six looks and five colourways went in as auditions. "Console was on the wall when the call came", and the rest came out, 1,118 lines from one file [16].
- **20 August.** A generative wall: cards rotating through five slots, each on its own clock, in a look called Pit Wall [17]. The racing metaphor went too far, and that night I asked: "what is a LAP? it's an order. we have never used the word lap." Every racing word came off the glass [18].
- **21 August.** After that morning's "1 of 1" verdict, the brief that followed set the method: "MOCK THE REAL OUTPUT first" [13]. I picked a dark umber ground called Asphalt, and the wall's design document was rewritten from the built wall [19].
- **24 August.** A census found 20 of the wall's 26 cards were only a word and a number, so the first cards got graphical forms. The same day a card titled "AGAINST THE BOOK", "our own codename leaked onto the glass", became "TODAY · LAST 90 DAYS" [20].
- **2 September.** A rebuild called Main TV, one composed picture instead of a grid of cards, started on a branch. I paused it; the handoff records it as "Paused by the owner, not abandoned" [5].

Taste set the look; measurement set the content. A carrier-mix card died because 90.3% of a week's labels were one service, and an inventory-motion card because 78% of tracked SKUs (stock-keeping units) read out of stock. The day-rank card existed because only 6 of 63 days came within 20% of the record, so a gap would sit dead most days while a rank climbed all afternoon. Even the typeface was measured: Libre Franklin's digit widths differ ~28%, so every number that ticked in place used Archivo [21].

## Decisions

### Show today, even when it leaves the wall blank

On 10 August I chose today only, with its cost written down: "the board is empty most evenings and every weekend… That is the honest state of the day it names." [23] The day before, I had tried the alternatives. A 30-day board moved 2-4% a day, so a live pack was "invisible against a total of 6,729"; a board that switched modes on output followed the same evening [22]. Today-only's cost was measured too: over 14 days not one pack landed on a Saturday or Sunday, and 90% of a weekday fell between 07:00 and 16:00 [22]. On 21 August I reversed a later rule, that an idle band shows nothing, for the live band alone: "an empty band is a defect" [24].

### Rank on units, and compare a person only to their own history

On 11 August I moved the ranking from orders to units, because "ranking on orders quietly rewarded whoever drew the small ones" [25]. The wall still ordered people by position, so I limited what it said about them. Green has "exactly one meaning: a named person above their OWN 30-day pace". The leader was never drawn bigger. There were no columns ranking one person against another, because "a person compares only to their own history" [26]. When a roster outgrew its card, the same people sat behind "+13 more" every showing, so lists were made to page through everyone [27].

### The server decides; a phone steers

The first wall picked its own board. On 10 August the desired state became a row per display that a phone writes and the screen rereads on every reconnect, and pins carried an expiry the server enforced, so "a slide nobody remembers setting cannot outlive the meeting" [28]. Separately, the TV had "one power button and no remote", so the small computer that drives it learned to reach the TV's own settings over the network [29]. By 24 August every one of the 32 entries in the wall's card registry could be switched on and off a screen without a deploy [30].

## What broke

### "Reconnecting" for an hour

At 07:09 on 12 August the wall showed an amber dot over numbers from some earlier minute, and nothing was happening. Only `onclose` scheduled a reconnect, and the 150-second stale watchdog only relabelled the screen. A socket that dies without closing stays open forever. The fix made the watchdog act: detach the dead socket's handlers first, close it, redial, and only for a socket still marked open, so a server that was really down kept its backoff instead of a hammer [31].

### Two numbers for one day

On 21 August the wall carried "shipped today 2238" and "shipped so far today 2239" side by side. Seven registry entries computed the day on their own timers, 1m to 15m, from two definitions: an hourly rollup and the orders table. The difference was one order the rollup had not absorbed. The fix made the orders table the definition and computed the day's figures once per compose [32]. Earlier, a hand-written count had put 2,660 orders in the pick queue on the wall over a real queue of 218; the queue was then taken from the pick queue's own code [33].

## What it measured

| What | Measured |
|---|---|
| commits to the home dashboard page by the handoff | 112 [8] |
| wall design rounds merged to main | fourteen, plus one paused branch [4] |
| the 30-day pack total a live pack disappeared into | 6,729 [22] |
| wall open-work query vs the dashboard-shaped one | 6,984 vs 353,216 buffers, ~110 vs 635 ms [28] |
| picks on the wall, matching the picker rows | 1,542 across nine hours [33] |
| pick queue shown vs real | 2,660 vs 218 [33] |
| "shipped today" on two cards at once | 2,238 vs 2,239 [32] |
| the wall's cold start after a deploy | 18.5 s to 5.8 s [34] |
| cards with no graphical mark before forms | 20 of 26 [20] |

## What I'd change

- Mock the real output on the real TV from the first round. On 21 August I moved to judging rendered pixels, after rounds argued in commit messages.
- Give "today" one definition before the first card, not after two cards disagreed by one order.
- Measure the wall's effect. The repo records what the wall showed, not whether it changed how the floor packed.

The rule that a person compares only to their own history also shaped the people metrics behind the reports: [chapter 12](../reporting-and-people/).

## Sources

1. My own account, recorded 2026-12-02 — not a measurement. ShippingEasy could not track users; pickers and packers loved seeing their own data.
2. `worker-dashboard-go` (the Go alpha) 440a2be, c33ebac — kiosk podium leaderboard on the floor TV, sized for all 11 workers, 2026-01-08
3. `anchorflow` b9a722df6 — the `/kiosk` packer board with its own liveness lamp, 2026-08-07
4. `anchorflow` main history, b9a722df6 to 71b00e1df — fourteen design rounds of the wall merged to main, 2026-08-07 to 2026-08-24, counted 2026-12-02 from commit history
5. `anchorflow` docs/HANDOFF.md:106@4460c5f9e — the Main TV rebuild on an unmerged branch as one composed picture, "Paused by the owner, not abandoned"; the fifteenth round, with branch commits dated 2026-09-02 to 2026-09-09
6. `anchorflow` 1d2ba4325, 8be413474, cbaf076b6, faf54e90c — three looks for a hidden live ops view, 2026-04-24 23:42 to 2026-04-25 00:45; removed: "User rejected three visual swings (radar, pipeline, generic)", 2026-04-25
7. `anchorflow` 21c333f28, 74c028a7c, 9f673ea72 — tile drag and wallboard TV mode (2026-06-04), the view-mode control removed (2026-06-05), static KPI grid with edit-layout dropped (2026-06-30)
8. `anchorflow` main history — 112 commits to web/app/dashboard/page.tsx up to 4460c5f9e, measured 2026-12-02 by `git log --follow`
9. `anchorflow` f787add75, 7d0fbce32 — dashboard as launchpad with 4 action cards (2026-04-02); dense command center, all 6 sections (2026-04-03)
10. `anchorflow` 1e08edb5a, 052e77e7c — command center from a single open-orders pass, canaried to admins 2026-08-04, released to everyone 2026-08-05
11. `anchorflow` web/app/dashboard/page.tsx:2-3@4460c5f9e — two objects (stores table and shipped trend); "No named people anywhere"
12. `anchorflow` PRODUCT.md:46-50@4460c5f9e — the kiosk wall's operating environment: 1920×1080 canvas, no input device, read at ten feet
13. `anchorflow` a5f641e48 docs/wall-revamp-brief.md:3,9,13 — the owner's "1 of 1" verdict, "MOCK THE REAL OUTPUT first", the bright room, 2026-08-21
14. `anchorflow` 5de6e6cd3 — the packer board rebuilt as scorecards; the table it replaced put five numbers on every row, 2026-08-09
15. `anchorflow` 416c50e57 — light palette for the wall board, 2026-08-09
16. `anchorflow` ea9a676e6 — six looks and five colourways auditioned 2026-08-17 to 08-19; one material, console; 1,118 lines out, 2026-08-20
17. `anchorflow` b13328365, 08566f974 — the generative wall scoped; five slots, five clocks, Pit Wall world, 2026-08-20
18. `anchorflow` ab199db7c docs/wall-next-level.md:9, 9598967f5 — "we have never used the word lap"; racing vocabulary purged, 2026-08-20
19. `anchorflow` 8ff76f672 — asphalt chosen, the wall's DESIGN.md rewritten from the built wall, 2026-08-21
20. `anchorflow` fda900265, 71b00e1df — 20 of the wall's 26 cards carry no graphical mark (measured 2026-08-24); "AGAINST THE BOOK" renamed, 2026-08-24
21. `anchorflow` web/components/kiosk/DESIGN.md:161-165,355-356,363-366@4460c5f9e — Libre Franklin digit widths differ ~28%; 6 of 63 days within 20% of the record; 90.3% of a week's labels one service; 78% of tracked SKUs out of stock
22. `anchorflow` 54f839c85, 0d8d721e7 — 30-day window, then a two-mode board (2026-08-09); the window moves 2-4% a day against 6,729 packs; no pack on a weekend in 14 days, 90% of a weekday 07:00-16:00, measured on production
23. `anchorflow` 5de2774ea — daily-only board, 2026-08-10
24. `anchorflow` 9004ef754 — "the wire is never empty"; "2026-08-21: an empty band is a defect", committed 2026-08-22
25. `anchorflow` acd6f9146 — ranking moves from orders to units, 2026-08-11
26. `anchorflow` web/components/kiosk/DESIGN.md:94-95,261,395-396@4460c5f9e — own-pace green for a person above their own 30-day pace, the leader never bigger, "a person compares only to their own history"
27. `anchorflow` 563932990 — rosters page through themselves, "+13 more" (owner, 2026-08-24)
28. `anchorflow` 40b94078f — desired state per display, server-enforced pin expiry; open-work query 6,984 buffers / ~110ms vs 353,216 / 635ms on production, 2026-08-10
29. `anchorflow` 54d08f700 — the TV has one power button and no remote, 2026-08-11
30. `anchorflow` 64d156c24 — the wall's 32 cards on and off a screen without a deploy, 2026-08-24
31. `anchorflow` c8f95fe2e — the wall said reconnecting for an hour; photographed 07:09 on 2026-08-12; 150s stale watchdog
32. `anchorflow` b9b02d106 — "shipped today 2238" vs "shipped so far today 2239" (2,238 vs 2,239); seven registry entries on TTLs 1m to 15m, measured on production 2026-08-21
33. `anchorflow` 459af7c61 — picking on the wall: 1,542 picks across nine hours, matching the picker rows; the wall once said 2,660 queued over a real queue of 218, 2026-08-17
34. `anchorflow` f19e8c2ab — wall cold start 18.5s serial, measured against production; 5.8s after, 2026-08-24

Source is private; available on request.
