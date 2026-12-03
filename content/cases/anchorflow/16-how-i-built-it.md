---
title: How I built it
part: Running it, and how I built it
summary: Built with Claude Code as my pair programmer. Go tests went from 85 to 5,026, with commits on 175 of 225 days while I co-managed the floor.
figure: The loop every change went around, from my plan to a measurement on production, with the first rule in the middle.
---
::brief

- **Problem.** With no engineering team, I had to build a system for a warehouse that was working at the same time, while co-managing it [1]. By my account, the AI model I paired with loved to assume and make things up [1].
- **What I built.** A loop every change went around, from my plan through review and tests to a measurement on production, and working rules in the root `CLAUDE.md` that grew out of what went wrong [3].
- **Key decision.** Shipping to production while the floor (the warehouse team) was working: `main` deployed itself [3]. By my account the start was rough, and fine once I learned to roll out mid-shift [1].
- **Result.** Commits on 175 of the 225 days from the first commit (27 January) to my last day at the company (8 September), in 1,651 distinct clock-hours [2]; Go test functions went from 85 to 5,026 [23].

At 08:18 on 17 March, the day before the warehouse went live on AnchorFlow, a "comprehensive codebase audit" of 33 fixes went to production in one commit. I reverted it at 08:32 and reapplied it at 08:40 [22]. If one of those fixes was wrong, I could only take back all 33.

I built AnchorFlow with Claude Code as my pair programmer throughout, from the first commit on 27 January 2026 to my last day on 8 September. The plan was mine. The code came out of sessions I ran, reviewed and shipped into a warehouse that was working at the same time, and I was co-managing that warehouse while I did it [1]. Counted from git, main has commits on 175 of the 225 days from the first commit to my last day, in 1,651 distinct clock-hours [2].

The result I care most about in this chapter is a sentence, not a number. The first rule in the project's rules file reads "Do NOT present INFERENCE as MEASUREMENT" [3]. Every number in this case study was held to it.

## Milestones

::timeline

| Date | Milestone |
|---|---|
| 2026-01-27 | First commit, carrying the migration plan [4] |
| 2026-03-17 | 33-fix audit shipped, reverted and reapplied the day before go-live (18 March) [22] |
| 2026-05-02 | One rules file becomes 11, beside the code they govern [9] |
| 2026-06-10 | A former colleague returns; review gate on `main` [10] |
| 2026-07-15 | "Inference is not measurement" becomes rule #1 [12] |
| 2026-09-01 | 247 commits from 20 Claude Code sessions [14] |
| 2026-09-09 | Handoff written, everything in it measured that day [7] |
| 2026-09-15 | Last day the floor labelled orders on AnchorFlow [24] |

## Before: one alpha and a friend's advice

Before AnchorFlow I had built one thing: the alpha, a small Python app that read the API of ShippingEasy, the shipping software the company ran on. On a developer friend's advice I rewrote it in Go in about two days [1]; [chapter 1](../from-a-dashboard-to-a-system/) tells that part.

The plan for AnchorFlow was entirely mine, and I started it before management formally asked me to build anything, by my account [1]. The first commit carried the plan alongside the code: a migration plan listing the problems I wanted gone [4]. There was no engineering team. For most of the project it was me, the model and the floor.

## The loop

::figure

Every change went around the same loop. I wrote the plan: what the floor needed and what done would look like. A Claude Code session did the work against that plan. Review read the diff before it merged, and the commit subjects record what they caught: "two ways the drill-through lied, both found in review", "review round — actors get names, truncation stops eating rows" [5]. Then the gate: build, tests and the integration suite. A skill called `verify` described itself as "The done-gate — run before claiming any arc or unit done" [6]. After that, `main` deployed itself to production [3], onto the screens people were picking and packing from. The last step was to measure what the change did, on production, before I believed it.

The working rules sat in the root `CLAUDE.md`, the file Claude Code reads at the start of every session. The handoff, the notes, open issues and deadlines I left on 9 September for whoever ran AnchorFlow next, names the ones that apply whether or not the next developer uses Claude Code: "one concern per commit, DRY-RUN destructive SQL, fail loud at boundaries, verify before claiming" [7].

- **One concern per commit**, so any one change can be reverted alone [3].
- **Dry-run destructive SQL**: every `INSERT`, `UPDATE`, `DELETE`, schema change or partition drop gets a `BEGIN; … ROLLBACK;` or `EXPLAIN` pass first [3].
- **Fail loud at boundaries**: no silent `return nil`; a fallback is allowed only when it is named in the code [3].
- **Verify before claiming**: look it up before asserting that a function exists or a flag is set [3].

