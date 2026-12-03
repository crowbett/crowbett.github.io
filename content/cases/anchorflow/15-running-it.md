---
title: Running it: deploys, backups and the handoff
summary: Production was the only floor. The net I built to rescue skipped deploys caused two incidents of its own, and two backup tiers were found broken before I trusted them.
figure: The one path a commit took to production, the nets added around it and what two of them broke, and the three backup tiers in the order I would restore from them.
---
AnchorFlow ran on Railway with no staging environment. Every commit to main that passed CI went straight to the system the floor was working in, and in August 2026 there were 693 pushes to main [1]. Hosting usually cost about $50–70 a month, by my account [2].

The result I'd put first is not a win. The net I built to rescue skipped deploys caused two incidents of its own, and every backup tier I could test failed once before I trusted it. This chapter covers those nets, the move to Postgres 18, the backups, the audit I ran before leaving, and the handoff.

## Before: nothing to run

ShippingEasy was a hosted product, so there was nothing to deploy and nothing to back up. The alpha I built beside it already ran on Railway, and AnchorFlow stayed on the same platform [2]. In June I planned a move to other vendors; it got as far as a map of environment variables, and I deleted that map in August as a move that "never happened" [3].

By my account, building in production with constant pushes was rough at the start, and it became fine once I learned to roll out changes while people worked [2]. The repo records what that learning cost.

## Learning to deploy mid-shift

On 2026-04-20, 932 requests ended as HTTP 499s, cut off mid-flight. Railway's default shutdown grace of about 10 seconds was killing in-flight work during each deploy, so I raised the drain window to 300 seconds [4]. On 2026-05-08 migrations moved out of boot into a pre-deploy step: a failed migration now failed the deploy instead of crash-looping the running app [5]. On 2026-08-06 I cut the overlap between the old and new replica from 60 seconds to 10, because the print agents stayed attached to the old replica for the whole overlap. Every second of it was a second in which a fresh label had no printer [6].

::figure

The figure shows where it ended: one path to production, the nets around it and what two of them broke, and the backup tiers in recovery order.

## Decisions

### No staging floor

On 2026-01-29 CI gained a staging deploy job with "Placeholder deployment commands" [7]. No staging environment ever existed: "There is no staging floor — production is the only floor." [8] Production sat behind gates instead: green CI, Railway's "Wait for CI", and a `BEGIN … ROLLBACK` dry run before any data fix [9]. The cost showed in August: 693 pushes to main, each a CI fan-out of about 24 jobs, $237 in Actions minutes. The rule changed from one concern per deploy to one concern per commit, with pushes as checkpoints [1].

### One way to deploy

Until 2026-05-12 there were two deploy paths. A CI job uploaded the runner's working directory and landed 5–10 minutes after Railway's own GitHub deploy, replacing it [10]. I removed the CI job and kept Railway's. The cost was that Railway's skip logic became the failure surface. The backend's config file opens with four ways it skipped deploys; on 2026-07-31, four merges landed on main, none deployed, and prod sat an hour behind while every PR read merged [11].

### One backend replica

On 2026-05-10 I scaled the backend to two replicas after 3 consecutive 502s on the health check during a rolling cutover [12]. The next morning a packer shipped a 31-label batch, and the summary came back empty for every order although all 31 labels printed. The working hypothesis in the revert: the batch state lived in memory on one replica, and the summary request landed on the other [13]. I reverted that morning. The handoff says the backend "must stay at one" [9].

### The migration runner keeps its own clock

After an outage on 2026-05-08 [14], migration 200 set a database-wide 30-second statement timeout, and the migration runner inherited it [15]. golang-migrate marks a version dirty before it runs a file, so "one 31-second backfill bricks every later deploy" until someone forces the version by hand. On 2026-09-01 the runner began passing a 15-minute statement timeout as a startup option, which outranks the database setting [15].

## The Postgres 18 cutover

On 2026-08-31 I moved production from Postgres 17 to 18. The plan changed twice that day: one commit said Railway now did in-place major upgrades, and a later one found the control absent on our account. "Documented capability is not available capability." [16] The cutover became a dump and restore into a new service. The rehearsal measured 9 minutes of data movement, against the 45–90 projected [17]; the live cutover held writes for about 33 minutes [18]. Beforehand I rebuilt the offsite backup image, whose Postgres 17 client would have refused the new server on its first night [19].

What I missed: the new service had no volume-backup schedule. The schedule did not follow the recreated service, and I found it in the handoff check on 2026-09-09 [9].

