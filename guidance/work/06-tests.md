---
name: work-tests
description: 'The work model: Tests.'
---

## Tests

This section is the one statement of how tests are written
([tst-002](../rules/tst/tst-002.md), fast tests); work
issues point here and never restate it. The project's suite and its time budget are `[tests]` in
`se.toml` ([Test budget](../../docs/tests.md#test-budget)), which the integration gate records as advice.

Where CI runs the suite in shards (`[tests] shards`), the limit is each shard's, and a local run
of the whole suite is judged against the shards times it; otherwise it is the whole suite's.

- Test a behaviour once, at the outermost interface (the command a person or role runs), on fakes;
  real outside services appear only in their own contract tests.
- Each outside thing has one door with a fake held to its contract
  ([des-004](../rules/des/des-004.md),
  [tst-001](../rules/tst/tst-001.md)): a test that needs git uses the git
  door's fake, never real git in temporary repositories (the project's `AGENTS.md` names both).
- No sleeping and no wall clock: time comes from an injected clock, waiting from an event.
- Tests run in parallel and share no state; fixtures are built once and reused.
- Browser checks are batched: one browser session serves every check of a run.
- A worker does not time the suite; the integrator's landing measures it against its budget
  ([Test budget](../../docs/tests.md#test-budget)). Each new test that takes over 2 s in the
  focused run is named in the field report's evidence with its reason.
- A field report names each test its branch deletes or renames under "Removed behaviour", as
  `integrate`'s landing guard reads them. A folder that moves with its tests to another repository
  is named once instead, `Moved: <folder> to <repository> at <commit>`, adding `as <path>` where
  the folder lands below the destination's root.
  - `<repository>` lies beside the checkout's origin, under the same owner; `<commit>` is a full
    or abbreviated commit id.
  - The guard fetches that commit and passes each deleted test the moved file holds there; one it
    lacks, one outside the folder, and every test of a destination it cannot fetch are named by
    name.
  - An authored-content file inside the folder is held the same way: each of its sentences the
    moved file holds there passes, and every other is named as `<path>: <sentence>`.
- A suite never mutates its checkout
  ([tst-006](../rules/tst/tst-006.md)): a test writes into
  its own temporary folder, and `suite` refuses a run that changed the checkout, naming each file.
- Leave the worktree alone while the complete suite runs: tests that read the checkout (the
  generated layouts, the references, the public check) would see an edit made mid-run and fail or
  pass on files the run never started with.