## How the method changed

The rules were not there on day one. The first `CLAUDE.md` was a project overview, a stack list, a status table and some commands [8]. The rules grew out of what went wrong.

- **2 May.** One rules file became 11, each sitting beside the code it governed: the migrations folder got its own rules, the repository layer its own, and so on [9].
- **10 June.** A former colleague who had left about a year earlier came back, learned the system and worked under me. I reviewed and merged their pull requests [1]. The repo records the switch: a two-developer onboarding pass, and a review gate on `main` [10]. Their 25 commits landed between 2026-06-10 and 2026-07-15 [11].
- **15 July.** "Inference is not measurement" became rule #1, and the old first rule moved to #2 [12]. It went to the top because, in my experience, the model loves to assume and make stuff up: it fills a gap with something that sounds right [1]. The rule makes every claim say where it came from: what was run, what was read, and what is a guess [3].
- **1 September.** The busiest day in the history: 247 commits from 20 distinct Claude Code sessions [14]. They ran in parallel, with review agents and subagent workflows checking the work, by my account [1].

## Decisions

### Ship to production while the floor worked

`main` deployed straight to production, and production was the warehouse [3]. The repo records the alternative I tried: on 2 May a rule said "No deploys during production hours (8am–8pm Eastern, Mon–Sat) — kills batches in flight, blanks labels", enforced by a hook. I removed it on 13 May [15]. The commit doesn't say why. By my account the start was rough and became fine once I learned to roll changes out in the middle of a shift [1]; [chapter 15](../running-it/) tells what that learning cost. The code learned too. One of the 1 September fixes reads "the boot reclaim waits for the previous replica to drain", so a deploy stopped grabbing work the old process was still finishing [16].

### Pushes are checkpoints, not every commit

Rule 5 used to say "one concern per deploy". On 1 September I moved it down a level: a commit is one concern, and a push is a batch released at a checkpoint. The commit cited August's 693 pushes to main [17]; [chapter 15](../running-it/) counts what they cost. The same evening the sub-minute CI jobs were folded into one `Gate` job [18].

### Delete what nothing uses, and say how you know

Counted from commit subjects and bodies, I built and later removed 31 features (about 30, depending on how they are grouped) [19]. By August each removal carried a count in its commit body. Saved views went with "zero clients, zero rows". The Inngest job layer, a hosted job platform I tried and later removed, "carried exactly one job in prod". And I found I had built three picking engines and deleted the dead one, a duplicate literally named "waves" that no screen called [19].

The paperwork went the same way. On 4 August one commit deleted 89,635 lines: "170 markdown files describing work that shipped months ago" [20]. On 27 August 18 commits stripped narrative comments out of the Go code, package by package [21].

## What broke

**The audit the day before go-live.** The 33-fix audit that opens this chapter was reverted and reapplied within the same morning [22]. The record doesn't say which fix broke what. Thirty-three fixes in one commit could only come out together; rule 5 now asks for one concern per commit, so any one can be reverted alone [3].

**The tests that never ran.** On 27 July I found the testcontainer suite, the tests that ran against a real database in a container, "has never run once" in CI: an unset variable made every test skip, and a skip reports green. On 7 August I wired it in to hold the backend deploy, and found the rest: 34 integration call sites across 14 files in the services package "that executed nowhere", covering batch finalize, pack-station resume and receiving. They passed, "337s locally on first measure", and they too gated the deploy, because "a suite that cannot hold a deploy is decorative" [13].

## What it measured

| What | Measured |
|---|---|
| days with a commit, first commit to my last day | 175 of 225 [2] |
| distinct clock-hours with a commit | 1,651 [2] |
| Go test functions, end of January to the handoff | 85 → 5,026 [23] |
| commits on 1 September, from 20 Claude Code sessions | 247 [14] |
| features built and later removed | 31 [19] |
| lines deleted in one docs purge | 89,635 [20] |
| pushes to `main` in August | 693 [17] |

## What I'd change

- Write rule #1 down on day one. It arrived on 15 July [12], after the model had already handed me confident guesses that I had to catch myself [1].
- Make the integration suite gate the deploy from the first week, instead of finding out in July that it had never run [13].

## From paper to everything tracked

