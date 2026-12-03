---
title: Running it: deploys, backups and the handoff
part: Running it, and how I built it
summary: There was no staging environment. The net I built to rescue skipped deploys caused two incidents of its own, and two of the three backup tiers were found broken.
figure-tables: The database's size on disk by table, partitions of one table added together: three tables held most of it.
figure: The one path a commit took to production, the nets added around it and what two of them broke, and the three backup tiers in the order I would restore from them.
---
::brief

- **Problem.** AnchorFlow ran on Railway, its hosting platform, with no staging environment. Every commit to main that passed CI went straight to the system the floor (the warehouse team) was working in: 693 pushes in August [1].
- **What I built.** Gates in place of staging [9], a single deploy path [10], nets to rescue skipped deploys [24][25], three backup tiers, and a handoff, my notes for whoever ran AnchorFlow next, that filed every open gap as an issue [9].
- **Key decision.** One way to deploy: I removed CI's deploy job and kept Railway's [10]. The cost was that Railway's skip logic became the failure surface; on 31 July four merges landed and none deployed [11].
- **Result.** The nets caused two incidents of their own: production served nothing for 3 minutes on 1 September [26], and served a 25 August build of the warehouse UI for 14 minutes on 4 September [29].

On 1 September production served nothing for three minutes. The audit log, which normally took 23–49 rows a minute, had none at all for 14:45, 14:46 and 14:47 UTC [26]. The cause was a net I had built myself, to rescue deploys that Railway had skipped.

AnchorFlow ran on Railway with no staging environment. Every commit to main that passed CI went straight to the system the floor was working in, and in August 2026 there were 693 pushes to main [1]. Hosting usually cost about $50–70 a month, by my account [2]. The nets caused one more incident three days later, and two of the three backup tiers were found broken; none was ever restore-drilled on a schedule. This chapter covers those nets, the move to Postgres 18, the backups, the audit I ran before leaving, and the handoff.

## Milestones

::timeline

| Date | Milestone |
|---|---|
| 2026-04-20 | 932 requests cut off as HTTP 499s by deploys [4] |
| 2026-05-08 | Migrations move to a pre-deploy step; nightly offsite dump added [5] |
| 2026-05-12 | CI's own deploy job removed; Railway's deploy kept [10] |
| 2026-08-03 | Deploy reconciler added after three days on a stale commit [25] |
| 2026-08-31 | Postgres 18 cutover; offsite dumps found to restore an unusable database [16][19] |
| 2026-09-01 | Three-minute outage; read-only audit of the operational surface [26][30] |
| 2026-09-04 | Deploy verifier rolls the warehouse UI back to a 25 August build [29] |
| 2026-09-09 | Handoff written; volume backup schedules recreated [9] |

## Before: nothing to run

ShippingEasy, the shipping software the company ran on before AnchorFlow, was a hosted product, so there was nothing to deploy and nothing to back up. The alpha I built beside it, a small app on ShippingEasy's API from December 2025, already ran on Railway, and AnchorFlow stayed on the same platform [2]. In June I planned a move to other vendors; it got as far as a map of environment variables, and I deleted that map in August as a move that "never happened" [3].

By my account, building in production with constant pushes was rough at the start, and it became fine once I learned to roll out changes while people worked [2]. The repo records what that learning cost.

## Learning to deploy mid-shift

On 20 April, 932 requests ended as HTTP 499s, cut off mid-flight. Railway's default shutdown grace of about 10 seconds was killing in-flight work during each deploy, so I raised the drain window to 300 seconds [4]. On 8 May migrations moved out of boot into a pre-deploy step: a failed migration now failed the deploy instead of crash-looping the running app [5]. On 6 August I cut the overlap between the old and new replica from 60 seconds to 10, because the print agents (the processes that sent labels to the printers) stayed attached to the old replica for the whole overlap. Every second of it was a second in which a fresh label had no printer [6].

::figure

The figure shows where it ended: one path to production, the nets around it and what two of them broke, and the backup tiers in recovery order.

## Decisions

### Gates instead of a staging environment

On 29 January CI gained a staging deploy job with "Placeholder deployment commands" [7]. No staging environment ever existed: "There is no staging floor — production is the only floor." [8] Production sat behind gates instead: green CI, Railway's "Wait for CI", and a `BEGIN … ROLLBACK` dry run before any data fix [9]. The cost showed in August: 693 pushes to main, each a CI fan-out of about 24 jobs, $237 in Actions minutes [1]. [Chapter 16](../how-i-built-it/) tells how the rules for commits changed in response.

