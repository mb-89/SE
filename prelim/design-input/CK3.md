---
id: CK3
title: Test selection on the Go test cache
status: preliminary
element: Checks
serves: [F29, F26.b, F26.c, C6, DEC-8f, DEC-8g, DEC22]
in: [CK1]
review: SE agent
---
# CK3 Test selection on the Go test cache

## Bottom line

Today's test tool (`se/internal/testsel`) selects affected tests per language (Go, pytest, jest) and keeps results per
tree in `.se/results/`. This package moves Go selection onto Go's own test cache (DEC-8f), adds the contract layer
(DEC-8g: users of a part are unaffected while its contract tests keep their results), and publishes `result`
messages and the affected-test and flaky findings the push rule needs.

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | For Go, run `go test -json` on the packages the change reaches (from `go list -deps` over the changed files) and let Go's cache skip unchanged ones; a cached pass counts as a pass for its inputs | DEC-8f; Go already proves "unchanged inputs, same result" | SE's own result store for Go |
| D2 | Contract layer: each element's contract tests (MSG1 kit) are tagged; when a part's contract tests keep their results, packages that only use the part through its contract are not affected | DEC-8g, F29.c, DEC22 tripwire (selection misses a test) | Run every user of a changed part |
| D3 | Findings: a test the change reaches that has not passed since is an error (F26.b); a test with two results on unchanged inputs is an error (F26.c) | F26 | Warnings only |
| D4 | pytest and jest keep today's adapters; results for them stay in local state outside the repository | Only Go has a cache to lean on; nothing else changes now | Port them now |
| D5 | Suite-only tests (C6: end-to-end, timed, judged) are never selected during work; they run in the release suite | C6 | Select them like others |

## Open points

1. **DEC22's tripwire.** A selector that misses an affected test. Proposal: the release suite runs everything and
   compares; a test that fails there but was "unaffected" during work is a critical finding and a retro item.

## What this package covers

Declared: `Select(changed)`, `Run(selection)`, `result` messages, findings tst-001 to tst-003. Reused: the programs
port (runs `go`), the version control port (changed files), Checks' findings (CK1).

## Settled inputs

F29 (a to d), F26.b, F26.c, C6, DEC-8f, DEC-8g, DEC22, today's `se/internal/testsel/` (adapters, `.se/results/`,
suite-only marks, progress).

## Story

A worker changes one file in `internal/items`. `se test` runs the items package and its two direct users; the
settings package uses items only through its contract, whose tests pass unchanged, so it is skipped. The push rule
sees every affected test passed.

## Example

```
$ se test
changed: se/internal/items/index.go
run: se/internal/items (12 tests), se/internal/work/state (8 tests)
skipped by contract: se/internal/settings (items contract unchanged)
cached: 31 packages
result: 20 passed, 0 failed
```

## Goals and non-goals

- G1: after a one-file change only the reached packages run; the rest come from the cache.
- G2: a changed contract result runs the users; an unchanged one skips them.
- G3: a flaky test and an affected test without a pass are error findings.
- Non-goals: other languages' adapters; the release suite (CK5).

## How

`se/internal/testsel/` keeps its shape; the Go adapter changes; contract tags are a build tag or a file name rule
(`*_contract_test.go`).

## Test plan

G1, G2 on a small sample Go module in test data with a fake programs port that plays recorded `go test -json`
output. G3: recorded outputs with two different results for one input hash.

## Builds on

- **se1 internal/testsel.** Test selection for Go, pytest and jest.
- **quack5 src/imports.** The import check (tests may not sleep).

## Sources

F26, F29, C6, DEC-8f, DEC-8g, DEC22, `se/internal/testsel/`.
