---
id: CS1
title: Every card in shape
kind: chore
in: []
where: [ch6/i2/packages.yaml, ch6/i2/verify65.py, the card writer]
estimate_min: 90
---
## Versions

| Version | Event | What changed |
|---|---|---|
| v1 | Card | From DEC-U68: no grandfathering for estimates. (CS1; PL1 is the plan-tool group.) |
| v2 | Design implemented | Built; the Red and Output sections are new. |
| v3 | Changed after a note | A package is done when its file has `## Design output` (DEC-U80). |

# CS1 Every card in shape

**Outcome:** Every open item passes the cockpit's checks, so the Problems list shows real problems only.

## For the person

- About 100 open items have no `estimate_min`: all plan cards and most sandbox outputs. Plan cards also use the old "For the person:" line and have no Outcome sentence.
- CS1 gives every package in `packages.yaml` an `estimate_min`. `verify65.py` refuses a package without one, so the plan cannot lose it again.
- The card writer puts the estimate in the front matter, an Outcome sentence and `## For the person`. All cards are written again from the plan.
- Waiting outputs without an estimate get one in their body before you answer them. Accepted ones close at merge.
- No old card format stays readable (DEC-U52, DEC-U66).

## Output

### For the person

- Outcome reached in the repository, not yet on GitHub. Every one of the 255 packages in `packages.yaml` now has an `estimate_min`. The 238 new ones are my own guesses from each card.
- `verify65.py` now refuses a package without a positive `estimate_min`, a duplicate package id and a duplicate group id. Before, a duplicate was lost without a word.
- `tools/cards.py` is now the card writer. Each body has the front matter with the estimate, the versions list, an `**Outcome:**` sentence and `## For the person`. It only prints by default; `--go` writes.
- Choice: the writer rewrites only open plan cards that no worker took (no state label). A worker's body is never rewritten; the writer lists one without an estimate. Rejected: inserting the estimate into a worker's body.
- Choice: a package counts as done only when its file has a `## Design output` heading (DEC-U80). The old script closed any package with a design input file. Until PS2.6 renames the headings, no package counts as done.
- Risk: the writer has not run against GitHub. The integrator runs the dry run first, then `--go`.

### What was built

| Where | What |
|---|---|
| `ch6/i2/packages.yaml` | `estimate_min` on all 255 packages; the field list names it; the comment "No time estimates (DEC-U26)" is gone. |
| `ch6/i2/verify65.py` | `load_plan(text)` reads the plan with a loader that keeps repeated keys and returns the errors. The script body is now `main()`, with the same output. |
| `ch6/i2/test_verify65.py` | 7 tests: a good plan, a missing or bad estimate, a duplicate id in one group and in two groups, a duplicate group, the real plan. |
| `tools/cards.py` | The card writer: `load_plan` (through `verify65.load_plan`), `card_body`, `shape_problems`, `changes`, `main` with `--go`, `--show`, `--ref`, `--plan`, `--packages-dir`, `--date`. GitHub goes through one injected `gh` function. |
| `tools/test_cards.py` | 11 tests against a fake GitHub: the cockpit shape of every body, done only with `## Design output`, the YAML front matter, an old card's problems, the refused plan, create, rewrite, note, no change on another day, versions kept, closed issues untouched, dry run writes nothing, `--go` writes. |
| `.gitignore` | `tools/made.json`, the writer's run log. |

Run the tests: `python3 -m unittest discover -s ch6/i2 -p 'test_*.py'` and `python3 -m unittest discover -s tools -p 'test_*.py'`.

### How the writer decides

| Issue for the package | What the writer does |
|---|---|
| none | creates it with `se:package`, `se:iter-2`; closed with `se:accepted` when done |
| open, no state label | writes the body again when the card changed or the body is not in shape; old version rows stay, one row is added |
| open, with a state label | never writes; lists it when its body has no `estimate_min` |
| closed | never touches it |

Then it links each open issue to the open issues it waits on ("blocked by"), as the old script did. A body that differs only in its versions list counts as unchanged, so a second run on another day changes nothing.

### Red

- `test_refuses_a_package_without_estimate`: `AssertionError: Lists differ: [] != ['AA1.2: no estimate_min (DEC-U68)']`
- `test_refuses_an_estimate_that_is_not_a_positive_number`: `AssertionError: Lists differ: [] != ['AA1.2: no estimate_min (DEC-U68)']`
- `test_refuses_a_duplicate_id_in_one_group`: `AssertionError: 'AA1.1: duplicate package id' not found in []`
- `test_refuses_a_duplicate_id_in_two_groups`: `AssertionError: 'AA1.2: duplicate package id' not found in []`
- `test_refuses_a_duplicate_group_id`: `AssertionError: 'AA1: duplicate group id' not found in []`
- `test_cards` (all 10): `ImportError: Failed to import test module: test_cards` from `CalledProcessError: ... git ... show origin/claude/happy-tesla-va0d5i-night:ch6/i2/packages.yaml`. The old script ran at import and read the integration branch; it had no functions to test. The test run had no `gh` on its path, so nothing reached GitHub.
- `test_done_only_with_a_design_output` (after DEC-U80): `AssertionError: False is not true`; the writer still read `## Output`.
- After verify65 had the checks, `test_the_real_plan_passes` failed with 238 `no estimate_min` lines, as expected, until the estimates were in.

### Differences from the design input

- The writer is Python, in `tools/`, as the card names it; the brief says Go only. The plan tool PL1 replaces it, like `verify65.py`.
- A duplicate group id is refused too; the design input named only package ids.
- The card bodies keep the four-column versions list of the cockpit protocol (with the date); the date is a parameter, so the tests read no clock.
- The Outcome sentence of a plan card is the card's `do` sentence. A worker writes the real Outcome in the design input.

### Findings for later packages

- `cut64.py` still writes "No time estimates (DEC-U26)" into `packages.md`, and it reports 2 errors on the current plan that CS1 did not cause (`DEP2: not named after its group ST1`, `CP1 is not of kind page`). For PL1.
- `cut64.py` refuses a duplicate key by an exception; `verify65.py` now lists it as an error. PL1 should take one reader.
- The shape check in `tools/test_cards.py` copies the cockpit's regular expressions. A change in `cockpit.html` does not fail it. For CP1 or PL1: one shared check.
- This file keeps its `## Output` heading. PS2.6 renames the headings of all package files at the same time (DEC-U80).
- Old version rows with three columns are dropped at a rewrite (DEC-U66: no reader for an old format); the new row number counts only the kept rows.

### Time

- **Work:** 7 (estimates from 238 cards, verify65 checks, the writer, the tests, the output)
- **Overhead:** 7 (reading the brief, cockpit and scripts; merging the base twice; waiting for the Go tests; the report)
- **Lost:** 1 (a test fake sent POST as GET; a refused commit option; a merge conflict on the changed cards, twice)
