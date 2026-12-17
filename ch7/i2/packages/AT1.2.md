---
id: AT1.2
title: Cases from stories and integration tests
group: AT1
kind: tool
serves: [F57.b]
in: [AT1.1]
where: [se/tests/cases/]
---
# AT1.2 Cases from stories and integration tests

## What the package does

It generates runner cases (AT1.1) from two sources: the usage blocks of the stories (`stories/story-*.md`) and the
37 integration tests (`ch6/i2/integration.yaml`). Each `# expect:` line of a usage block gives one case. A story row
whose usage is prose gives one case. Each integration test gives one case. It replaces the ad hoc check
`ch6/i2/usage61.py` (its docstring names AT1.2).

A generated case is pending: its run is the call `pending`, which no element registers. So it is red for the right
reason ("not implemented") until the package that turns it green writes its setup, run and want. The generator
keeps a written case while its source line stays the same. When the line changes, the case goes back to pending.
When the line is gone, the case is gone.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| B1 | One case per `# expect:` line; one case per row with a prose usage; one case per integration test. | An expect line is the smallest statement that can fail. `usage61.py` defines the rows, the usages and the prose usages; the port keeps its rules. | One case per row: a row with five expect lines would have one want for five statements. |
| B2 | A pending case runs `{"call": "pending", "args": {"case": "<id>"}}` and wants `{"result": {"written": true}}`. The api registry answers `pending: not implemented`. | The runner of AT1.1 judges it with no change: red for the right reason in red mode, "not built yet" in normal mode. IT15 wants every acceptance test and integration test red before any package is built. | A `todo` case: the runner skips it, so the red run (AT1.3) never sees it red. A want made from the prose by text match: the words of an expect line are not a mechanical check. |
| B3 | The generated tables go to `se/tests/cases/i2/`, one table per story (`story-02-start-a-project.json`) and one for the integration tests (`integration.json`). The suite loads `cases` and `cases/i2`. | The ch7 tools of iteration 1 (`lint.py`, `claims.py`, `matrix.py`, `waves.py`) read `cases/*.json` and know only the units of iteration 1; a new unit is an error there. A folder of its own also gives AT1.3 the new cases only (AT1.1 finding). | The same folder: `claims.py` fails on each new unit, and the red run meets 153 early passes. |
| B4 | Ids: `S2.u1.e2` (story 2, the usage of row 1, expect line 2), `S2.u3` (a prose usage of row 3), `IT1`. `serves`: the story row (`S2.r1`) or the integration test and its sentence (`IT1`, `C1.a`). | The ids do not meet an iteration 1 id (`S2.r1`, `UC5.f1`). Rows are numbered from 1 in the order of the story's table, as `usage61.py` reads them. | The iteration 1 row numbers of `ch7/board-export.json`: the stories of iteration 2 have other rows. |
| B5 | The text of a story case is the place of the fence, the command lines before the expect line, and the expect line. The text of an integration test is its given, when and then. A written case is kept when its text is the same; the match is by text, so a moved line keeps its case under the new id. | The text is all that the want was written for. A changed command or a changed expect gives a new text, so the case goes back to pending (the card: "a changed story changes its case"). | A hash field: the text is already in the case and readable. |
| B6 | The parser and the merge are pure functions in `se/tests/cases/casegen`. A small command, `go run ./tests/cases/casegen/write`, reads the sources and writes the tables through the files module. A test checks that the tables on disk equal what the generator gives now. | Tests run in memory; only the files module meets the disk. The currency test fails when a story changes and nobody ran the writer. | A test that writes the tables: a test must not change the repository. |
| B7 | A story with `backlogged:` in its front matter gives no cases. | `usage61.py` skips it (G6-9). | |

## Ports and message types

No port. The writer and the currency test read and write through `files.Real` (the files module, A6 of AT1.1). The
pending call goes through `app.Call` (the api registry). No hub request.

## Tests

In `se/tests/cases/casegen/casegen_test.go` (pure, from strings):

- G1 `TestEveryExpectLineGivesOneCase`: a story with two rows, one block with a command and two expect lines, and a
  second block, gives one case per expect line, with ids, serves, place and command in the text.
- G2 `TestProseUsageGivesOneCase` and `TestRowWithoutUsage`: a prose usage gives one case; a row where SE does
  nothing and has no usage gives none; a row with SE behaviour and no usage is an error, as in `usage61.py`.
- G3 `TestBacklogged`: a backlogged story gives no case.
- G4 `TestEveryIntegrationTestGivesOneCase`: each test of the yaml gives one case, with its serves and its text.
- G5 `TestPendingIsRed`: a pending case run through the runner's `Judge` with the api registry's answer is red for
  the right reason in red mode and "not built yet" in normal mode.
- G6 `TestChangedStoryChangesItsCase` (the card): a written case with the same text is kept; a changed expect line
  or command puts it back to pending; a moved line keeps the written case under its new id; a removed line removes it.
