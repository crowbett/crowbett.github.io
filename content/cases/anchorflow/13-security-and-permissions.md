---
title: Security and permissions
part: Running it, and how I built it
summary: I replaced Clerk overnight on 24–25 August, and rebuilt a permission system that had denied nothing in 253,647 audited writes; it ended at 3 admins.
figure: The path every request takes: first who the person is, then a ladder of permission rungs where the first rung with an answer decides.
---
::brief

- **Problem.** People signed in through Clerk, a hosted sign-in service, and the permission system refused nothing: 0 denials in 253,647 audited writes in August, with 18 in-app admins [15].
- **What I built.** My own authentication, live overnight on 24–25 August, with Clerk deleted from the code that afternoon [6][10]; then seven roles that only grant, and one function that answers every permission check [15][12].
- **Key decision.** Building my own sign-in rather than staying on a cheaper Clerk, which needed the same decoupling work [5]. It ended a vendor dependency, at the cost of a 124-file, 18,889-line build [6].
- **Result.** By 28 August production had exactly three admins [23], and 38 action keys had lost their default without changing what anyone working that day could do [22].

On 19 August I asked the audit log how often a permission check had refused anyone. Of 253,647 mutating requests recorded in August, not one had been denied, and 18 people were in-app admins [15]. Every action in AnchorFlow, from buying a label (the shipping label bought from USPS or UPS; buying it pays the postage) to voiding one, ran as a named person, and until that month the identity behind it came from Clerk, a hosted sign-in service.

Both changed within weeks. My own authentication went live overnight on 24–25 August and Clerk was deleted from the code that afternoon, 25 August [6][10]. By 28 August production had exactly three admins [23], and the catalogue (the list of permission keys and their defaults) had stopped granting permissions to people nobody had granted them to [22].

## Milestones

::timeline

| Date | Milestone |
|---|---|
| 2026-02-02 | Clerk sign-in added to AnchorFlow [2] |
| 2026-03-11 | Permissions arrive as 9 boolean columns, all defaulting to true [4] |
| 2026-05-19 | The catalogue replaces the columns with 61 keys [13] |
| 2026-08-19 | 0 denials measured in 253,647 August writes; seven roles added [15] |
| 2026-08-24 | My own authentication merged, switched off behind a flag [6] |
| 2026-08-25 | Cutover overnight; Clerk ripped out of backend and frontend [8][10] |
| 2026-08-28 | 38 action keys lose their default; exactly three admins [22][23] |
| 2026-09-01 | Security audit closes the setup-link takeover chain [26] |

## Before: nobody was anybody

On ShippingEasy, the shipping software the company ran on before AnchorFlow, the company couldn't track users, by my account [1]. AnchorFlow started on Clerk, which handled sign-in from 2 February [2], but early on the web app also shipped a catch-all route that gave any signed-in user direct database reads and writes. I deleted it on 9 February, before go-live (18 March 2026, the first day the warehouse shipped with AnchorFlow); the commit records that "any authenticated user could access all resources across all tenants" [3].

Permissions arrived on 11 March as 9 boolean columns, all defaulting to true. New users switched to deny-by-default on 27 March, but only after every existing user had been backfilled with true [4].

## Leaving Clerk in one night

By my account, Clerk had become too expensive, so I researched authentication properly and built it to the spec, saving $100 a month [1]. The build plan records the cost: Pro at $25 plus a $100 add-on for organisations, because all 30 staff sat in one organisation and it had crossed 20 members. That is about $125 a month, of which $100 bought a multi-tenant feature for a single tenant [5]. The spec I built to was NIST SP 800-63B, including sessions that carry an assurance level [5].

The history has the timeline:

- **21:59, 24 August.** First-party auth merged, switched off behind a flag: 124 files, 18,889 lines added [6].
- **23:55.** The flip-day migration: a person signs in at the new page with their old password, the backend checks it once against Clerk, and one screen asks for a new password. The old password could do nothing except choose the new one [7].
- **00:41, 25 August.** Two cutover deploys failed their healthchecks: the landing page still rendered Clerk's sign-in form, and the mode flag never reached the frontend build. I committed the mode into the build config and the flip held [8].
- **07:01 to 10:03.** 16 new passwords were set through the migration path as the shift started [9].
- **13:45 and 13:46.** Clerk ripped out of the backend and the frontend, 6,565 and 2,848 lines deleted; the Clerk key had already been removed from production [10].

