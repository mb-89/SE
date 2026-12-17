---
id: WQ2.1
title: Plan from the issues
group: WQ2
kind: feature
serves: [IF6.b, DEC-9d, DEC18]
in: [VC3.1, IS1.1]
where: [se/internal/work/plan/read.go, se/internal/issues/, se/internal/io/forge/]
estimate_min: 120
---
# WQ2.1 Plan from the issues

Outcome: SE reads the plan of an iteration from the GitHub issues: each package with its state, its blockers and
its taker, the same way the cockpit reads it, so the Work queue and the cockpit never disagree.

Bottom line: a reader in `se/internal/work/plan` lists the package issues of an iteration through the forge door,
maps their labels to package states with the cockpit's own table, and reads each package's blockers and assignee.
The issue protocol stays the cockpit's; Go gets a copy of its state table, and a test runs both on one set of
issues. Two small additions to the forge door are needed: the assignee and the blocker list.

## For the person

1. **What it gives:** the plan as SE's Go code sees it, for the Work queue (WQ5.1's Q count, WQ3's dispatcher). No
   page or command changes in this package.
2. **One state table (decision P1):** the cockpit's labels decide the state. Go gets a copy of the table, and a test
   feeds the same issues to the cockpit's item-checks code and to the Go reader and compares the states. Rejected: a
   second protocol for Go; and a shared JSON file, which the cockpit (one HTML file) cannot load from disk.
3. **Cost:** one list call per iteration and one blocker call per package, all conditional (ETag), so a plan that
   did not change costs no rate (DEC18). Rejected: the GraphQL API, which the forge door does not use.

## What the package does

`plan.Read(repo, iteration)` asks the forge door for the open and closed issues with the labels `se:package` and
`se:iter-<n>`. For each it takes the ID and title from the title (`<ID> <title>`), the state from the labels, the
taker from the assignee, and the blockers from the issue's blocked-by links. It gives `[]msg.Package` and the links
between them.

## The state table

| Labels (after the cockpit's old names) | Issue | `#Package.state` |
|---|---|---|
| none of the states, an open blocker | open | `planned` |
| none of the states, no open blocker | open | `ready` |
| `se:design` | open | `taken` (design) |
| `se:wait-input` | open | `input waiting` |
| `se:input-blessed` | open | `input blessed` |
| `se:build` | open | `taken` (build) |
| `se:wait-output` | open | `output waiting` |
| `se:sent-back` | open | `sent back` |
| `se:output-blessed` (old: `se:accepted`) | any | `merged` when closed as completed; else `output waiting` |
| any | closed, not planned | left out |

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | The reader is `se/internal/work/plan/read.go`: `Read(h issues.Host, repo string, iter int) (Plan, error)`, with `Plan{Packages []msg.Package, Blockers map[string][]string}`. | The card's `where`; the Work queue owns the plan view. | A hub value now: WQ5.1 writes `work/packages` from it. |
| R2 | The state table above, in Go, with the cockpit's old names (`se:accepted`). | DEC18: the issues are the plan; the cockpit is the person's view of it. | Own labels. |
| R3 | `issues.Issue` gets `Assignees []string`; the forge door fills it from the issue's `assignees`. | The taker is the assignee (DEC18). | A taker label. |
| R4 | Blockers come from `Blockers(repo, number)` (the forge door has it), only for issues whose `BlockedBy` count is above 0, each call with its ETag. | Most packages have none; a 304 costs no rate. | One call per issue always. |
| R5 | `since` (the age in the state) comes from the issue's `updated_at` when the state label is the last change; else it stays empty. | The label events cost one call per issue; the age is a nice-to-have of WQ5.1. | The events API for every issue. |
| R6 | The consistency test loads the cockpit's item-checks code, as `check.cjs` does, and compares its `states()` of each fake issue with the Go reader's. It skips with a note when `node` is missing. | One protocol, two readers: a test keeps them equal. | Trust that both are right. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Read the plan | WQ5.1, WQ3 (Go) | `plan.Read(host, repo, iter)` | repository, iteration | `Plan`, or a refusal (no token, the forge refused) |
| Issues | the reader | `issues.Host.List(repo, labels)`, `Blockers(repo, n)` (forge door, VC3.1) | labels `se:package`, `se:iter-<n>` | `[]issues.Issue` with `Assignees` |

## Tests

- T1 `TestPlanOfTenRoundTrips` (card): IS1.1 publishes a cut of ten packages with links into the fake host; the
  reader gives the same ten IDs, titles and blocker links.
- T2 `TestStatesFromLabels`: each row of the state table, on the fake host.
- T3 `TestReadyNeedsNoOpenBlocker`: a package with a closed blocker is `ready`, one with an open blocker `planned`.
- T4 `TestTakerFromAssignee`: the assignee is the taker.
- T5 `TestSameStatesAsTheCockpit`: the cockpit's item-checks code and the reader give the same state label for each
  issue.
- T6 `TestUnchangedPlanCostsNoRate`: a second read of an unchanged plan sends only conditional requests that get 304.

## Open

- `backlogged` has no label in the cockpit's protocol yet; WQ7.4 adds the backlog act. → mb-89/SE#2581

- P1: one state table in two copies (Go, cockpit), kept equal by T5. → mb-89/SE#2581