- G7 `TestTablesAreCurrent` and `TestTables`: the tables in `se/tests/cases/i2` equal the generator's output from the stories and
  `integration.yaml` of the repository (read through the files module).

In `se/tests` (`generated_test.go`):

- G8 `TestGeneratedCases`: the suite loads the generated cases, and the memory world runs each pending one red for
  the right reason.
- G9 `TestSetupStepNames` (AT1.1 finding): a setup step that no world knows is an error before any case runs, also
  in a case with a todo.

## Red

The tests ran first against stubs: `Story`, `Tests`, `Pending`, `Merge` and `Tables` gave nothing, `IsPending`
false. Each failed for its own reason:

- G1 `TestEveryExpectLineGivesOneCase`: `ids []; want [S2.u1.e1 S2.u1.e2 S2.u3 S2.u4.e1 S2.u4.e2]`.
- G2 `TestProseUsageGivesOneCase`: `no case for the prose usage: []`. `TestRowWithoutUsage`: `a row with SE
  behaviour and no usage: <nil>`, `a usage with no row: <nil>`, `a block with no expect line: <nil>`.
- G3 `TestBacklogged`: `the story without the mark gives no case`.
- G4 `TestEveryIntegrationTestGivesOneCase`: `ids []; want IT1 IT2 IT10, in number order`.
- G5 `TestPendingIsRed`: `pending case: unexpected end of JSON input`.
- G6 `TestChangedStoryChangesItsCase`: `table: unexpected end of JSON input`.
- G7 `TestTablesAreCurrent`: `no tables`. `TestTables`: `integration cases 0; want one per test, 0`; `0 cases; want
  at least one per expect line (136) and per integration test (0)`.
- G8 `TestGeneratedCases`, before the suite loads `cases/i2`: `the suite loads 0 generated cases, 0 of them
  integration tests; want both`.
- G9 `TestSetupStepNames`, with the check off: `a planted wrong step: []; want [X.1: sandbx]`.

The first build then failed G1 to G3 with `no "id: Story <n>" in the front matter`: the front matter was cut at the
wrong mark. Mutation check after green: with the match by text off in `Merge`, G6 fails six times; with the command
list not reset after an expect line, G1 fails.

## Design output

**Built.**

- `se/tests/cases/casegen/casegen.go`: `Story` (the rules of `usage61.py`), `Tests`, `Pending`, `IsPending`,
  `Merge`, `Tables`. Tests: `casegen_test.go` (G1 to G7).
- `se/tests/cases/casegen/write/main.go`: the writer, `go run ./tests/cases/casegen/write` in `se/`.
- `se/tests/cases/i2/`: 16 tables, 177 pending cases: 136 expect lines and 4 prose usages of 15 stories, and 37
  integration tests.
- `se/tests/runner_test.go`: the suite loads `cases` and `cases/i2`. `se/tests/generated_test.go`: G8 and G9.
- `se/tests/README.md`: the generated tables, the pending case and the writer.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass. The suite in normal mode: 397 cases, 153 pass, 180 not
built yet (177 of them generated). `SE_RED=1 SE_CASES=<the 16 table names>`: 177 red for the right reason, 0 for the
wrong reason, 0 early passes. `SE_WRONG=1`: no want that cannot fail. The ch7 tools of iteration 1 (`lint.py`,
`claims.py`) give the same results as before: they read `cases/*.json` only.

**Differences from the design input.** G8 and G9 are new. G9 answers the AT1.1 finding: `ch7/lint.py` does not
check the setup step names, so a Go test does, over every case of both folders. Its list of steps must follow the
worlds' `setup`.

**Findings for later packages.**

- **AT1.3 (the red run).** `SE_CASES` with the table names of `cases/i2` selects only the generated cases already:
  the stems do not meet an iteration 1 table. A pending case is red with "not implemented", whatever its package.
  The red reason per test of `ch6/i2/red.md` ("no responder: retro/run") shows only once the package writes the case
  with its real run. If AT1.3 must report that reason before, it needs the green points of `plan67.py`.
- **Every package that turns a story line or an integration test green.** Write the case in its `cases/i2` table:
  replace `setup`, `kind`, `run`, `want` and `note`; keep `id`, `source`, `text` and `serves`. Do not edit the
  `text`: a changed text is a new line, and the next write puts the case back to pending.
- **A person who changes a story or `integration.yaml`.** Run `go run ./tests/cases/casegen/write` in `se/`, or
  `go test ./tests/cases/casegen/` fails. The writer names each written case that went back to pending.
- **The integration test texts are long** (given, when and then in one line). That is the source as it is; the
  writer of each case splits it into setup, run and want.
- **`ch6/i2/usage61.py`** is now replaced by `casegen.Story`: it gives the same errors (a row with no usage, a usage
  with no row, a block with no expect line). Its front matter check reads past the closing mark; the Go port reads
  the front matter only.
- **The call name `pending` is reserved.** An element that registers it fails G5 (`TestPendingIsRed` calls `app.Call`).

## Open

None. DEC-U36 gives the purpose and the red reasons.