Sessions became opaque tokens, stored hashed [6] and checked in the database on every request [27]. Under Clerk a revoked person kept working until their token expired: on 19 August I worked out that window as 20 minutes ("fire someone at 9:00 and their pack station still buys labels until 9:20") and cut it to 3 [11].

On the afternoon of 25 August I mounted an OAuth 2.1 authorization server (OAuth is the standard that lets an app act for a signed-in person) so the MCP clients (MCP is Model Context Protocol, a standard way to give an AI model tools) could sign in as a person [30]; [chapter 14](../the-ai-agent-and-mcp/) tells that part.

::figure

The figure shows the order in the code at the handoff, the notes I left on 9 September for whoever ran AnchorFlow next [12]. Identity comes first; then one function answers for one key: an owner-only key is decided by the person's stored flag alone; an admin is allowed; an explicit per-person flag decides either way; then any role they hold can grant; then the catalogue default; then the old columns; otherwise 403. The route gate and the permissions panel answer through the same function, so the screen and the 403 cannot disagree [12].

The top of that function shows the order: an owner-only key is settled before the admin check, and a person's own flag decides in either direction before any role is consulted [31].

```go
func Decide(perm *models.UserPermission, key string) Decision {
	if permissions.IsRawOnly(key) {
		if perm != nil && perm.Flags[key] {
			return Decision{true, RuleExplicit}
		}
		return Decision{false, RuleRawOnly}
	}
	if perm.Has(permissions.IsAdmin) {
		return Decision{true, RuleInAppAdmin}
	}
	if perm == nil {
		if permissions.IsDefaultOn(key) {
			return Decision{true, RuleDefault}
		}
		return Decision{false, RuleDenied}
	}
	if v, explicit := perm.Flags[key]; explicit {
		if v {
			return Decision{true, RuleExplicit}
		}
		return Decision{false, RuleExplicit}
	}
	// ... (role grants, defaults, then denied)
```

## The permission system that never said no

The catalogue replaced the boolean columns on 19 May with 61 keys, and later that day 47 of them were made on by default. It reached 76 keys on 29 May, and on 3 June 59 keys were on by default [13]. By 19 August each person had 71 checkboxes [15]. A panel that size had one practical answer, and on 3 August a commit noted that "~all org users here are admins" [14].

On 19 August I measured it: 18 live in-app admins against 5 Clerk organisation admins, and "0 denials in 253,647 audited mutating requests in August" [15]. To be exact about that figure: the audit log stopped storing reads on 8 June, so the count covers mutating requests (writes) only [16], from 1 August to the day of the commit. It does not cover sign-in, reads, or the months before. It says that in August, up to that day, no permission gate refused a write, because almost everyone was an admin or held the key by default.

That night I added roles: seven of them, from owner to receiver, held additively, so a person who picks and packs holds both and gets the union [15]. Roles only grant. A role storing false is silence, never a denial, because otherwise "which role wins" depends on row order [15]. On 26 August came owner-only keys that no admin bypass reaches, after a trial setting meant for one packer would have routed UPS for the entire floor (the warehouse team that picked, packed and shipped the orders) [21].

## Decisions

### Build, not stay on a cheaper Clerk

Dropping the add-on would have kept Clerk at $25, but it required dissolving the organisation: the same decoupling work as building my own. The plan put it as doing that work "once or twice" [5]. Building also ended a vendor dependency: "Clerk being down means the floor cannot log in" [5]. The other option the plan measured was running Keycloak: version 26.7.2, run locally, needed 557 MiB of memory [5].

### Migrate at the sign-in box, not by forced reset

Clerk password hashes were not exportable without a support request [5], so every person needed a new password. Instead of thirty reset links, each person typed their old password and chose a new one on one extra screen [7]. A Clerk outage during that window returned 503, never "invalid credentials" [7].

### Default-deny without moving anyone

On 28 August, 38 action keys lost their default and only 6 default-on views stayed. Before the deploy I measured 274 (user, key) pairs that resolved true on nothing but the default; role grants absorbed 18 and the other 256 were written as explicit grants, so the flip changed what the next account would get, not what anyone working that day could do [22]. A route census the same day found 52 write routes with no gate, where my hand count had found 16; from then on every write route had to name a gate or a reason, and a test enforced it [24].

## What broke