### One way to deploy

Until 12 May there were two deploy paths. A CI job uploaded the runner's working directory and landed 5–10 minutes after Railway's own GitHub deploy, replacing it [10]. I removed the CI job and kept Railway's. The cost was that Railway's skip logic became the failure surface. The backend's config file opens with four ways it skipped deploys; on 31 July, four merges landed on main, none deployed, and production sat an hour behind while every PR read merged [11].

### One backend replica

On 10 May I scaled the backend to two replicas after 3 consecutive 502s on the health check during a rolling cutover [12]. The next morning a packer shipped a 31-label batch, and the summary came back empty for every order although all 31 labels printed. The working hypothesis in the revert: the batch state lived in memory on one replica, and the summary request landed on the other [13]. I reverted that morning. The handoff says the backend "must stay at one" [9].

### The migration runner keeps its own clock

After an outage on 8 May [14], migration 200 set a database-wide 30-second statement timeout, and the migration runner inherited it [15]. golang-migrate marks a version dirty before it runs a file, so "one 31-second backfill bricks every later deploy" until someone forces the version by hand. On 1 September the runner began passing a 15-minute statement timeout as a startup option, which outranks the database setting [15].

## The Postgres 18 cutover

On 31 August I moved production from Postgres 17 to 18 by dump and restore into a new service; [chapter 1](../from-a-dashboard-to-a-system/) tells the cutover itself. Beforehand I rebuilt the offsite backup image, whose Postgres 17 client would have refused the new server on its first night [16].

What I missed: the new service had no volume-backup schedule. The schedule did not follow the recreated service, and I found it in the handoff check on 9 September [9].

## Backups: three tiers, two of them found broken

- **Offsite dump.** The nightly job was added on 8 May [5], but its first real run was 25 August: it uploaded 2.9 GB, then crashed computing the retention cutoff [17]. From 29 August backups were dead. The bucket was versioned, so deletes freed nothing: the script counted about 7.08 GB while the bucket held 10.01 GB against a 10 GB cap [18].
- **Offsite dump, on restore.** On 31 August I found that every dump restored a database that couldn't be used: 705 GRANTs and 4 default-privilege rules dropped, and none of the 6 database-level settings carried [19]. On 2 September a verified dump of 1,813,513,107 bytes died uploading a 2.8 KB file, leaving 40 hours with no verified offsite copy, "found by looking rather than by reading the alert" [20]. The next day the real cause surfaced: the storage cap refusal arrives as a closed connection, which "reads as a network blip, and was fixed as one" [21].
- **Point-in-time recovery.** Enabled on 25 August. Until 31 August the runbooks said there was no such tier [22].
- **Volume backups.** Lost at the cutover; daily (6-day) and weekly (27-day) schedules recreated on 9 September [9].

The recovery order at handoff was a PITR (point-in-time recovery, restoring the database as it stood at a chosen moment) fork into a new service, then a volume backup, then the offsite dump [9]. I never drilled a restore on a schedule. The disaster-recovery doc's monthly restore-test table still holds its template row, and the recoverable PITR window was never measured [23].

::figure tables

What the backups had to carry was mostly history. At the final dump, on 8 October, the database held 11.44 GB of tables and indexes: the audit log alone was 4.45 GB, the carrier tracking scans 2.71 GB and the stored label files 1.25 GB [33].

## What broke: the safety nets

The first net, on 22 May, had CI post its own success statuses to break a Railway cancel-loop that had buried main deploys for 16 hours [24]. The second was a deploy reconciler on 3 August, after production sat on a stale commit for three days "with every PR showing merged and every check green" [25].

**The three-minute outage, 1 September.** Symptom: the audit log had zero rows for 14:45, 14:46 and 14:47 UTC, against a baseline of 23–49 rows a minute, "the only mid-workday hole in twelve weekdays" [26]. Diagnosis: a code path I added to the reconciler on 30 August to break a CI-gate deadlock force-deployed over a deploy already in flight, so Railway built a byte-identical image and cut over twice. Fix: the reconciler stood down on anything waiting, and the stale-deploy check moved to a verifier on a 10-minute schedule that refused to deploy over anything in flight [26]. It shipped observe-only [27], and went live after eight scheduled runs each stood down for the right reason [28].

