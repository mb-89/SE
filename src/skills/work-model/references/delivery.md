# Delivery

Where delivered work lands: the integration branch, its one acceptance, the release kind and the suite at a moved pin. Part of the [work model](../SKILL.md).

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
[Landing on main](../../../../docs/settings.md#landing-on-main) says.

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
- [Without gh](without-gh.md#without-gh) the same order holds: `sync`, the check, then `push`.

### One acceptance

One function decides whether a tree is acceptable on the integration branch: `acceptance` in
`<se>/scripts/work_tickets.py`. `deliver`, every `push`, se's pre-push hook (`work_tickets.py
verified`), `integrate` and CI's `check` job (`work_tickets.py accept`) call it unchanged, so a
branch that would fail at landing fails before it leaves the machine, and its worker fixes it.

- A tree is acceptable where a passing suite and, unless `se.toml` sets `public_check = false`,
  a passing public check are recorded on exactly it.
- The suite is `work_tickets.py suite`: the checks of the tree that are no tests (`se.toml`
  `[tests.checks]`), then the complete suite and the suites beside it, the Go tests among them.
  It records its verdict on the tree of the commit it ran on, where the checkout holds exactly
  that commit; a failure records a failure, and a suite over its
  [budget](../../../../docs/tests.md#test-budget) passes, its time recorded.
- `se public-check --rev <commit>` records its verdict on that commit's tree; `push` runs it.
- Every branch is held to it: a work branch, a landing branch and the integration branch alike.
  The refusal names the commit, each missing verdict and its remedy; nothing is pushed.
- `deliver` runs what the tree misses after it merges the newest integration branch
  (`accept --run`): a check that passed on exactly that tree runs no second time.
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
the verdict, through the same landing ([docs/tests.md "Landing without CI"](../../../../docs/tests.md#landing-without-ci)).

- The mode is chosen once, by that setting; se never infers it from the host's answer, and with
  it off every landing waits for `check` as above.
- `integrate` runs the complete suite, the project's checks and the public check on exactly the
  tree it lands, then writes the commit status `se integrator verdict` on that commit through the
  host's API: the tree, the suite's hash and the result. It lands, by squash or fast-forward,
  only once that status is accepted.
- Only the integrator's account may write it, and only a success for exactly that tree and suite
  hash is accepted; `verified` and `push` accept it for the integration branch the same way.

## Release kind

A release's kind follows what changed, never the branch name: the worker declares it in the field
report's "Release kind" (patch, minor or major, with a one-line reason), and
[releases](../../../../docs/settings.md#project-settings) bump by it. `field-report --draft` only proposes a
kind, which the worker keeps or replaces by what changed.

- **Breaking means major**, as Semantic Versioning 2.0.0 (item 8) defines it: removing or
  renaming a public command, option, field or format, or making an optional field required,
  breaks what depends on it.
- **Below 1.0.0, breaking means minor**, as its item 4 allows: while `se.toml`'s
  `[project] version` (or `release.toml`'s, where it owns the version) is 0.y.z, a breaking
  change raises y, and only the person sets 1.0.0, by hand.
- **The check**: such a report lists each as a `**Breaking:**` line under "Removed behaviour", and
  `field-report --check` refuses it, or a work issue whose "Package kind" says "breaking", as
  patch or minor. Below 1.0.0 it refuses only patch.
- **Public** is what a user of the project relies on: its command-line interfaces, its file formats
  and schemas, and its documented module APIs.
- Otherwise new behaviour is minor and a fix that changes no public interface is patch.
- **Every way in states the kind, and nothing defaults it**: nothing lands on the integration
  branch without stating its kind, whichever way it is merged.
  - A work pull request states it in its field report's Release kind; a landing pull request
    (`integrate`) and a release pull request (`release`) in a `Release-kind: <patch|minor|major>`
    line of their descriptions; the merge itself in its message's one `Release-kind:` trailer.
  - CI's required `check` refuses a pull request into the integration branch whose description
    states none, naming the line to add (`se delivery pr-issues --release-kind`, through SE's
    own action `release-kind`), so GitHub's merge button cannot land it either; a project's own CI
    runs no SE check, so there `integrate` is the one that writes and states the kind.
  - SE's hook judges every merge call against the template `merge-message`, a call without a
    message as the description GitHub takes (the template gate, components/template's package doc, Merges).
  - A landing whose kind is major is refused unless its tree holds the upgrade guide's section for
    the next major version, naming the section to write; `release` refuses the same.
  - No command defaults a kind: `release` refuses an integration that states none and takes a kind
    for it only from `release --kind`, stated with its reason.
- **A change to these rules declares its own kind**: a package that changes how release kinds are
  derived states its kind in its work issue's "Package kind", because its integration runs under
  the rules it replaces (SE#792 was major by its own new rule, but the old `release-trailer` would
  have released it as a patch).

## Suite at a moved pin

When the acceptance names the complete suite and a dependency pin moves, the suite runs at the new
pin before the change, so failures that exist already are told apart from the change's own.