**Label buying, taken off the floor.** On 19 August at 17:36 I moved six money and destruction keys to default-deny, including buying labels, and granted them explicitly to the 4 accounts the audit log showed using them [17]. The query left out pack-station paths (a pack station is where a packer boxed an order and AnchorFlow bought its label), so it missed the floor: 13 active packing accounts resolved denied, the busiest with 57,943 print-queue events, the jobs sent to a pack-station printer [18]. Label buying went back to default-on at 23:31, with a test pinning that a packer with no permission row can still buy one [18]. The repo doesn't record whether anyone was stopped in those hours.

**Roles that did nothing, then roles that denied.** Assigning a role in the UI had failed on 100% of calls since it shipped, with a Postgres type-inference error; the first 30 assignments had gone in as hand-written SQL, so nobody had used the code path [19]. Once that was fixed, roles showed in the UI but the API never saw them: the routes used a second repository instance that was never wired to roles. Customer service lost the order-activity view, with 1,149 denials across five people on 20 August alone [20]. The fix was one missing call, and the test asserts that call [20].

## The 1 September audits

A security audit that day produced numbered findings. Finding #1 was an account-takeover chain through setup links that could reach owner accounts; from then on a setup link worked only for an account that had never held a password, and an admin reset emailed the person a code [26]. Finding #5: enrolling a second factor did not protect any business route, because sign-in minted a full session from the password alone. From then on an enrolled person had to prove the second factor first [27].

The same day's read-only audit of the operational surface is told in [chapter 15](../running-it/); one of its findings bore on security [28]. The deploy gate's overrides left out the secret scan, so a leaked credential would turn a run red while Railway still deployed [28]. That was deliberate until the scan had a run history; I had only added it on 28 August, after a one-off scan of 5,451 commits found 22 hits, 2 of them real and both already dead [29]. On 1 September I folded it into the security job, so from then on a finding held the deploy as well as the merge [29].

## What it measured

| What | Measured |
|---|---|
| Clerk cost before, doc-claimed | about $125 a month, $100 of it the add-on [5] |
| first-party auth merge | 124 files, 18,889 lines [6] |
| passwords migrated the first morning | 16, 07:01–10:03 [9] |
| revocation window | 20 minutes, then 3 [11] |
| denials in August, to 19 August | 0 of 253,647 audited writes [15] |
| admins | 18 in-app on 19 August; 3 on 28 August [15][23] |
| default-on keys | 47 (May), 59 (June), 6 (28 August) [13][22] |
| catalogue at handoff | 82 keys, 6 default-on [25] |
| write routes with no gate, found by census | 52 [24] |

## What I'd change

- Count denials from day one and put the number on a dashboard. Zero was the signal, and I only read it in August.
- Ship roles before the catalogue. 71 checkboxes per person produced 18 admins [15].
- Run a secret scanner from the first commit, not the 28 August one.

The same permission keys decided what an AI client could do: [chapter 14](../the-ai-agent-and-mcp/).

## Sources

