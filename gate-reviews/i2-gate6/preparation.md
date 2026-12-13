# Gate 6, iteration 2: preparation (the author's own pass)

Chapter 6 sits on the main board (chapter 6, RAID register, Methods page). `board-export/work.md` exports it, with
the step models of 6.1 to 6.9 (the per-step tables near the end). The work products are in `stories/`, `ch6/i2/`
and `ch5/i2/records.md` (DEC-U1 to DEC-U36).

The gate's target: the outside interfaces (the stories' usage), the contracts between elements, the work packages,
their verification, the integration tests, the work plan, and the red state of every test.

## Every step has every output its step model names (F61.i)

| Step | Output the step model names | Where | Ok |
|---|---|---|---|
| 6.1 | Each story with its usage: the acceptance tests | `stories/` (15 stories; Stories 13 and 14 are backlogged and have no file); `usage61.py`: 77 rows, 76 usages, 4 in prose, 0 errors | ok |
| 6.1 | The outside interfaces: commands, agent tools, page actions | `stories/README.md` (rules of the walk); `contracts/contracts.cue` (37 requests with their callers) | ok |
| 6.1 | The design changes with their reasons; new spikes | `records.md` DEC-U1 to DEC-U15; SP6, SP7 | ok |
| 6.2 | The findings, each fed forward or with its reason | `ch6/i2/consistency.md`: 25 findings, each with a disposition | ok |
| 6.2 | The tools at exit 0 | See "Tools" below | ok |
| 6.3 | One contract per message type, with its examples | `contracts/contracts.cue`: 57 names, 94 examples, 14 error cases | ok |
| 6.3 | The ports per element and the wiring file | `contracts/ports.yaml`, `contracts/wiring.yaml` | ok |
| 6.3 | The contract tests per element | `contracts.md`: 558 tests and 105 always-on checks per instance; 663 placed on packages | ok |
| 6.3 | The tool report | `contracts63.py`: 0 errors, 0 warnings; read by a fresh session (`review63.md`, 30 findings, each disposed) | ok |
| 6.4 | The packages, each with its prepared card and no design input | `packages.yaml`, `packages.md`: 237 packages in 86 groups, 22 trivial | ok |
| 6.4 | The enabler packages and spikes | 64 in the enabler phase, 12 spikes (`packages.md`) | ok |
| 6.5 | Per package: the sentences and contract tests it must pass | `verification.md`: 252 sentences; 663 contract tests on 90 packages | ok |
| 6.5 | The sentences that span unordered packages | `verification.md`: 37 to 6.6 | ok |
| 6.6 | The integration tests, each naming its words and the packages it needs | `integration.yaml`, `integration.md`: 37 tests (35 test, 1 suite, 1 judged) | ok |
| 6.6 | The change requests from the read | `integration-read.md`: 4, each disposed (3 applied, 1 dropped with its reason) | ok |
| 6.7 | The packages in streams, scheduled | `streams.yaml`, `plan.md`: 6 streams, 118 sync points, 79 rounds on 3 workers | ok |
| 6.7 | The green points: the only milestones | `plan.md`: 52 (37 integration, 15 story) | ok |
| 6.7 | The projection against the deadline (F58.b); the baseline of the progress map | `plan.md`, in rounds until measured times exist (DEC-U35) | ok |
| 6.8 | Every test red, each with its reason | `red.md`: 52 tests, each red at the red run (AT1.3) with its reason | ok, concept form |
| 6.8 | The tests that failed for a wrong reason, fixed | IT23, IT28, IT35 rewritten to need the built system (DEC-U36) | ok |
| 6.9 | Passes when, each item with a link to its evidence | this file | ok |

6.8 is in concept form: no code exists, so `red68.py` checks the plan, not a run. The real red run is AT1.3, in
chapter 7, with the iteration 1 red mode and can-fail mode (DEC-U36).

## Passes when, with evidence

- **Every step above has its inputs and its outputs.** The table above.
- **Each story row has its usage and expected result, and runs through the runner (tool).** `usage61.py`: each row
  has a usage under its own text, and each block has an `# expect:` line. Four usages are prose: SE acts on its own
  (Work as usual; Let a worker finish its package; Read what SE says) or you act outside SE (the Teams invite). The
  runner does not exist yet: AT1.2 makes runner cases from these blocks. So "runs through the runner" is met by the
  plan, not by a run.
- **The consistency check ran, tools first; each finding is fed forward or has its reason.** `consistency.md`,
  section "Disposition".
- **Each message type has one owner, a version and examples; both sides agree, and no contract runs past the hub
  (tool).** `contracts63.py`: `cue vet` and the static checks pass; one responder per request, one writer per value;
  every port bound in `wiring.yaml`.
- **Each package names its element, its files, what it serves and its contracts.** `cut64.py` requires the fields
  and refuses a wrong trivial mark; 0 errors.
- **Each verification sentence sits at one level: a package, a story acceptance test or an integration test; none at
  two (tool).** `verify65.py` places each sentence once; `it66.py` checks that each 6.6 sentence has exactly one test.