What I am proudest of is the whole of it: going from paper to fully digital, from nothing tracked to everything tracked, and, when someone asked a question, being able to have an answer for it [1]. The handoff I left says it in its third line: "Everything below was measured on that date; where something could not be measured it says so" [7].

My last day was 8 September 2026. I wrote the handoff the next morning, 9 September [7]. The floor labelled its orders on AnchorFlow until 15 September [24].

## Sources

1. My own account, recorded 2026-12-02 — not a measurement. Claude Code used throughout; the plan was mine; Python to Go on a developer friend's advice; co-managing the floor; the model "loves to assume and make stuff up"; rough at the start, fine once I learned to roll out mid-shift; a former colleague who had left about a year earlier, whose pull requests I reviewed and merged; what I am proudest of.
2. `anchorflow` main history — commits on 175 of the 225 days from 2026-01-27 to 2026-09-08, in 1,651 distinct clock-hours (author time), measured 2026-12-02 by `git log`
3. `anchorflow` CLAUDE.md@4460c5f9e — "main auto-deploys to production" (line 7); rule 1 "Do NOT present INFERENCE as MEASUREMENT" (13); rule 4 verify before claiming (21); rule 5 one concern per commit, "so any one can be reverted alone" (27); rule 6 DRY-RUN before destructive SQL (30); rule 7 fail loud at boundaries (34)
4. `anchorflow` e0ca18220 MIGRATION_PLAN.md — first commit, "Labels must print BEFORE picking", 2026-01-27
5. `anchorflow` 71a45b180, 5444c03c3 — fixes found in review, 2026-08-25 and 2026-08-31
6. `anchorflow` .claude/skills/verify/SKILL.md:3@4460c5f9e — "The done-gate — run before claiming any arc or unit done"
7. `anchorflow` docs/HANDOFF.md@4460c5f9e — "Last verified: 2026-09-09" and "Everything below was measured on that date" (line 3); the operating rules (line 9); first written in c83c22c86, 2026-09-09
8. `anchorflow` 28775bcd1 — the first CLAUDE.md, "WMS Project - Claude Code Context", 2026-01-28
9. `anchorflow` 729b39332 — per-directory CLAUDE.md, 1 file to 11, 2026-05-02
10. `anchorflow` 7a088e7d2, 544633058 — review gate on `main` and two-developer onboarding, 2026-06-10
11. `anchorflow` main history — 25 commits by the second contributor, 2026-06-10 to 2026-07-15, measured 2026-12-02 by `git log`
12. `anchorflow` 58ab5382c — "Inference is not measurement" added as rule #1, 2026-07-15
13. `anchorflow` f83a4898a, 661e05d8c — the integration suite "has never run once" (2026-07-27); 34 call sites across 14 files, 337s locally, gating the backend deploy (2026-08-07)
14. `anchorflow` main history — 247 commits on 2026-09-01 from 20 distinct Claude Code sessions, measured 2026-12-02 by `git log`
15. `anchorflow` 729b39332, bd62dac3e — the production-hours deploy gate written into the rules 2026-05-02 and removed 2026-05-13
16. `anchorflow` 7d70cd52b — the boot reclaim waits for the previous replica to drain, 2026-09-01
17. `anchorflow` b461ace80 — rule 5 moves from the deploy to the commit; August 2026: 693 pushes to main, $237 in Actions minutes, 2026-09-01
18. `anchorflow` e06abf32b — sub-minute CI jobs collapsed into one Gate job, 2026-09-01
19. `anchorflow` main history — 31 features or platform pieces built and later removed, counted from commit subjects and bodies (about 30, depending on grouping), measured 2026-12-02; examples e6cc3fa7f (2026-08-04), a8ab5e371 and b720c5d4c (2026-08-13)
20. `anchorflow` d8a59a1e7 — 89,635 lines deleted, "170 markdown files describing work that shipped months ago", 2026-08-04
21. `anchorflow` main history — 18 `chore(comments)` commits on 2026-08-27, measured 2026-12-02 by `git log`
22. `anchorflow` 38b7f0086, 673f2fa86, 9f51f7281 — the 33-fix audit shipped 2026-03-17 08:18, reverted at 08:32 and reapplied at 08:40
23. `anchorflow` main history — 85 Go test functions at 40f482401 (end of January, 2026-01-29) and 5,026 at 4460c5f9e (2026-09-09), excluding internal/agentdist, measured 2026-12-02 by `git grep`
24. `anchorflow` final production database, aggregate export of labels per day — last labelled day 2026-09-15, measured 2026-12-02

Source is private; available on request.
