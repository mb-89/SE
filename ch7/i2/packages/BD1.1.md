---
id: BD1.1
title: Requirements as items
group: BD1
kind: content
serves: [F31.a]
in: [IT1.3]
where: [requirements/]
estimate_min: 70
---
# BD1.1 Requirements as items

Bottom line: each row of the requirements table (chapter 3 of the board export, 70 rows) becomes one Markdown item
`requirements/<id>.md`. The trace and the item index read them as `kind: requirement`. The board stays the source
until BD1.3 retires it.

For the person:

- What you get: 70 files `requirements/F1.md` to `requirements/Q21.md`, one per row of the table (50 F, IF and C
  rows, 20 Q rows). Each file holds the row's text, verification, why, from and adds. Nothing is reworded.
- Facets (`F31.a`) stay inside their row's file, each as a heading `## F31.a Design`. They get no file of their own.
  Every facet id that a card of chapter 6 serves (313 ids) exists in a file. Rejected: one file per facet (230
  files, and the card asks for one item per row).
- The main choice: until BD1.3 retires the board, the board stays the source. A test keeps the files equal to the
  export, and one command makes them again after a new export. A hand edit in `requirements/` fails that test.
  Rejected: the files as the source at once, because then two copies differ until the board goes.
- The folder is `requirements/` at the root, as the card says, beside `stories/` and `use-cases/`. A user project
  keeps its requirements in `docs/requirements/`. SE's own layout differs from it (C12). This package does not fix
  that.
- Risk taken: no trace reads a facet id yet. Both the old `se trace` and CK2.1 know `F31`, but not `F31.a`. The
  rule "a facet is a level-2 heading `<id>.<letter>` of its item" goes to the id rule (CK2.1 O1) as a finding.

## What the package does

It moves the requirements table of chapter 3 (`board-export/work.md`, the tables "ID | Requirement" and "ID |
Requirement | Quality") into requirement items. One row gives one file. The trace (`se trace`, C30, and later
CK2.1) and the item index (IT1.1) read the files as items of kind `requirement`.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | The source is the chapter 3 tables of `board-export/work.md`: 70 rows with the columns ID, Requirement, Kind (or Quality) and phase, Verification, Why, From, Adds. | It is the current export (HANDOVER: export again when the board changes). | `ch7/board-export.json` and `ch4/ch3.json`: older exports with 68 rows that end at F40. |
| D2 | One file per row: `requirements/<id>.md`. The file name is the id, so `[[F31]]` works in Obsidian and in the index (IT1.4 resolves by id and by file name). | The card: "every row of the export is one item". | Names with a slug (`F31-trace.md`, as `use-cases/`): a link by file name would need the slug. |
| D3 | Front matter: `id`, `kind: requirement`, `title` (the lead word of the row, for example "Start" in "Start. SE shall ..."; no title where the row has none, 36 rows), `class` (the Kind and phase cell, verbatim), `from` (a list of the From cell; "UC1 to UC9" is written out as UC1, ..., UC9). F47 starts "Backlogged:" and gets `state: backlogged`; the word leaves the text. Flow lists on one line. | `kind: requirement` is what both trace readers need (`checks.itemOf`, CK2.1 `FromItems`). `state: backlogged` is what CK2.1 clips. One-line lists: the old reader reads line by line. Bases filters (IT3.1) read the properties: `kind == "requirement"`, `from.contains("UC4")`. | `class` split into type, phases and quality: a parse that can lose text, and C11 forbids a value stored twice. `traces:` for From: the trace would report "Lean output" and R1 as unknown ids until they are items. `template: requirement/1`: no such template exists (PS2.2). |
| D4 | Body: `# <id> <title>`, the lead sentence, then one `## <id>.<letter> <name>` heading per facet with the facet text below. A row without facets keeps its text as one paragraph; `-` lists stay lists. Then `## Verification`, `## Why` and `## Adds`, each verbatim. `<br>` becomes a line break. | The person reads a file, not a table. A heading gives each facet a place to link to (`[[F31#F31.a Design]]`) in Obsidian. | A `facets:` list in front matter: the ids are in the headings already (C11). One file per facet: see "For the person". |
| D5 | Facet ids come from the letters of the cell ("a.", "b.") as `<id>.<letter>`. Verification lines keep their own letters ("a, b. Inspection ..."); they are not copied into each facet. | Verbatim moves, no copies. | Verification under each facet: "a, b." would give two copies of one line. |
| D6 | A Go test makes and checks the files: `se/tests/content/requirements_test.go`. A normal run compares each file with the one the export gives; `-update` writes them. | Go only (the brief). One piece of code both makes and checks, so the two cannot differ. The pattern exists (`registry/stories_test.go` reads `stories/`). | A Python script (throw-away language, standing rule). An `se` command: product code for a one-time move. |
| D7 | The board stays the source until BD1.3. A change to a requirement goes on the board, then the export, then `go test ./tests/content/ -update`. BD1.3 removes the export and the parity test, and the files become the source. | HANDOVER: "the boards stay the source"; one source at a time. | The files as the source now (see "For the person"). |
| D8 | No `items/put` (IT1.3) for the move. The files are written into the repository like any content. | No hub runs in a build session. `requirements/` has no owner in `items.Owners()`, so a put would be refused. A put gives the same bytes. | A put per row through a fake hub: the same result with more code. |