**The watchdog that moved production backwards, 4 September.** Symptom: the warehouse UI served a 25 August build for 14 minutes [29]. Diagnosis: the verifier took the first row of a GitHub run listing as the newest green commit, and the listing has no promised order; five consecutive calls returned the newest run four times and a run from 25 August once. Five backend redeploys of the old commit failed only because the pre-deploy migration refused an older schema, "luck, not a designed guard"; six frontend redeploys of it were made, and one of them went live. Fix: sort the list, and refuse any target that is an ancestor of what is live. Replaying the incident's inputs, the same listing then selected the newer commit [29].

## The audit and the handoff

On 1 September I ran a read-only audit of the operational surface: findings first, then each accepted fix as its own commit. The fixes went live on 2 September as 25 commits [30]. Its first finding was that Sentry, the service that collected the app's errors, had gone dark on 20 August with no alert saying so [30]; [chapter 11](../what-ran-without-a-human/) tells that story. Boot was fatal without Redis, the in-memory store that held the job queues and locks, and the backend's restart policy gave up after three tries; from then on it restarted always [31].

On 9 September I filed every open gap as an issue, deleted twelve dead Actions secrets, and wrote down one deadline: on 1 December Railway would stop honouring the config file that carries the backup schedule, and "a silently unscheduled backup is the worst failure this system has" [9]. The CI runbook's on-call section still reads "Currently: nobody. Solo dev." [32]

## What it measured

| What | Measured |
|---|---|
| HTTP 499s from deploy kills, 20 April | 932 [4] |
| main deploys buried by a cancel-loop, 22 May | 16 h [24] |
| production served nothing, 1 September | 3 min [26] |
| old UI served by the watchdog, 4 September | 14 min [29] |
| offsite dump on 9 September | 1,841,851,622 bytes [9] |

## What I'd change

- Drill a restore from each tier on a schedule and time it. Backups that failed once are only proven as far as the failures I found.
- Give every net a direction check from its first commit. The verifier shipped observe-only and still moved production backwards.
- Watch the watchers from outside. An outage check that reads the audit log cannot fire when the process itself is dead [30].

How one person built and ran all of this is the last chapter: [chapter 16](../how-i-built-it/).

## Sources

