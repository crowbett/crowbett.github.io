---
title: The AI agent and MCP
part: Running it, and how I built it
summary: 61 MCP tools, each tied to the permission the app already enforced, and a Slack agent whose every figure of 100 or more was checked against what its tools returned.
figure: Two doors into the same MCP tools, a manager's own Claude signed in over OAuth or the Slack agent on its own read-only account, with the answer's figures coming back from the tool calls.
---
::brief

- **Problem.** By my account, every number a manager wanted went through me and an export from ShippingEasy, the shipping software the company ran on before AnchorFlow [1].
- **What I built.** A Slack agent, an AI assistant in Slack that answered managers' questions from the database [8], and an MCP server that let a manager's own Claude read the data, with each of its 61 tools carrying the permission the app already enforced [2].
- **Key decision.** A number has to come from a tool: from 28 July every figure of 100 or more was checked against the bytes the model read [19]. The price: a failing answer got one corrective round, then shipped stamped for review [19].
- **Result.** People asked the Slack agent 328 questions in July and 273 in August [3]. At handoff (9 September, the notes I left for whoever ran AnchorFlow next), all 61 tools carried a permission key [2].

One answer from the Slack agent, an AI assistant in Slack that answered managers' questions from the database, listed out-of-stock rows correctly, the largest 1,646 units, and then wrote "over 4,000 blocked units apiece". No tool had returned 4,000 [19]. This chapter is built around the rule that answer broke, easy to state and hard to hold: a number in an answer has to come from a tool call.

By the end, a manager could ask the Slack agent in plain English, or connect their own Claude to AnchorFlow, which reached 61 MCP tools (Model Context Protocol, the standard way to hand a model a set of tools), each tied to the permission the app already enforced for that data [2]. The Slack agent used a fixed set of the same tools [11], and people asked it 328 questions in July and 273 in August [3]. By my account the managers loved the MCP connection and the Slack agent: they "stared and questioned and used the data for hours" [1].

::figure

## Milestones

::timeline

| Date | Milestone |
|---|---|
| 2025-12-13 | An MCP server with five tools added to the Python alpha [4] |
| 2026-02-19 | AnchorFlow's own MCP server arrives with 18 tools [5] |
| 2026-07-08 | Slack agent built; six live write tools switched off by default [7][6] |
| 2026-07-10 | Eval judge moved to an Opus model; final run passes 60 of 60 [21] |
| 2026-07-28 | Every figure of 100 or more checked against what tools returned [19] |
| 2026-08-25 | My own OAuth 2.1 authorization server goes live [26][27] |
| 2026-08-28 | Every tool names the app permission its route already checked [17] |
| 2026-08-31 | Per-person ceilings on Claude; the durable tool-call log begins [18][32] |

## Before: every question went through me

By my account, every number a manager wanted went through me and a ShippingEasy export [1]; [chapter 12](../reporting-and-people/) tells what that cost.

Letting a model read the floor's data (the floor being the warehouse team that picked, packed and shipped the orders) is older than AnchorFlow. On 13 December 2025 I gave the Python alpha, the small app I built on ShippingEasy's API before AnchorFlow existed, an MCP server for Claude Code with five tools, among them a tracking-number lookup and a picking-queue summary [4]. AnchorFlow's own MCP server arrived on 19 February 2026 with 18 tools, signed in through Clerk, the hosted sign-in service I later replaced, and scoped to the organisation [5]. On 8 July I found six write tools, shipping an order among them, "LIVE on the endpoint with no kill switch". I switched them off by default and wired in the reads the network entrypoint (the MCP server that remote clients reached) had never been given, taking the tools a client could reach from 22 to 35 [6].

## The Slack agent

I built the agent on 8 July. The first commit gave Slack a way in, with a fast path that answered a bare order number without any model and a pilot allowlist that admitted nobody when it was empty [7]. The second commit was the agent: a bounded tool-use loop on a Claude model, `claude-sonnet-5`, over the read-only MCP tools, called in-process through the same checks as HTTP. Every question and its tool calls went into an audit table [8].

That evening I widened its tools from 10 to 25 and tried three reasoning-effort settings against the eval (a set of test questions whose answers were already known). Medium failed it, 28 of 29; low took 5.31 s and high 9.59 s. Low shipped, passing 33 of 33 at 5.7 s on average [9]. The next day I fixed five correctness bugs before ten people got access. One was a low-stock tool that flagged full shelves as low; the fix cut its result from 5,292 rows to 1,239 [10].