- **Each package is in the plan with its stream and reviewer; each integration test has a green point; the person
  blessed the plan.** `plan67.py`: every package in one stream; 52 green points. The person blessed the plan (DEC-U35).
  Since the bless, six packages were added: the acceptance runner AT1.1 to AT1.5 (6.8, DEC-U36) and the push time
  spike SP11 (Gate 5 hand-on, R22). The person confirmed that the plan bless covers them (DEC-U36).
- **Every test is red for the right reason (tool).** `red68.py`: each test turns green at a package after its case
  exists; at the red run each answers "no responder" or "not implemented"; each integration test has a part that
  fails if SE does nothing. Seeded faults (a test whose then only says "unchanged"; a cases round after the green
  points) are caught.
- **Every note has a disposition (F61.g); trace, cases, RAID, reuse and plan exit 0 (tools).** See "Tools" and the
  dispositions below. The session's own notes are private (C62-1); none is open.

## Tools

Each exits 0 on branch `claude/happy-tesla-va0d5i`:

| Tool | Result |
|---|---|
| `ch5/i2/fit/trace56.py` | not reached: none; facet link errors: none |
| `ch5/i2/fit/cases56.py` | no element without a case |
| `tools/raid.py check board-export/work.md` | ok |
| `prelim/reuse.py`, `prelim/plan.py` | ok (the preliminary plan; `plan67.py` replaces it) |
| `ch6/i2/usage61.py` | 77 rows, 76 usages, 4 in prose, 0 errors |
| `ch6/i2/contracts63.py` | 0 errors, 0 warnings; 558 tests |
| `ch6/i2/cut64.py` | 237 packages, 0 errors, 0 warnings |
| `ch6/i2/verify65.py` | 252 sentences, 0 errors |
| `ch6/i2/it66.py` | 37 of 37 sentences, 0 errors |
| `ch6/i2/plan67.py` | 6 streams, 52 green points, 0 errors |
| `ch6/i2/red68.py` | 52 tests red with a reason; 37 of 37 can fail; 0 errors |

`contracts63.py` needs CUE v0.13.2 (`go install cuelang.org/go/cmd/cue@v0.13.2`).

## Points carried into chapter 6, each with its state

| Point | State |
|---|---|
| Gate 5: Git inside SE's process against one kept Git process | Spike SP10 (DEC-U31). |
| Gate 5: measure Go's test cache and Vale on a managed machine, then split the Q2 budgets (R22) | Spike SP11, added in this preparation. |
| Gate 5: the pre-push hook reuses the merge step's verdict (R22 fallback) | PS3.3 (tracked pre-push hook); the fallback stays in R22 until SP11 measures. |
| 6.1: rename the element Explain to Help | Done in 6.3; the ID is kept. |
| 6.1: `se checkpoint` in no story | Story 2 uses it; RG1 and VC2 build it. |
| 6.1: `prelim/acceptance.md` | Replaced by 6.1, 6.5 and 6.6; removed in this preparation. |
| 6.1: F61.f and F37.e (delta review at each gate) | Package PS5.4. |
| 6.3: R63-4, R63-12 to R63-15, R63-30 | DEC-U31. |
| 6.3: Undo and the call listener | Story 15 and DEC-U32. |
| Backlog: chapter 4 still uses the old banned names | Backlog card; chapter 4 is gated history. |

## Notes of the Gate 5 review, each with its state

| Note | State |
|---|---|
| GN5-1 A test selector per language, or a stated scope for Q2 | Closed by DEC25 and CK3.1; the scope for other languages is an open point on CK3.1. |
| GN5-2 The name and grouping of Work queue | Closed by R63-4 (DEC-U31): the Work queue is cut into WQ1 to WQ7. |
| GN5-3 ACP locally and in a project thread; the harness hooks under ACP | Spike SP12, before AB2.2. |
| GN5-4 Open row questions | Each is an open point on its card: WQ1.1 (uncommitted edits, the lock file), CK3.1 (suites that are not Go), BM1.1 (a container engine), AB2.3 (an effort unit per harness). |
| GN5-5 15 fitness test candidates; Q12 waits on D1 and DEC15 | Carried to chapter 7. |
| GN5-6 The ad hoc scripts | Carried to the retro (see the last section). |
| GN5-7 3e "ACP session stream" outside the box | Carried to the retro. |

## Fixed in preparation

- Three usage headings no longer matched their story rows (Story 1 "Run it", Story 3.1 twice, Story 7 "Let a
  session end"); each now carries its row's text.
- The board's Gate 6 criterion named an estimate per package; it now says "its stream and reviewer (no estimate,
  DEC-U26)".
- The 6.8 step model now names the runner's red mode and the concept check before the runner exists.

## Ad hoc scripts this chapter committed (F54.e, for the retro under F22.i)

`ch6/i2/usage61.py`, `contracts63.py`, `cut64.py`, `verify65.py`, `it66.py`, `plan67.py`, `red68.py`. Each has
its Go replacement in the cut (AT1.2, AT1.3, AT1.4, PL1). The retro decides: tool, frozen evidence, or drop.

## After the review

The review (`report.md`) proposed: passed, once the fixes are made. Each finding and its disposition is in
`answers.md`; the changes are DEC-U37. The counts above are after the fixes.