1. My own account, recorded 2026-12-02 — not a measurement. ShippingEasy couldn't track users; Clerk was too expensive; I researched auth, built it to the spec and saved $100/month.
2. `anchorflow` 3d95adfc2 — Clerk authentication middleware added, 2026-02-02
3. `anchorflow` 35fd7d679 — "insecure DB proxy route (direct CRUD for any user)" deleted; "any authenticated user could access all resources across all tenants", 2026-02-09
4. `anchorflow` 5666b8972, 5c13f5542 — `user_permissions` with 9 booleans, all default true (2026-03-11); default flipped to deny for new users (2026-03-27)
5. `anchorflow` 85b94c786 docs/own-auth-build-plan.md — "Decided 2026-08-24"; Pro $25 + B2B $100 ≈ $125/mo; 30 staff in one organization, crossing 20 members forced the $100/mo add-on; doing the org decoupling "once or twice"; Clerk hashes not exportable; NIST SP 800-63B; Keycloak 26.7.2 measured at 557 MiB, 2026-08-24
6. `anchorflow` 85b94c786 — own authentication merged dark behind a flag, 124 files changed, 18,889 insertions, 2026-08-24 21:59
7. `anchorflow` 32fcfee25 — flip-day migration: old password checked once against Clerk, one screen to choose a new one; Clerk unreachable answers 503, 2026-08-24 23:55
8. `anchorflow` ebd637b50 — two healthcheck-failed cutover deploys; the mode committed into the build config, 2026-08-25 00:41
9. `anchorflow` final production database, aggregate query — `auth_events`: 16 passwords set through the Clerk migration path, 2026-08-25 07:01 to 10:03 Chicago time, measured 2026-12-02
10. `anchorflow` 79eb81ac0, 0708bc4fd — Clerk ripped out of the backend (13:45, 6,565 lines deleted) and frontend (13:46, 2,848 lines deleted); "Clerk is dead in prod (key deleted 2026-08-25)", 2026-08-25
11. `anchorflow` 1fd1ff498 — revocation window cut from 20 minutes to 3; "Fire someone at 9:00 and their pack station still buys labels until 9:20", 2026-08-19
12. `anchorflow` internal/middleware/authz.go:76-107@4460c5f9e — `Decide`: owner-only key, admin, explicit flag, role grant, catalogue default, legacy column, denied
13. `anchorflow` 289f88799, 56184ac82, 520099422, a2e8a4bdc — permission catalogue: 61 keys (2026-05-19), 47 default-on (2026-05-19), 76 keys (2026-05-29), 59 default-on (2026-06-03), counted in internal/permissions/catalog.go 2026-12-02
14. `anchorflow` f3a5ab539 — "~all org users here are admins", 2026-08-03
15. `anchorflow` internal/database/migrations/396_permission_roles.up.sql:3-6 and 78-90@4460c5f9e, and 595ac9ece — 18 live in-app admins against 5 Clerk org:admins; "0 denials in 253,647 audited mutating requests in August"; permissions managed as 71 checkboxes per person; seven roles held additively; roles grant only, 2026-08-19
16. `anchorflow` 770d86d7a — audit_log stops persisting READ requests, 2026-06-08
17. `anchorflow` 033734edb — six money and destruction keys become default-deny; explicit grants for the 4 accounts measured using them, pack-station paths excluded, 2026-08-19 17:36
18. `anchorflow` a9618aa2d — 13 active packing accounts resolved DENIED for label buying, the busiest with 57,943 print-queue events; label buying back to default-on, 2026-08-19 23:31
19. `anchorflow` 3f96faef7 — role assignment failed on 100% of calls (SQLSTATE 42P08); the first 30 assignments were hand-written SQL, 2026-08-20
20. `anchorflow` aa88683a7 — role grants never reached the route gates; 1,149 denials across five CS staff on 2026-08-20
21. `anchorflow` d3fd7887c — keys no admin bypass can reach, after a canary that "would route UPS for the entire floor on day one", 2026-08-26
22. `anchorflow` d5b51b468 — 38 action keys lose DefaultOn, the 6 default-on views stay; 274 (user x key) pairs, 18 absorbed by roles, 256 snapshotted, measured on prod, 2026-08-28
23. `anchorflow` 53970e5be — "prod has exactly three admins", 2026-08-28
24. `anchorflow` 7e0388285 — hand census found 16 ungated mutators, chi.Walk found 52; every mutating route names a gate or a reason, 2026-08-28
25. `anchorflow` internal/permissions/catalog.go@4460c5f9e — 82 keys, 6 default-on, counted 2026-12-02
26. `anchorflow` 8f3f673b4 — security audit 9/1 finding #1, the setup-link takeover chain closed; admin reset emails a code, 2026-09-01
27. `anchorflow` aae484ccb — security audit 9/1 finding #5: an enrolled second factor becomes a login requirement, checked in the same database round trip as the session verify, 2026-09-01
28. `anchorflow` docs/audits/2026-09-01-ops-surface-audit.md:3,19,29@4460c5f9e — read-only, Phase 1 "findings only, nothing applied"; Sentry dark since 2026-08-20; override needs omit `secret-scan`, 2026-09-01
29. `anchorflow` 2039a577e, e06abf32b — one-off gitleaks scan of history before the CI job was added: 22 findings across 5,451 commits, 2 real, both dead (2026-08-28); a gitleaks finding now holds the deploy as well as the merge (2026-09-01)
30. `anchorflow` 9dae2366a, 81e030580 — OAuth 2.1 authorization server mounted for MCP: discovery documents, then registration, 2026-08-25 14:31 to 14:34
31. `anchorflow` internal/middleware/authz.go:76-97@4460c5f9e — `Decide`: an owner-only key is settled before the admin check; an explicit per-person flag allows or denies before roles

Source is private; available on request.