People asked 328 questions in July and 273 in August. Fewer came in August, and each took more work: the agent dispatched 382 tool calls for people's questions in July and 860 in August. The busiest weeks were the week of 6 July, with 131 questions, and the week of 17 August, with 133 [3].

The agent did not call tools as the person asking. It ran on its own read-only account with a fixed tool list, and only people on an allowlist could ask it [7][11].

## From one token to each person's permissions

The other door was a manager connecting Claude directly. Tying what that connection could do to the person took six steps.

1. **11 August.** A read-only profile at its own URL, serving 48 read tools with the 8 that write withheld [12].
2. **19 August.** A read-only credential for a dashboard, scoped to 16 tools, so the scope rode the credential rather than the URL [13]. The same day `/mcp` became an OAuth protected resource (OAuth is the standard that lets an app act for a signed-in person) with Clerk as the authorization server, because Claude Desktop's custom connectors are OAuth-only [14].
3. **25 August.** My own OAuth 2.1 authorization server took over [26][27].
4. **26 August.** A non-admin who connected got the read surface only. Until then everyone who connected reached the write tools [16].
5. **28 August.** Every tool was made to name the app permission its REST route already checked. Before this, "a packer's credential read the whole order book, every audit row and the financial dashboard" [17]. At handoff all 61 tools carried a permission key, 8 of them tools that write; a tool without a key failed the build and was refused at runtime [2].
6. **31 August.** Two per-person ceilings, one to use Claude at all and one to let it write, which no admin bypass reaches [18].

Permissions were resolved on every request and never stored on the grant, because "storing a surface on oauth_tokens would leave a demotion unenforced behind a 30-day refresh lifetime" [16]. A demotion landed on the person's next tool call.

## Decisions

### A number has to come from a tool

The commit names "the one defect class that erodes trust permanently: a confidently wrong number" [19]. From the first day, the receipts under an answer were rendered from the calls actually made [8]. That was not enough: the "over 4,000" answer above rendered its rows correctly and still wrote a number no tool had returned [19].

On 28 July I added a check: every figure of 100 or more in an answer was compared with the exact bytes the model read, allowing verbatim matches, two-term arithmetic, percentages and numbers the asker supplied. A failing answer got one corrective round, then shipped stamped for review. I also began storing each tool result, because replaying one session's recorded filter later returned 124 where the answer had said 115. Without the stored bytes, "the agent was wrong" and "the world changed" looked the same [19].

The check itself is short: every number in the answer that is not a year, and not below 100, has to be found among, or derived from, the numbers in the tool results the model read and the asker's own text, or it is returned as ungrounded [33].

```go
func ungroundedFigures(answer string, results []string, askerText string) []string {
	// ...
	src := newGroundingSources(results, askerText)
	stripped := isoDate.ReplaceAllString(answer, " ")

	base := func(v float64) bool {
		return src.verbatim(commaGroup(int64(v))) || src.verbatim(strconv.FormatFloat(v, 'f', -1, 64)) ||
			src.derivable(v) || src.approximates(v)
	}
	// ...
	var out []string
	seen := make(map[string]bool)
	for _, raw := range numberToken.FindAllString(stripped, -1) {
		bare := strings.ReplaceAll(raw, ",", "")
		v, err := strconv.ParseFloat(bare, 64)
		if err != nil || v < groundingMinValue || isYear(v) || seen[bare] {
			continue
		}
		if grounded(v) || shownPercentChange(v, answerNums, grounded) {
			continue
		}
		seen[bare] = true
		out = append(out, raw)
		// ...
```

Two looser rules were rejected, both pinned by tests: an unbounded percentage rule derived 100*560/14 = 4000 and certified the very figure the check exists to catch; a 10% band certified 3,000 against 1,597+1,646 [19].

### The eval is the deploy gate, graded by another model

The eval harness asked a golden set of questions whose answers came from independent SQL, and checked which tools were called, the exact numbers, and a judge's verdict [8]. The bar was 100% on numeric, trap, state-of-the-floor, lookup and conversation questions, and at least 95% on the judge-graded ones [20]. On 10 July I found the judge ran on the same model that wrote the answers, and a single sample was the deploy gate. It moved to an Opus model, gave its reason before its verdict, and took a majority of three votes; the final run passed 60 of 60 with zero split votes [21]. On 13 July six current-state questions got small tolerance bands, because a live count could move between reads (3920 against 3919): "a flappy gate is worse than none" [22].