## Interfaces

| Way | Who | Through what exactly | Messages |
|---|---|---|---|
| Out: the items | the person (Obsidian, the editor), agents, Items (IT1.1 index), the trace | files `requirements/<id>.md` in the repository | Markdown with YAML front matter: `id` (text), `kind` ("requirement"), `title` (text, optional), `class` (text), `from` (list of texts), `state` (text, F47 only). Body as D4. |
| Out: one item on the hub | Pages, agents, other modules | NATS request `items/get` (IT1.3, unchanged) | request `msg.Request{kind: items/get, args: {path: "requirements/F31.md"}}`; answer `msg.Item{path, template, hash, fields, body}` with the fields above |
| Out: the trace | the person, agents | CLI `se trace <id>` (C30, unchanged); later the value `trace/current` (CK2.1) | `se trace F31` answers the chains to F31, or "F31: no design (a gap)" |
| In: the export | the integrator, after a board export | file `board-export/work.md`, chapter 3 tables | the table rows, columns as D1 |
| Make again | the integrator or an agent | `go test ./tests/content/ -run TestRequirementItems -update` in `se/` | writes `requirements/*.md`; removes a file whose row is gone; prints the count |

No new NATS subject, MCP tool or command.

## Ports and message types

None of its own. The test uses the files and git fakes (`files.NewFake`, `git.NewFake`) and `checks.Trace` for
the trace test. `msg.Item` is only read, through the index, in the index test.

## Tests

`se/tests/content/requirements_test.go`. Normal runs read only; no network, no clock.

- R1 `TestRequirementItems` (the card, part 1): every row of the export is one file with the same id, and the
  file's bytes equal the bytes the export gives. No file in `requirements/` lacks a row.
- R2 `TestRequirementItemsWellFormed`: each file has `id` equal to its file name, `kind: requirement`, a `class`,
  and facet headings `<id>.a`, `<id>.b`, ... in order with no gap.
- R3 `TestCardsServeKnownRequirements`: every requirement id that a card of `ch6/i2/packages.yaml` serves (a
  match of `(F|IF|C|Q)<n>` or `(F|IF|C|Q)<n>.<letter>`) is a file or a facet heading of one. Today 313 ids, none
  missing.
- R4 `TestTraceReadsRequirementItems` (the card, part 2): the 70 files and one element item `traces: [F31]` go
  into the files and git fakes. `se trace F31` answers the chain to the element. `se trace F7` answers "F7: no
  design (a gap)", not "no item".
- R5 `TestIndexReadsRequirementItems`: the item index (IT1.1, built in memory from the same files) holds 70 items of
  kind `requirement` with no problem and no broken link.
- R6 `TestRequirementItemsBacklogged`: F47 has `state: backlogged` and its text has no "Backlogged:" prefix.

## Open

None for the person. Findings go into the Output.
