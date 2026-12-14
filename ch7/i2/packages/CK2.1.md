---
id: CK2.1
title: Design branch
group: CK2
serves: [F31.a, DEC-8e]
in: [IT1.4]
where: [se/internal/checks/trace/design.go]
---
# CK2.1 Design branch

For the person:

- SE builds the trace by itself from what exists; nobody writes link tables (DEC-8e). An element says which
  requirements it serves; a code region belongs to an element through one map file; a test names the
  requirements it checks in its doc comment.
- The trace shows per requirement what serves it, and marks the gaps: a requirement nothing serves, an element that
  serves nothing, and code that belongs to no element (orphans).
- An open change request makes every item downstream of what it touches "suspect" until it closes. A backlogged
  item clips its branch, so its downstream is not reported as missing.
- It replaces `tools/trace.py`: on this repository's data it gives the same gaps, line for line.
- Left out: tracing through the Go import graph (a later step of DEC-8e), and the trace page (PG9).
- Rejected: links from Git history (they blur when code moves), quack's suspect fields written by hand.

## What the package does

It derives the design branch of the trace (requirement ← function or element ← option or code region; test →
requirement) and writes `trace/current`: links, orphans, suspects and clipped branches. It ports `tools/trace.py`'s
rules and adds the code-region and test links.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | Package `se/internal/checks/trace`, `design.go`: `Derive(nodes) msg.Trace` over a plain node list (`id`, `kind`, `traces`, `state`, `touches`). Readers build the nodes: items (from `items/changed`), the code map, and test doc comments. | One engine, several sources; the engine is pure and in memory. | One reader per layer inside the engine. |
| D2 | Item links come from front matter: `serves` (an element or function to requirements), `traces` (any item to upstream ids), and ids written inline in the body as `[[F12]]` links (IT1.4's index). | DEC-8e: derived from what exists; the prelim CK2 out: "ids written inline are read too". | Link tables. |
| D3 | Code regions: one map file `trace.yaml` at the project root, path patterns to element ids. A Go or test file in no pattern is an orphan. In SE's repository the map is written from the cards' `where` once, then kept by hand. | DEC-8e names "a map file". | Comments in every file: many places to forget. |
| D4 | Tests: a doc comment line `// Serves: F12, Q5.b` above a test function links the test to those ids. | DEC-8e names test doc comments. | Test names that encode ids: unreadable names. |
| D5 | Suspects: an open change request (VC2.4, `state: open`) with `touches: [F12]` makes each item that traces to F12, directly or through others, a suspect of F12 until the request closes. | F37.c: mark as suspect each later item that traces to a changed item. Derived from the records, not from hand-set fields. | Compare commit times: a reformat makes everything suspect. Quack's suspect fields (DEC-8e rejected 8.20). |
| D6 | Clipped: an item in `state: backlogged` clips its branch: items below it are listed under `clipped`, and no "nothing serves it" gap is reported for them. A link into a clipped branch is a missing-reference error (prelim CK2 test). | F53.b, F53.c. | Report every backlogged branch as gaps. |
| D7 | Parity: a test reads the inputs `tools/trace.py` reads in this repository (`ch4/ch3.json`, `ch4/functions.json`, `ch4/options_own.json`, the hand map) through a small adapter in the test, and compares SE's gap lines with the script's printed lines (recorded once as `testdata/trace-py.txt`). | The card's test. The script then goes (standing rule: Python is throw-away). | Run Python in the test: a second language in SE's tests. |
| D8 | `trace/current` is written after each `items/changed` (the Checks monitor of CK1.3 calls `Derive`), with `findings/checks` entries for orphans (`trace.orphan`, warning) and broken links into clipped branches (`trace.clipped`, error). | One trace, kept current; the gaps become findings the push verdict sees. | A trace only on request: the status bar's S count would be stale. |
| D9 | Fixtures: `item/f12-with-two-suspects.yaml` and `item/project-with-cr-4-at-chapter-3.yaml`, recorded from the contract examples. | The contract names them. | |

## Ports and message types

- Writes `trace/current` (`trace`); reads `items/changed` (`item`). Types `msg.Trace`, `msg.Item`, `msg.Finding`.

## Tests

Contract (`se/internal/checks/trace/contract_test.go`, instance `checks`): writes "F12 has 2 suspects" and "the
trace after CR-4"; the default; every written message meets the invariant.

Element (`se/internal/checks/trace/design_test.go`):

- T-1 `TestSameMarksAsTracePy` (the card): the gap lines equal `testdata/trace-py.txt`.
- T-2 `TestInlineIdFound`.
- T-3 `TestOpenRequestMakesDownstreamSuspect` and `TestClosedRequestClearsSuspects`.
- T-4 `TestBackloggedClipsBranch` and `TestLinkIntoClippedBranchIsError`.
- T-5 `TestCodeOutsideMapIsOrphan` and `TestTestCommentLinks`.