A failing run held the backend deploy [23]. The harness ran 10,111 eval questions in July and 5,242 in August [3]. On 11 August it failed twice on a routing miss after three commits that touched no agent or MCP file. I reverted them anyway: "that is an argument, not a measurement, and main is blocking deploys for everyone" [24].

### My own authorization server, not Clerk's

With Clerk as the authorization server, I chose opaque tokens over JWTs, because Clerk's JWTs "cannot be revoked at all" [14]. When I replaced Clerk for sign-in ([chapter 13](../security-and-permissions/) covers why), the MCP authorization server moved onto my own code [15]. I hardened it while nothing could reach it. A review against the spec found three holes: the consent form's CSRF token was checked for presence but never compared, code redemption changed rows before checking which client owned the code, and revocation ignored the client secret, "a system-wide revocation DoS" [25]. It went live on 25 August in five deploys: discovery documents with S256-only PKCE and the code flow only [26], and last, dynamic registration, off by default [27].

## What broke

**Connector sign-in, dead for about 18 hours.** After a deploy on 25 August no one could connect Claude. The connector said sign-in had started and never finished, and neither side logged anything. A security header, `form-action 'self'`, let the consent form post but made the browser refuse the redirect back to the client. It had shipped at 20:16:20 UTC; "The last authorization that ever completed was 20:09:20 UTC — seven minutes earlier". The fix on 26 August named the client's already-validated origin in the header [28].

**The token cap ate an answer.** On 3 August a comparison of 9 packers over 8 weeks spent exactly 8,192 tokens in 69.7 s and returned no text. The cap went to 32,768, and from then on running out ended in an answer that said it was partial, where a truncated table had shipped looking complete [29].

## What it measured

| What | Measured |
|---|---|
| MCP tools in the alpha, December 2025 | 5 [4] |
| AnchorFlow's first MCP server, February 2026 | 18 tools [5] |
| MCP tools at handoff, each with a permission key | 61, 8 of them writes [2] |
| Slack agent questions from people, July / August | 328 / 273 [3] |
| tool calls the agent made for them, July / August | 382 / 860 [3] |
| eval questions the harness ran, July / August | 10,111 / 5,242 [3] |
| final run after the judge was hardened | 60 of 60 [21] |
| MCP tool calls logged, week starting 31 August | 2,990 [30] |
| tools called 31 August–3 September, of 61 registered | 38 [31] |

The durable tool-call log began on 31 August [32]; its first week, eval runs included, is the only full week of it before my last day at the company (8 September) [30].

## What I'd change

- Run the Slack agent's tool calls as the person asking. The per-person gate I built for connectors never reached the agent, which kept its own read-only account and an allowlist [11].
- Gate each tool by permission before the first connector, not after: until 26 August every connected person reached the write tools [16].
- Log every tool call from the first day. Connector use before 31 August was never kept [32].

The rule behind that check, that a number has to come from a tool, is the project's rule #1 applied to the agent: [chapter 16](../how-i-built-it/).

## Sources

