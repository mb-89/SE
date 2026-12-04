---
name: delivery-integration-branch
description: 'delivery: Integration branch.'
---

## Integration branch

The integration branch is the one branch the integrator writes and every worker branches from,
merges and opens its pull request against. It is `main` unless the project names another in
`se.toml`, for example while an older process still lives on `main`:

```toml
[project]
integration_branch = "next"
```

`work_tickets.py` reads it from there for `sync`, `start`, `deliver`, `guard` and `integrate`;
`integrate` refuses a main checkout that is not on it. Below, `main` means the integration branch.
Nothing is pushed to it directly: `integrate` lands each integration as a squash pull request that
waits for the required check `check`, as the README's
[Landing on main](../../../docs/settings.md#landing-on-main) says.

Every pull request into the integration branch identifies its work, so no work is done outside the
issues dispatch reads or an explicitly authorized issue-free delivery:

- Its description names at least one issue of the repository that is open and labelled `work`,
  with `Refs`, `Closes` or `Fixes` and `#<n>` or the issue's URL; it may name several.
- An authorized fix with no work issue instead has the exact first line `Work issue: none,
  authorized fix` and the same declaration in its field report header. This is the only issue-free
  exception; its report is checked without issue-based acceptance items.
- A landing pull request passes by its `Lands <work pull request>` line, where that work pull
  request's description names its work issue or explicitly declares the authorized fix.
- The repository owner's own pull request labelled `housekeeping` is exempt.
- The job `check` enforces it with the se binary's `se delivery pr-issues`, through the Actions
  token.
- `se delivery pr-issues` is the one parser of how a description names its issue: the job's
  field-report step reads the work issue from the description's first line with it, so both accept
  the short and the full form, or the exact authorized-fix declaration.

A delivery is against current main: with several workers in parallel each landing makes the other
branches stale, and against the new main a stale branch reads to `integrate`'s guard as deleting
what landed.

- `deliver` first merges the newest integration branch, then checks the field report and runs the
  guard against the merge, and only then pushes.
- A conflict stops it before any push, naming the conflicting files.
- [Without gh](../without-gh/01-without-gh.md) the same order holds: `sync`, the check, then `push`.

### One acceptance

One function decides whether a tree is acceptable on the integration branch: `Acceptance` in
`components/delivery/acceptance.go`. `deliver`, every `push`, se's pre-push hook (`work_tickets.py
verified`), `integrate` and CI's `check` job (`work_tickets.py accept`) call it unchanged, so a
branch that would fail at landing fails before it leaves the machine, and its worker fixes it.

- A tree is acceptable where a passing suite and, unless `se.toml` sets `public_check = false`,
  a passing public check are recorded on exactly it.
- The suite is `work_tickets.py suite`: the checks of the tree that are no tests (`se.toml`
  `[tests.checks]`), then the impact-selected tests and suites beside them, the Go tests among them.
  It records its verdict on the tree of the commit it ran on, where the checkout holds exactly
  that commit; a failure records a failure, and a suite over its
  [budget](../../../docs/tests.md#test-budget) passes, its time recorded.
- `se public-check --rev <commit>` records its verdict on that commit's tree; `push` runs it.
- Every branch is held to it: a work branch, a landing branch and the integration branch alike.
  The refusal names the commit, each missing verdict and its remedy; nothing is pushed.
- `deliver` and `push` never run the suite: a push takes seconds. Both refuse a work branch
  without a passing suite verdict before their other gates, naming `work_tickets.py suite
  --worktree <checkout>`; after a merge they check the merged tree again. `deliver` runs only the
  public check it misses. An integration-branch push keeps its accepted-status exception.
  `accept --run` runs whatever the tree misses, the suite among them.
- `integrate` runs the suite on the landing branch and refuses to push it without both verdicts,
  and reads the squash commit back only with that tree.
- CI's `check` job runs the suite and then `accept` on the tree it checked: the safety net.
- No check runs only in CI: `deliver` and `integrate` run each check of CI's `check` job too,
  the API-surface proof and the issue rule among them, before the suite. `work_tickets.py`
  `CI_CHECKS` lists each of the job's steps with how both commands run it, or why it checks no
  tree a checkout runs, and a test fails on a step it lacks.
- The release commit (only the version and what `release_build` regenerates) carries its parent's
  suite verdict.
- There is no bypass: an emergency push runs `suite` like any other.
- The verdicts live in the repository's git directory (`se-verdicts/`, `<se>/scripts/verdicts.py`),
  shared by its worktrees.

### Land without CI

Where the host gives a repository no runners, nothing can wait for `check`. There, and only where
se.toml on the integration branch sets `[tests] ci = false`, the integrator's own complete run is
the verdict, through the same landing ([docs/tests.md "Landing without CI"](../../../docs/tests.md#landing-without-ci)).

- The mode is chosen once, by that setting; se never infers it from the host's answer, and with
  it off every landing waits for `check` as above.
- `integrate` runs the impact-selected suite, the project's checks and the public check on exactly the
  tree it lands, then writes the commit status `se integrator verdict` on that commit through the
  host's API: the tree, the suite's hash and the result. It lands, by squash or fast-forward,
  only once that status is accepted.
- Only the integrator's account may write it, and only a success for exactly that tree and suite
  hash is accepted; `verified` and `push` accept it for the integration branch the same way.