1. `anchorflow` b461ace80 — August 2026: 693 pushes to main, each a ~24-job CI fan-out, $237 in Actions minutes; rule 5 becomes one concern per commit, pushes are checkpoints, 2026-09-01
2. My own account, recorded 2026-12-02 — not a measurement. Railway usually about $50–70 a month; the alpha already ran on Railway; building in production with constant pushes was rough at first and fine once I learned to roll out mid-shift; my last day was 2026-09-08.
3. `anchorflow` 1c03f1c71, 7afd1ced6 — env-var migration map for leaving Railway (2026-06-22), deleted as a move that "never happened" (2026-08-13)
4. `anchorflow` db76665ab — Railway's ~10s SIGTERM grace was the "root cause of the 932 499s on 2026-04-20"; drainingSeconds raised to 300, 2026-04-21
5. `anchorflow` 19a788696 — migrations as a pre-deploy command, so a failed migration fails the deploy instead of crash-looping the app; offsite pg_dump cron added, 2026-05-08
6. `anchorflow` 38eef35f0 and railway.toml:67-77@4460c5f9e — cutover overlap 60s to 10s; "every second of overlap is a second in which fresh labels have no printer", 2026-08-06
7. `anchorflow` cd9b7cc74 — first CI with staging and production deploy jobs, "Placeholder deployment commands", 2026-01-29
8. `anchorflow` PRODUCT.md:54@4460c5f9e — "There is no staging floor — production is the only floor."
9. `anchorflow` docs/HANDOFF.md@4460c5f9e, measured 2026-09-09 — line 16: one backend replica, "must stay at one"; 38: offsite dump of 1,841,851,622 bytes; 39: volume schedules daily (6-day) and weekly (27-day) created 2026-09-09, none since the cutover; 41: recovery order; 42: the 2026-12-01 deadline; 54: twelve dead Actions secrets deleted; 75: `BEGIN … ROLLBACK` dry run before a data fix; 85: open items filed as issues
10. `anchorflow` 382ac4996 — CI's own deploy job removed; it was "a second deploy path that landed 5-10min after Railway's GitHub deploy", 2026-05-12
11. `anchorflow` railway.toml:1-49@4460c5f9e — four deploy-skip failure modes; 2026-07-31: "Four merges landed on main and none of them deployed; prod sat an hour behind"
12. `anchorflow` 6bef20c67 — backend 1 to 2 replicas after "3 consecutive 502s on /health during the rolling cutover", 2026-05-10
13. `anchorflow` ceffe5371 — reverted to 1 replica: a 31-label batch summary came back empty for every order, 2026-05-11
14. `anchorflow` internal/database/migrations/200_database_hardening.up.sql:3@4460c5f9e — database guardrails written after the "2026-05-08 outage"
15. `anchorflow` 6a3cf49c1 — the runner inherited migration 200's statement_timeout=30s; "one 31-second backfill bricks every later deploy"; it now passes statement_timeout=15min as a startup option, 2026-09-01
16. `anchorflow` 643669d50 — the backup image's Postgres 17 client aborts against 18.6, fixed before the cutover, 2026-08-31
17. `anchorflow` a7d388346 — offsite dump's first real run, 2026-08-25: 2.9 GB uploaded, then a crash computing the retention cutoff
18. `anchorflow` 325deb239 — "Backups had been dead since 8/29"; 7,080,774,311 B counted while B2 held 10,010,045,364 B against a 10 GB cap, 2026-08-31
19. `anchorflow` 3ce792a02 — the offsite dump "restores a database that can't be used": 705 GRANTs and 4 ALTER DEFAULT PRIVILEGES dropped, 6 database-level settings not carried, 2026-08-31
20. `anchorflow` 5c1713774 — a verified 1,813,513,107-byte dump lost to a failed 2.8 KB upload; "40 hours with no verified offsite copy", 2026-09-02
21. `anchorflow` c9d78871a — B2's cap refusal arrives as a closed connection, "which reads as a network blip, and was fixed as one", 2026-09-03
22. `anchorflow` 5796b4e6e — PITR on since 2026-08-25; "the runbooks said it wasn't", 2026-08-31
23. `anchorflow` docs/DISASTER_RECOVERY.md:51 and :580-584@4460c5f9e — the PITR window "has not been measured"; the monthly restore-test results table holds only its template row
24. `anchorflow` 7a05d8f00 — CI posts its own success statuses; a Railway cancel-loop "buried main deploys for 16h", 2026-05-22
25. `anchorflow` c382f8904 — deploy reconciler; prod "sat on 2a8ca2a1 for three days with every PR showing merged and every check green", 2026-08-03
26. `anchorflow` d83126090 — "Prod served nothing for three minutes": zero audit_log rows at 14:45, 14:46 and 14:47 UTC against a 23-49/min baseline; net moved to a 10-minute verifier, 2026-09-01
27. `anchorflow` 03fc47c9c — the scheduled deploy verifier starts observe-only, 2026-09-01
28. `anchorflow` 8ecceaaa2 — "Eight scheduled runs … each stood down for the right reason"; dry run off, 2026-09-01
29. `anchorflow` 139c4cf0a — the verifier drew a 2026-08-25 run once in five calls; five backend deploys failed, six frontend deploys made, one serving an old build for 14 minutes; ancestor targets refused, 2026-09-04
30. `anchorflow` docs/audits/2026-09-01-ops-surface-audit.md@4460c5f9e — read-only audit of the operational surface, 2026-09-01; Phase 2 live 2026-09-02 as 25 commits; Sentry dark since 2026-08-20, 6,213 of 6,220 events in 14d from one printer loop, quota suspected; the audit-log outage check cannot fire if the process is dead
31. `anchorflow` dd33eb53a — backend restart policy ALWAYS instead of three retries; boot is fatal when Redis is unreachable, 2026-09-01
32. `anchorflow` docs/runbooks/cicd-and-deploy.md:116@4460c5f9e — "Currently: nobody. Solo dev."
33. `anchorflow` final production database, aggregate export of table sizes — 11.44 GB of tables and indexes; `audit_log` 4.45 GB, `tracking_events` 2.71 GB, `order_labels` 1.25 GB; final dump 2026-10-08, measured 2026-12-02

Source is private; available on request.