## Backups: three tiers, two of them found broken

- **Offsite dump.** The nightly job was added on 2026-05-08 [5], but its first real run was 2026-08-25: it uploaded 2.9 GB, then crashed computing the retention cutoff [20]. From 29 August backups were dead. The bucket was versioned, so deletes freed nothing: the script counted 7,080,774,311 bytes while the bucket held 10,010,045,364 against a 10 GB cap [21]. On 31 August I found that every dump restored a database that couldn't be used: 705 GRANTs and 4 default-privilege rules dropped, and none of the 6 database-level settings carried [22]. On 2 September a verified dump of 1,813,513,107 bytes died uploading a 2.8 KB file, leaving 40 hours with no verified offsite copy, "found by looking rather than by reading the alert" [23]. The next day the real cause surfaced: the storage cap refusal arrives as a closed connection, which "reads as a network blip, and was fixed as one" [24].
- **Point-in-time recovery.** Enabled on 2026-08-25. Until 31 August the runbooks said there was no such tier [25].
- **Volume backups.** Lost at the cutover; daily (6-day) and weekly (27-day) schedules recreated on 2026-09-09 [9].

The recovery order at handoff was a PITR fork into a new service, then a volume backup, then the offsite dump [9]. I never drilled a restore on a schedule. The disaster-recovery doc's monthly restore-test table still holds its template row, and the recoverable PITR window was never measured [26].

## What broke: the safety nets

The first net, on 2026-05-22, had CI post its own success statuses to break a Railway cancel-loop that had buried main deploys for 16 hours [27]. The second was a deploy reconciler on 2026-08-03, after prod sat on a stale commit for three days "with every PR showing merged and every check green" [28].

**The three-minute outage, 2026-09-01.** Symptom: the audit log had zero rows for 14:45, 14:46 and 14:47 UTC, against a baseline of 23–49 rows a minute, "the only mid-workday hole in twelve weekdays" [29]. Diagnosis: a branch I added on 30 August to break a CI-gate deadlock force-deployed over a deploy already in flight, so Railway built a byte-identical image and cut over twice. Fix: the reconciler stands down on anything waiting, and the stale-deploy check moved to a verifier on a 10-minute schedule that refuses to deploy over anything in flight [29]. It shipped observe-only [30], and went live after eight scheduled runs each stood down for the right reason [31].

**The watchdog that moved prod backwards, 2026-09-04.** Symptom: the warehouse UI served a 2026-08-25 build for 14 minutes [32]. Diagnosis: the verifier took the first row of a GitHub run listing as the newest green commit, and the listing has no promised order; five consecutive calls returned the newest run four times and a run from 25 August once. Five backend redeploys of the old commit failed only because the pre-deploy migration refused an older schema, "luck, not a designed guard"; six frontend redeploys of it were made, and one served the warehouse UI from the 25 August build for 14 minutes. Fix: sort the list, and refuse any target that is an ancestor of what is live. Replaying the incident's inputs, the same listing now selects the newer commit [32].

## The audit and the handoff

On 2026-09-01 I ran a read-only audit of the operational surface: findings first, then each accepted fix as its own commit. The fixes went live on 2026-09-02 as 25 commits [33]. Sentry had received nothing since 2026-08-20; one printer error loop made 6,213 of its last 6,220 events in 14 days, and the audit suspected it had used the quota. I learned it from the audit, not an alert [33]. In 33 worker loops across 30 files a panic was recovered only at the top of the goroutine, so one bad tick stopped that loop until the next deploy while `/health` still returned 200; each now recovers per tick [34]. Boot was fatal without Redis, and the backend's restart policy gave up after three tries; it now restarts always [35].

On 2026-09-09 I filed every open gap as an issue, deleted twelve dead Actions secrets, and wrote down one deadline: on 2026-12-01 Railway would stop honouring the config file that carries the backup schedule, and "a silently unscheduled backup is the worst failure this system has" [9]. The CI runbook's on-call section still reads "Currently: nobody. Solo dev." [36]

## What it measured

| What | Measured |
|---|---|
| HTTP 499s from deploy kills, 2026-04-20 | 932 [4] |
| main deploys buried by a cancel-loop, 2026-05-22 | 16 h [27] |
| production served nothing, 2026-09-01 | 3 min [29] |
| old UI served by the watchdog, 2026-09-04 | 14 min [32] |
| Postgres 18 rehearsal, data movement | 9 min [17] |
| write freeze at the cutover | ~33 min [18] |
| offsite dump on 2026-09-09 | 1,841,851,622 bytes [9] |
| worker loops given per-tick panic recovery | 33 [34] |

