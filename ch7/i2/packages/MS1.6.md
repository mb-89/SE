---
id: MS1.6
title: The daemon gets a GitHub token in a cloud session
group: MS1
kind: fix
in: [WQ5.1]
where: [se/internal/io/forge/, se/cmd/se/, se/internal/io/programs/]
estimate_min: 60
---
# MS1.6 The daemon gets a GitHub token in a cloud session

Outcome: in a new cloud session with SE, the band's Q shows a number within a few minutes, with no setup by the
person.

Bottom line: a cloud session's daemon has GH_TOKEN and GITHUB_TOKEN; Q showed 46 about 4 minutes after the start.
The forge now also takes gh's login, and asks again each minute. With no source, `se status W` names what to set.

## Design input

No design input was written for this card; the worker wrote this short one with the build (the person is away).

What the daemon gets, found in this cloud session:
- The daemon inherits the environment of the `se` process that starts it, so the harness's environment.
- That environment has GH_TOKEN and GITHUB_TOKEN. Their value is a stand-in; the session's network proxy puts the real
  token on each request to api.github.com.
- gh has no login of its own here; `gh auth token` gives the GH_TOKEN value.

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | The token is GH_TOKEN, else GITHUB_TOKEN, else `gh auth token` through the programs door (`gh` joins the program list). | The card's order. A person's machine often has only gh's login. | Reading gh's config file: that is gh's own format. |
| D2 | No source gives the warning machine finding `forge.token.none`, with the remedy "set GH_TOKEN …, or log in with gh auth login". A token found later clears it. | The person sees why Q is "?" in `se status W` (CK3.4). | A critical finding: SE works on without the queue. |
| D3 | While no forge opens, the queue part asks again at each clock/minute. | A token or a login can come after the daemon started. | Asking once per workspace: the daemon would need a restart. |
| D4 | The token stays in memory. It goes to no file, log or finding. | The card's Do. | |

## Red

- T1 failed before the build: with no variable, `gh auth token` was not asked. T2 failed: a later token was never
  found.

## Design output

### For the person

- In a cloud session, Q shows a number after a few minutes. The first read of a big plan takes that long.
- With no GitHub token, `se status W` shows `forge.token.none` and what to set.

### What was built

- `se/internal/io/forge/plan.go`: `NewFrom` (the three sources), `NoToken`, `NoTokenID`. `New` keeps its old
  behaviour for the plan's publish.
- `se/cmd/se/queue.go`: `forgeOf` uses `NewFrom` with the workspace's programs door; `tokenFinding` keeps or clears
  the finding; `queuer` asks again each minute until a forge opens.
- `se/internal/io/programs/programs.go`: `gh` is on the program list.
- Tests: T1 `TestTokenSources` (forge), T2 `TestQueuePartFindsALaterToken` (cmd/se).

### Differences from the design input

- None.

### Findings

- `se plan publish` (app) reads only GH_TOKEN and GITHUB_TOKEN, not gh's login. → new card: plan publish takes gh's
  login too
- The first read of this repository's plan (about 2800 issues) took about 4 minutes before Q showed. → no issue:
  WQ2.1 knows the cost of the first read

### Decided without a person

- D1 to D4.

### Live check

- This build's daemon on this repository, with its own hub folder: Q showed 46 about 4 minutes after the start.
- The same with GH_TOKEN and GITHUB_TOKEN removed: Q stayed "?", and `se status W` printed
  `forge.token.none  hub; remedy: set GH_TOKEN to a GitHub token, or log in with gh auth login`.

### Time

estimate_min: 60 (my guess at design time). I did not measure the time.
