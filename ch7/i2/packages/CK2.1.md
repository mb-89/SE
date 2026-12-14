---
id: CK2.1
title: Design branch
group: CK2
serves: [F31.a, DEC-8e]
in: [IT1.4]
where: [se/internal/checks/trace/design.go]
---
# CK2.1 Design branch

Output, for the person:

- Built: SE derives the design trace from items, code files and tests, and writes it as `trace/current`. Your three
  questions are answered below; in short: no map file, today's ids suffice, and it is a part of the Checks module.
- A code file names its element in one comment line, `// traces: CK2.1`. A file with no such line is an orphan (a
  warning). A line that names an id no item has is an error. No map file is built.
- Ids: SE uses today's ids. Nothing stops two items from having one id, and nothing hands out new ids. A proposal
  for a small id rule is under "Open" (O1). Your call.
- Parity: on this repository's concept data, SE gives the same marks as `tools/trace.py`, on the real data and on a
  seeded copy with 12 gaps. One difference was hidden by the script: the hand map names `f04`, which is no longer a
  function. SE would report it.
- Changed from the input: a backlogged item clips the items whose links all go into its branch. An item that also
  links elsewhere stays, and its link into the branch is the error. Else the "link in" error could never happen.
- Not yet live: nothing calls it on the hub until the Checks monitor (CK1.3) is built. Its trace findings then go
  into `findings/checks` with the other checks.

Design input, for the person:

- SE builds the trace by itself from what exists; nobody writes link tables (DEC-8e). An element says which
  requirements it serves; a code file names its element in one comment line, `// traces: <id>`; a test names the
  requirements it checks in its doc comment.
- No map file (your question): SE already reads the `traces:` comment line today (old rule trc-001). A file with no
  such line is an orphan (a warning). A line that names an id no item has is an error.
- Ids: SE uses today's ids (front matter `id`, else the file name). There is no id system yet: nothing makes new
  ids and nothing stops two items from having one id. CK2.1 does not need one now. A proposal is under "Open".
- At run time CK2.1 is a part of the Checks module on the hub, not a module of its own. It reads `items/changed`
  and writes `trace/current` and trace findings into `findings/checks`. Pages and Work read the trace.
- The trace shows per requirement what serves it, and marks the gaps: a requirement nothing serves, an element that
  serves nothing, and code that belongs to no element (orphans).
- An open change request makes every item downstream of what it touches "suspect" until it closes. A backlogged
  item clips its branch, so its downstream is not reported as missing.
- It replaces `tools/trace.py`: on this repository's data it gives the same marks.
- Left out: tracing through the Go import graph (a later step of DEC-8e), and the trace page (PG9).
- Rejected: a map file (a second place to keep), links from Git history (they blur when code moves), quack's
  suspect fields written by hand.

## Changes at bless

The person blessed the design input with three questions. The answers changed it as follows.

1. "Why a map file? Can the region not just name the ID of the element?" Yes. D3 now uses a comment line in the
   file, `traces: <id>`. SE's old trace rule (C30, `trc-001` in `se/internal/checks/rules.go`) reads this line
   already, so code that has it keeps working. DEC-8e names "a map file", but its binding sentence is "trace links
   are derived from what exists; nobody writes link tables". A map file is a link table in one place, so the
   comment line fits the record better. The map file `trace.yaml` is dropped.
2. "Maybe we need the unique ID system now." See "Ids" below. What exists is enough for CK2.1. A proposal for
   the person is under "Open" (O1).
3. "About interfaces: what will this be? A module? Where does it sit?" A new section "Interfaces" says it.

## What the package does