## What I'd change

- Drill a restore from each tier on a schedule and time it. Backups that failed once are only proven as far as the failures I found.
- Give every net a direction check from its first commit. The verifier shipped observe-only and still moved prod backwards.
- Watch the watchers from outside. Sentry went dark without an alert, and an outage check that reads the audit log cannot fire when the process itself is dead [33].

The rest is dates: my last day was 2026-09-08; the next morning I wrote the handoff; the floor labelled on AnchorFlow until 2026-09-15 [2][37].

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
16. `anchorflow` ad92dec68, 8b9873935 — "Railway does in-place major upgrades now", then "the in-place upgrade isn't on this account … Documented capability is not available capability", 2026-08-31
17. `anchorflow` 9b8653e1c — PG18 rehearsal: "9 minutes of data movement measured (450s dump + 81s restore), not the 45-90 projected", 2026-08-31
18. `anchorflow` docs/stack-roadmap-2026-08-28.md:66-67@4460c5f9e — dump/restore into the new Postgres 18 service, "18.6, ~33 min write freeze", 2026-08-31
19. `anchorflow` 643669d50 — the backup image's Postgres 17 client aborts against 18.6, fixed before the cutover, 2026-08-31
20. `anchorflow` a7d388346 — offsite dump's first real run, 2026-08-25: 2.9 GB uploaded, then a crash computing the retention cutoff
21. `anchorflow` 325deb239 — "Backups had been dead since 8/29"; 7,080,774,311 B counted while B2 held 10,010,045,364 B against a 10 GB cap, 2026-08-31
22. `anchorflow` 3ce792a02 — the offsite dump "restores a database that can't be used": 705 GRANTs and 4 ALTER DEFAULT PRIVILEGES dropped, 6 database-level settings not carried, 2026-08-31
23. `anchorflow` 5c1713774 — a verified 1,813,513,107-byte dump lost to a failed 2.8 KB upload; "40 hours with no verified offsite copy", 2026-09-02
24. `anchorflow` c9d78871a — B2's cap refusal arrives as a closed connection, "which reads as a network blip, and was fixed as one", 2026-09-03
25. `anchorflow` 5796b4e6e — PITR on since 2026-08-25; "the runbooks said it wasn't", 2026-08-31
26. `anchorflow` docs/DISASTER_RECOVERY.md:51 and :580-584@4460c5f9e — the PITR window "has not been measured"; the monthly restore-test results table holds only its template row
27. `anchorflow` 7a05d8f00 — CI posts its own success statuses; a Railway cancel-loop "buried main deploys for 16h", 2026-05-22
28. `anchorflow` c382f8904 — deploy reconciler; prod "sat on 2a8ca2a1 for three days with every PR showing merged and every check green", 2026-08-03
29. `anchorflow` d83126090 — "Prod served nothing for three minutes": zero audit_log rows at 14:45, 14:46 and 14:47 UTC against a 23-49/min baseline; net moved to a 10-minute verifier, 2026-09-01
30. `anchorflow` 03fc47c9c — the scheduled deploy verifier starts observe-only, 2026-09-01
31. `anchorflow` 8ecceaaa2 — "Eight scheduled runs … each stood down for the right reason"; dry run off, 2026-09-01
32. `anchorflow` 139c4cf0a — the verifier drew a 2026-08-25 run once in five calls; five backend deploys failed, six frontend deploys made, one serving an old build for 14 minutes; ancestor targets refused, 2026-09-04
33. `anchorflow` docs/audits/2026-09-01-ops-surface-audit.md@4460c5f9e — read-only audit of the operational surface, 2026-09-01; Phase 2 live 2026-09-02 as 25 commits; Sentry dark since 2026-08-20, 6,213 of 6,220 events in 14d from one printer loop, quota suspected; the audit-log outage check cannot fire if the process is dead
34. `anchorflow` 8986edf43 — "33 loops across 30 files" now recover panics per tick, 2026-09-01
35. `anchorflow` dd33eb53a — backend restart policy ALWAYS instead of three retries; boot is fatal when Redis is unreachable, 2026-09-01
36. `anchorflow` docs/runbooks/cicd-and-deploy.md:116@4460c5f9e — "Currently: nobody. Solo dev."
37. `anchorflow` final production database, aggregate export of labels per day — 319,584 labelled orders, 2026-03-23 to 2026-09-15, measured 2026-12-02

Source is private; available on request.