1. My own account, recorded 2026-12-02 — not a measurement. ShippingEasy exports longer than about two weeks taking about 30 minutes; management relying on me for reports; managers who loved the MCP and the Slack bot and "stared and questioned and used the data for hours".
2. `anchorflow` internal/mcp/tool_permissions.go:164 and :186@4460c5f9e — 61 tools mapped to a permission key, 8 of them writes; a tool with no key is refused
3. `anchorflow` final production database, aggregate query of Slack agent sessions — questions from people: 328 in July 2026, 273 in August; tool calls dispatched for them 382 and 860; busiest weeks 2026-07-06 (131) and 2026-08-17 (133); eval questions run 10,111 and 5,242, measured 2026-12-02
4. `worker-dashboard` (the Python alpha) ec51254 and docs/SESSION-HANDOFF.md:131-139 — MCP server for Claude Code with five tools, 2025-12-13
5. `anchorflow` 816f26fc4 — MCP server, 18 tools, Clerk auth, org-scoped, 2026-02-19
6. `anchorflow` 3542c4a98 — six write tools "LIVE on the endpoint with no kill switch" gated off; tools reachable over the network 22 to 35, 2026-07-08
7. `anchorflow` 6879208ae — Slack events endpoint, order-number fast path with no model, pilot allowlist that admits nobody when empty, 2026-07-08
8. `anchorflow` dcdac2f5b — agent core on `claude-sonnet-5` over the read-only MCP tools, in-process; receipts footer rendered from the calls made; audit table; eval harness with independent-SQL ground truth, 2026-07-08
9. `anchorflow` 48e9093c1 — tools 10 to 25; effort sweep low 5.31 s, high 9.59 s, medium failed 28 of 29; 33 of 33 at 5.7 s average, 2026-07-08
10. `anchorflow` 326da5162 — five correctness fixes before the ten-person pilot; low-stock tool 5,292 to 1,239 rows, 2026-07-09
11. `anchorflow` internal/agent/policy.go and internal/agent/toolbridge.go:116@4460c5f9e — the agent's fixed tool list; calls made under the agent's own account, not the asker's
12. `anchorflow` bf58de682 — read-only profile: 48 read tools, the 8 write tools withheld, 2026-08-11
13. `anchorflow` b62c0bff4 — scoped read-only credential covering 16 tools; scope rides the credential, 2026-08-19
14. `anchorflow` c80f2c689 — `/mcp` as an OAuth protected resource with Clerk; Desktop connectors are OAuth-only; opaque tokens because Clerk JWTs "cannot be revoked at all", 2026-08-19
15. `anchorflow` 85b94c786 and README.md:74@4460c5f9e — first-party auth, 2026-08-24; "an OAuth 2.1 authorization server for MCP clients"
16. `anchorflow` 385d43ed0 — non-admin OAuth callers get the read surface; permissions resolved per request, not baked into a 30-day refresh lifetime, 2026-08-26
17. `anchorflow` e3b1d261f — every tool names the app permission it needs; "a packer's credential read the whole order book", 2026-08-28
18. `anchorflow` 1947683a1 — two per-person ceilings, to use Claude and to write, beyond any admin bypass, 2026-08-31
19. `anchorflow` 5e9c48518 — every figure of 100 or more checked against the bytes the model read; a live answer with largest 1,646 that wrote "over 4,000"; a replay returning 124 where the answer said 115; rejected rules: 100*560/14 = 4000, and a 10% band that certified 3,000 against 1,597+1,646, 2026-07-28
20. `anchorflow` internal/agent/eval/scorecard.go:1@4460c5f9e — the bar: 100% on numeric, trap, floor, lookup and conversation; at least 95% judge-graded
21. `anchorflow` 2643af744 — judge on an Opus model, reason first, majority of three votes; 60 of 60 with zero splits, 2026-07-10
22. `anchorflow` f870b9b74 — tolerance bands on six current-state questions, 3920 vs 3919; "a flappy gate is worse than none", 2026-07-13
23. `anchorflow` .github/workflows/ci.yml:910@4460c5f9e — the eval gate blocks the backend deploy on a regression
24. `anchorflow` a0cf3e8c0 — a batch of three unrelated commits reverted while the eval gate was red, 2026-08-11
25. `anchorflow` 19dedfca7 — three holes found by a spec review before the authorization server was mounted, 2026-08-25
26. `anchorflow` 9dae2366a — discovery documents live; S256 only, code flow only, 2026-08-25
27. `anchorflow` 81e030580 — deploy 5, the last before going live: dynamic registration, off by default, 2026-08-25
28. `anchorflow` cb8b81c5b — CSP form-action blocked every connector sign-in; shipped 20:16:20 UTC on 2026-08-25, last completed authorization 20:09:20 UTC; fixed 2026-08-26 14:31 UTC, about 18 hours later
29. `anchorflow` 2f3dca755 — on 2026-08-03, 9 packers over 8 weeks spent exactly 8,192 tokens in 69.7 s with no text; cap raised to 32,768, committed 2026-08-04
30. `anchorflow` final production database, aggregate query of MCP tool calls — 2,990 calls in the week starting 2026-08-31, eval runs included, measured 2026-12-02
31. `anchorflow` ff88275d0 — the MCP log, begun 2026-08-31, held 2,300 calls across 38 tools, of 61 registered, 2026-09-03
32. `anchorflow` 819d1fe55 — durable tool-call log from 2026-08-31; before it, application logs were the only record and rotated away
33. `anchorflow` internal/agent/grounding.go:175-214@4460c5f9e — `ungroundedFigures`: each figure in the answer must appear in, or be derived from, the tool results or the asker's text

Source is private; available on request.