It derives the design branch of the trace (requirement ← function or element ← option or code file; test →
requirement) and writes `trace/current`: links, orphans, suspects and clipped branches. It ports `tools/trace.py`'s
rules and adds the code and test links.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | Package `se/internal/checks/trace`, `design.go`: `Derive(nodes) Result` over a plain node list (`id`, `kind`, `traces`, `state`, `touches`). Readers build the nodes: items (from `items/changed`), code files, and test doc comments. | One engine, several sources; the engine is pure and in memory. | One reader per layer inside the engine. |
| D2 | Item links come from front matter: `serves` (an element or function to requirements), `traces` (any item to upstream ids), and ids written inline in the body as `[[F12]]` links (IT1.4's index). | DEC-8e: derived from what exists; the prelim CK2 out: "ids written inline are read too". | Link tables. |
| D3 | Code: a comment line `traces: <id>, <id>` in a code or build file (`//`, `#`, `--` or `/*` comments) names the elements the file implements. The line covers the whole file. A code file with no such line is an orphan (`trace.orphan`, warning). A line that names an id no node has is an error (`trace.unknown`), with the file and the id. | The person's note at bless. SE reads this line today (C30, trc-001), so no file moves. One place to look: the file itself. | A map file `trace.yaml` from path patterns to ids: a second place to keep, a link table in all but name. Regions smaller than a file: no file holds two elements today (Open O2). |
| D4 | Tests: a doc comment line `// Serves: F12, Q5.b` above a test function links the test to those ids. | DEC-8e names test doc comments. | Test names that encode ids: unreadable names. |
| D5 | Suspects: an open change request (VC2.4, `state: open`) with `touches: [F12]` makes each item that traces to F12, directly or through others, a suspect of F12 until the request closes. | F37.c: mark as suspect each later item that traces to a changed item. Derived from the records, not from hand-set fields. | Compare commit times: a reformat makes everything suspect. Quack's suspect fields (DEC-8e rejected 8.20). |
| D6 | Clipped: an item in `state: backlogged` clips its branch: it, and each item whose links all go into the branch, are listed under `clipped`. No "nothing serves it" gap is reported for them, and a clipped item serves nothing. An item that links into the branch and also elsewhere stays; its link in is an error (`trace.clipped`; prelim CK2 test). A link out of the branch is ignored. | F53.b, F53.c; integration test IT11: "clips F12 and everything below it". | Report every backlogged branch as gaps. |
| D7 | Parity: a test reads the inputs `tools/trace.py` reads in this repository (`ch4/ch3.json`, `ch4/functions.json`, `ch4/step44.out.json`, `ch4/option_functions.json`, `ch4/criteria.json`), copied into `testdata/py/`, through a small adapter in the test. It compares SE's marks with the script's printed lines (recorded once in `testdata/trace-py.txt`). A second, seeded copy of the inputs has gaps of every kind, so the parity is not "0 gaps = 0 gaps". | The card's test. The script then goes (standing rule: Python is throw-away). | Run Python in the test: a second language in SE's tests. Read `ch4/` in place: the test would depend on files other work may change. |
| D8 | `Refresh` reads `items/changed`, derives, and `Publish` writes `trace/current`. The trace findings (`trace.orphan`, `trace.unknown`, `trace.clipped`) come back in the result: `findings/checks` has one writer, so the Checks monitor of CK1.3 adds them to its write. CK1.3 is not built yet, so this package gives the functions and their contract tests. | One trace, kept current; the findings reach the push verdict. | A trace only on request: the status bar's S count would be stale. |
| D9 | Fixtures: `item/f12-with-two-suspects.yaml` and `item/project-with-cr-4-at-chapter-3.yaml`, recorded from the contract examples. | The contract names them. | |

## Ids

What exists today:

- An item's id is its front matter `id`, else its file name without `.md` (IT1.1, `items.Entry.ID`).
- The link index finds a target by path, then by id, then by file name (IT1.4, `Index.resolve`). Two files with
  one name give `items.link-ambiguous` (IT1.5).
- Ids follow a prefix per kind by habit: requirement facets `F31.a`, `Q21.b`; decisions `DEC-8e`, `DEC-U46`;
  change requests `CR-4`; work packages `CK2.1`. `ch6/i2/cut64.py` checks the package ids of the cut.
- No record and no card plans an id system. Nothing hands out new ids. Nothing reports two items with one id: the
  index takes the first path in sorted order and says nothing. Nothing keeps an id when an item is renamed.

CK2.1 uses today's ids. A `traces:` line names the id of an item that exists: in SE's own repository that is the
work package id (`CK2.1`), whose design input item serves the requirements. The engine reports an unknown id as
an error, so a typo or a renamed id is found at once. It does not need new ids. A duplicate id would make the trace
wrong without a sign, so O1 proposes a small id rule for the person.

## Interfaces

At run time CK2.1 is not a module. It is a part of the Checks module: one process per Checks version on the
machine, started by the hub on first use (DEC-U46), installed with SE like every component (DEC-U47). Inside Checks
it is the Go package `se/internal/checks/trace`, a library with no state and no I/O of its own. Checks' instance in
`ch6/i2/contracts/ports.yaml` already declares the ports it uses: `items` (in), `trace` (out), `findings` (out),
`vc-read` (call).

| Way | Who | Through what | Messages |
|---|---|---|---|
| In: the items | the hub, for Items | the value `items/changed`, handed to Checks by the hub | `msg.Item` list (`path`, `template`, `hash`, `fields` with `id`, `kind`, `state`, `serves`, `traces`, `touches`; `body` for `[[id]]` links); the ids removed in the burst (DEC-U39) |
| In: code and test files | Checks, as the caller | the call `vc/read` (port `vc-read`) | request: a path; answer: `msg.Item` with the file's text in `body`. The `traces:` and `Serves:` lines are read from it |
| Out: the trace | Checks writes; Pages (PG9, the trace view) and Work (the S count of `work/state`) read | the value `trace/current` on the hub | `msg.Trace`: `links` (id → the ids linked to it: what traces to it, and what a change request touches; an empty list is a gap), `orphans` (ids and paths), `suspects` (touched id → its suspects), `clipped` (ids) |
| Out: the findings | Checks writes (the monitor of CK1.3, with the other checks' findings); Pages, Work and the push verdict read | the value `findings/checks` | `msg.Finding` with rule `trace.orphan` (warning), `trace.unknown` (error) or `trace.clipped` (error), each with cause, expectation, remedy and link (Q5) |
| Library, in Checks | the Checks monitor (CK1.3) | Go: `trace.Refresh(port)`; or the readers `trace.FromItems`, `trace.FromFile`, then `trace.Derive([]trace.Node) trace.Result` and `trace.Publish(port, result)` | `Node`: `ID`, `Kind`, `Path`, `Traces`, `State`, `Touches`, `Need`, `Up`, `Parts`, `Covers`, `Absent`; `Result`: `Trace` (`msg.Trace`), `Marks`, `Findings` |

No CLI command and no MCP tool are new here. `se trace <id>` (C30) stays as it is; it reads the files itself. When
`trace/current` has a responder, `se trace` can read it from the hub (a later package).

## Ports and message types

- Writes `trace/current` (`trace`) and `findings/checks` (`finding`); reads `items/changed` (`item`). Types
  `msg.Trace`, `msg.Item`, `msg.Finding`.

## Tests

Contract (`se/internal/checks/trace/contract_test.go`, instance `checks`): writes "F12 has 2 suspects" and "the
trace after CR-4"; the default; every written message meets the invariant.

Element (`se/internal/checks/trace/design_test.go`):

- T-1 `TestSameMarksAsTracePy` and `TestSameMarksAsTracePySeeded` (the card): SE's marks equal the marks of
  `testdata/trace-py.txt` and `testdata/trace-py-seeded.txt`.
- T-2 `TestInlineIdFound`.
- T-3 `TestOpenRequestMakesDownstreamSuspect` and `TestClosedRequestClearsSuspects`.
- T-4 `TestBackloggedClipsBranch` and `TestLinkIntoClippedBranchIsError`.
- T-5 `TestCodeWithoutMarkIsOrphan`, `TestMarkNamingUnknownIdIsError` and `TestTestCommentLinks`.

## Red

13 tests failed for the right reason against a stub that returns nothing. `TestContractDefault` passed at once: the
fake hub gives the contract's default (`#Unknown`) while no writer has written. The two clip tests were changed
after red, with the D6 rule; the lines below are from their first form.

- `contract_test.go:33: trace/current: {Name:trace/current Messages:[] Provided:false Unknown:true Fixture:}; want one written trace`
- `contract_test.go:42: trace/current: {Name:trace/current Messages:[] Provided:false Unknown:true Fixture:}; want one written trace`
- `contract_test.go:60: trace/current: {Name:trace/current Messages:[] Provided:false Unknown:true Fixture:}; want one written trace`
- `design_test.go:16: marks differ from tools/trace.py:`
- `design_test.go:27: marks differ from tools/trace.py:`
- `design_test.go:43: links of F12: []; want [D4]`
- `design_test.go:66: suspects: map[]; want F12: [D4 T7]`
- `design_test.go:73: suspects: map[]; want none (and not nil)`
- `design_test.go:91: clipped: []; want [C1 D4 F12]`
- `design_test.go:94: marks: []; want only F13 unserved (a clipped item does not serve)`
- `design_test.go:107: findings: []; want an error trace.clipped on t/t9.md naming D4`
- `design_test.go:127: nodes: []; want one code node that must trace up`
- `design_test.go:144: links of CK2.1: []; want [src/pump.go]`
- `design_test.go:148: findings: []; want an error trace.unknown on src/pump.go naming CK9.9`
- `design_test.go:162: nodes: []; want TestCold tracing to F12 and Q5.b, then TestHot`

## Output

What was built, in `se/internal/checks/trace/`:

- `design.go`: `Node`, `Mark`, `Result`; `Derive` (links, gaps, orphans, unknown ids, suspects, clipped
  branches, wholes); the readers `FromItems` (D2) and `FromFile` (D3 code files, D4 test functions); `IsCode`;
  `Refresh` and `Publish` for `trace/current`. The file carries its own mark, `// traces: CK2.1`.
- `design_test.go`, `contract_test.go`: the tests of the list above, all green. `py_test.go`: the parity adapter
  and the reader of the script's printed lines.
- `testdata/py/`: copies of the five inputs of `tools/trace.py`. `testdata/py-seeded/`: the same with seeds: UC11
  cited by no requirement, F1 citing UC99, F2 served by no function, f01 serving Z9, a new function f99 that no
  option covers, f01 marked absent in L0 although covered, a criterion with no requirement. `trace-py.txt` and
  `trace-py-seeded.txt`: the script's output on each, recorded once.
- Fixtures `item/f12-with-two-suspects.yaml` and `item/project-with-cr-4-at-chapter-3.yaml` in the contract kit.

How it differs from the design input:

- D3: the map file is replaced by the `traces:` line (the bless notes).
- D6: the clip rule (see "For the person"). The first rule clipped everything below, so the "link in" error had no
  case.
- D7: `tools/trace.py` reads `ch4/step44.out.json`, not `ch4/options_own.json`: that file has another shape today
  and the script fails on it. The script's recorded `ch4/trace.out.txt` matches the run on `step44.out.json`.
- D8: `Publish` writes only `trace/current`; the findings come back to the caller (one writer for
  `findings/checks`).
- The parity compares marks (rule, id, target), not the script's wording. SE's rules are general: "nothing serves
  it", "traces to nothing", "traces to an unknown id", "a whole misses one", "absent by decision". The adapter
  states which kinds need what, as the script does.

Findings for later packages:

- CK2.2 (tests), CK2.4 (clip), CK2.5 (suspects): the blessed input put their rules into `design.go` with tests.
  Their cards can shrink to their own verification tests and the reviews (CK2.4: "clip from the reviews").
- CK2.3 (orphans): the orphan warning exists. Left for it: "what serves only one requirement" (F31.d). The old
  `se trace` (C30) has it in `checks/trace.go`; port it onto `Derive`.
- CK1.3: call `trace.Refresh` after each `items/changed` and add `Result.Findings` to `findings/checks`. Code and
  test files are not items: read them with `vc/read` and pass them through `FromFile`. `items/changed` carries
  only a burst (DEC-U39), so the full node list must come from `items/query` or the module's sidecar.
- Help: the findings link to `se help trace.orphan`, `trace.unknown`, `trace.clipped`; these help entries do not
  exist yet.
- `tools/trace.py` and its inputs: the hand map `ch4/option_functions.json` names `f04` (in K1.8, K1.9, K1.12),
  which is no longer a function. The script ignores it; SE reports it. The script can now go (HANDOVER row
  "Port into `se trace`").
- In SE's own repository most Go files have no `traces:` line yet, so the first live trace will show many orphan
  warnings. A one-time pass can add the package id from each card's `where`.

## Open

- O1 (proposal for the person, not built): an id rule. Every item has an id that is unique in the project and does
  not change when the file moves or is renamed. Items reports two items with one id as an error
  (`items.id-duplicate`). A rename keeps the old id as an alias until no link names it. New ids take the next free
  number of their kind's prefix, from the index. It would be a package of the Items group (IT1), after IT1.5.
- O2: a region smaller than a file (one `traces:` line above a declaration, valid to the next one). Not needed while
  one file holds one element.
