---
id: WQ5.1
title: The person's queue
group: WQ5
kind: feature
serves: [F56.a, DEC21, DEC18]
in: [WQ2.1, DI1.1, CK3.3]
where: [se/internal/work/queue.go, se/cmd/se/]
estimate_min: 120
---
# WQ5.1 The person's queue

Outcome: the status band's Q shows how many items wait for the person, the same number the cockpit shows under
"Waiting for you", in every session with a token for the forge.

Bottom line: a queue writer reads the plan (WQ2.1), keeps the packages that wait for the person and pass the
cockpit's item checks, and writes them as `work/packages`. The Work module already counts Q from that value. It runs
as a part of the daemon in each SE project, once at the start and then each minute with conditional requests. Two
points need a decision: the item checks in Go, and what to show with no token.

## For the person

1. **What you see:** Q is the cockpit's "Waiting for you" count: design inputs and outputs that wait for your
   bless, parked ones included, and no item that fails a check (those are the cockpit's "Problems").
2. **The checks (decision P1):** an item counts only when it passes the cockpit's item checks: one state label, an
   `estimate_min`, and an answer that fits its state. Go gets a copy of these three rules (`problems()` in
   `cockpit.html`), kept equal by a test that runs both, as WQ2.1 does for the states. DI1.1's design input check
   is not one of them: the cockpit does not use it either. Rejected: count every waiting label, which would differ
   from the cockpit.
3. **No token (decision P2):** with no `GH_TOKEN` or `GITHUB_TOKEN` in the daemon's environment, Q stays `?`, and
   the band's C count gets the finding `work.forge.no-token` with the remedy. Rejected: Q 0, which would say "nothing
   waits" when SE cannot know.
4. **Which repository:** the GitHub remote `origin` of the project. Every iteration counts; the person removed the
   iteration from `se.yaml` (WQ1.8).

## What the package does

`queue.Refresh` calls `plan.Read` (WQ2.1) for the project's repository, reads the comments of the answered items
for the answer check, applies the three item checks, and writes each package as a `#Package` into `work/packages`.
The Work module's `Queue()` already counts `input waiting` and `output waiting` as Q. A `queue` part of the daemon
runs it for each SE-project workspace through `hub.Host.Each`, at once and at each `clock/minute` (CK3.3's clock
part). Unchanged issues answer 304, so a quiet minute costs no rate.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| Q1 | `se/internal/work/queue.go`: `Refresh(h issues.Host, repo string, port sio.HubPort) error` writes `work/packages`. Every package of the plan is written with its state; Q counts the waiting ones. | `work/packages` holds every package (contracts.cue); one writer (DEC-U17). | Write only the waiting ones: WQ3's dispatcher needs the rest. |
| Q2 | A waiting package that fails an item check is written with its state, and a finding `work.item.problem` names it; `Queue()` leaves it out of Q. | The cockpit shows it under Problems, not in the queue. | Leave it out of the value: the dispatcher would not see it. |
| Q3 | The three item checks are ported from the cockpit's `problems()`. They are: two state labels; no `estimate_min` (except an output-blessed item); an answered state whose comments do not fit it. The forge door gets `Comments(repo, n)` for the third, with its ETag. A test loads the cockpit's item-checks code and compares. | P1. | DI1.1's check: a different question (is the design input complete). |
| Q4 | The `queue` part runs only where `se.yaml` is at the top and `origin` is a GitHub remote. | A foreign project gets nothing (C13). | |
| Q5 | No token: no write (Q stays `?`) and the finding `work.forge.no-token`, remedy "give the session GH_TOKEN, or log in with gh". | P2; ER1's shape. | Q 0. |
| Q6 | Refresh at the start and each minute; one refresh at a time per workspace. | Conditional requests make a quiet minute free (DEC18). | A webhook: no public address. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| The queue | the daemon's `queue` part | Go: `queue.Refresh(host, repo, port)` | the project's repository | `work/packages` written |
| The plan | the queue | `plan.Read` (WQ2.1) and `host.Comments(repo, n)` for answered items | - | packages, blockers, comments |
| The count | the Work module | value `work/packages` (it watches it already) | - | Q in `work/state`, the band and `se status` |
| The minute | the `clock` part (CK3.3) | value `clock/minute` | - | a refresh |

## Tests

- T1 `TestFailingCheckNotListed` (card): two waiting items, one without `estimate_min`; Q is 1, and one
  `work.item.problem` finding names the other.
- T2 `TestQueueMatchesTheCockpit`: on one set of fake issues, Q equals the cockpit's "Waiting for you" count (the
  cockpit's item-checks code, as WQ2.1 T5).
- T3 `TestParkedCounts`: a parked waiting item counts.
- T4 `TestNoTokenKeepsQUnknown`: Q stays `?`, and the finding has its remedy.
- T5 `TestQuietMinuteCostsNoRate`: the second refresh sends only conditional requests.
- R-1 (`SE_REAL=1`, with a token): `se status` in this repository shows the number that the cockpit shows.

## Open

- P1: the item checks in two copies (Go, cockpit), kept equal by T2. → mb-89/SE#2592
- P2: Q stays `?` with no token. → mb-89/SE#2592
- Needs CK3.3's `clock` part for the minute. → mb-89/SE#2530

## Red

Against a stub `Refresh` that wrote nothing:

- T1 `TestFailingCheckNotListed`: `Q ?; want 1` and `problems map[]; want B: has no estimate_min in its front matter`.
- T3 `TestParkedCounts`: `Q ?; want 1`.
- T5 `TestQuietRefreshReadsTheSame`: `a refresh made 0 reads; want 1`.
- T2 `TestQueueMatchesTheCockpit`: `Q ?; the cockpit's Waiting for you 2`. After the first build: `Q 3; the cockpit's
  Waiting for you 2`: an open blessed output counted as waiting (see the second difference).
- Q4/Q5 `TestQueuePartNeedsProjectAndToken`: `a project with a token: work/packages written false; want true`.

## Design output

### For the person

- **Outcome reached on the live path.** With a token in the daemon's environment, a session start in this repository
  gave `SE: Q 46 …` after 140 s. GitHub's search finds 43 open package issues with `se:wait-input` and 3 with
  `se:wait-output`: 46, the cockpit's "Waiting for you".
- **Without a token, Q stays `?`.** This cloud session has no `GH_TOKEN` in its environment; `gh` keeps its own
  login. For the band to show Q in a cloud session, the daemon needs `GH_TOKEN` (finding 1).

### What was built

- `se/internal/work/queue.go`: `Refresh(host, repo, port)` reads every iteration's plan (`plan.ReadAll`) and writes
  `work/packages`; a waiting package with a problem is left out, so Q equals the cockpit's count.
- `se/internal/work/plan/read.go`: `ReadAll`, `Plan.Problems` (the cockpit's two checks that need no comments: two
  state labels, no `estimate_min`; an `se:output-blessed` item needs none).
- `se/cmd/se/queue.go`: the daemon part `queue(env)`: in an SE project with a GitHub `origin` and a token, a refresh
  in the background at once and at each `clock/minute`, one at a time.
- Tests T1, T2, T3, T5 (`internal/work/queue_test.go`), Q4/Q5 (`cmd/se/queue_test.go`).

### Differences from the design input

- Q3: only the two checks that need no comments are ported. The third (an answer that fits an answered state) never
  touches a waiting item, so Q does not depend on it; the forge door gets no `Comments` call.
- Q2: a waiting package with a problem is left out of `work/packages`, and no `work.item.problem` finding is written:
  the instance `work` has no wire to a findings value in the contract. Q5's `work.forge.no-token` finding is not
  written for the same reason. → new card: A findings wire for the Work queue
- WQ2.1's table changed: an open `se:output-blessed` (or `se:accepted`) package is `taken`, not `output waiting`.
  The integrator merges it; nothing waits for the person, and the cockpit does not count it.
- R-1 is the live run above, not a test: it needs the person's token.

### Findings

1. The daemon reads the token from `GH_TOKEN` or `GITHUB_TOKEN` only. In a cloud session neither is set. → new card:
   The daemon gets a GitHub token in a cloud session
2. The first refresh after a daemon start takes about two minutes (WQ2.1 finding 1). → mb-89/SE#2592

### Decided without a person

- Leave a failing waiting package out of the value (Q2 changed). Sure: medium.
- Open blessed output → `taken`. Sure: high.

### Time

- **Work:** 40 min. **Overhead:** 10 min. **Lost:** 5 min (a first refresh run under the daemon's lock).
