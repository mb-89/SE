---
id: PS1.3
title: Chapters 1 to 4 in CUE
group: PS1
serves: [F43]
in: [PS1.1]
where: [se/process/chapters/1-4/]
estimate_min: 150
---
# PS1.3 Chapters 1 to 4 in CUE

| Version | Event | What changed |
|---|---|---|
| 1 | Initial version | |
| 2 | Before the bless, with the integrator | PS5.1 switches the installed process; C4 becomes a question for the person; PS1.4 shares this design. |

Outcome: SE knows the steps of chapters 1 to 4 as process data. An agent can load each step with its name, inputs,
owned folder and, for 4.1 to 4.4, its full step model, instead of reading the board.

## For the person

- SE gets the steps of chapters 1 to 4 in CUE, as written on the board: 20 steps and four kickoffs. Steps 4.1 to 4.4
  also carry their step model, row by row: suppliers, inputs, process, outputs, customers, enablers, why, skip rule.
  Chapters 1 to 3 have no step models on the board, so their steps have none.
- **Schema change (PS1.1's `step.cue`), for your bless:** a step gets an optional block `model` with the eight rows.
  CUE refuses a step model with a missing row. Rejected: the rows as Markdown guidance notes (the card says CUE),
  and a second top-level field beside `uses` (the loader would not see it).
- **Second schema change:** CUE refuses an input that names no step and is not a path (a path has a `/`). The
  finding names the use and its line. This also applies to a project's own process.
- The kickoff is defined once, `#Kickoff`, and used four times with its chapter (F43). Its id is `1.0` to `4.0`.
  Rejected: `kickoff-1` (does not sort with the chapter's steps).
- Left out: gate preparation (1.10, 2.4, 3.5, 4.5) and the gates. PS5.1 defines them; I hand it the four "Passes
  when" lists. So the chapters are not joined to each other through gates yet.
- **Question for you (PS1.3 and PS1.4):** does a change of a step model make its step out of date?
  - **No (recommended, C4):** the model is the use's values. A change shows only in the resolved hash. A fixed typo
    does not reopen the step and every step after it. PS1.2 already flags changed guidance.
  - **Yes:** each step is its own CUE definition, so a changed row changes the definition hash. The step shows out of
    date and the steps after it unknown.
  - The first of the two packages built does your answer; the other follows. This design is written for "No": C1
    and C4 change if you answer "Yes".
- SE's installed process does not change: it stays the five old steps. PS5.1 installs chapters 1 to 7 with the
  gates and removes the old five steps.
- PS1.4 (chapters 5 to 7) uses this package's `#Kickoff`, owned folders, tags, row form and input check.
- Risk: until you remove the step models of chapters 1 to 4 from the board, they exist twice. A test keeps the two
  equal. After you remove them, the CUE files are the only source (DEC-U65).

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| The chapter files | a person or an agent | CUE files `se/process/chapters/1-4/ch1.cue` to `ch4.cue`, and `se/process/chapters/kickoff.cue` with `#Kickoff` | `uses: "<id>": #Step & {...}` or `#Kickoff & {with: chapter: <n>}` | |
| The embedded chapters | the tests now; later `process.Installed()` (PS5.1) | Go variable `processfiles.Chapters` (`embed.FS` of `chapters/`) | | the `.cue` files |
| Load the chapters | another module of SE | Go call `process.Load(fsys fs.FS)` (PS1.1, unchanged) | the chapter files | `*Model` and `[]msg.Finding` |
| A use with its step model | the caller of a load | Go call `Model.Uses()` | none | `[]Use` as in PS1.1, with a new field `Model *StepModel` (`suppliers`, `inputs`, `process`, `outputs`, `customers`, `enablers`, `why`, `skip`, each a list of lines); nil for a step without a model |
| A fault | the caller of a load | `msg.Finding`, rule `process.model`, error | | the use's file and line; cause names the missing row or the unknown input |

No CLI command, NATS subject, MCP tool or HTTP route is added. The value `steps/resolved` does not carry the step
model yet (finding for PS1.2 and AB1.4).

## What the package does

It ports the steps of chapters 1 to 4 from `board-export/work.md` into CUE uses of PS1.1's schema. Each step gets
its id, its name, the steps it takes, the folder it owns and its chapter tag. Steps 4.1 to 4.4 get their step model,
one list of lines per row. It does not use the old `model.toml` (the card's reference).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | One file per chapter: `se/process/chapters/1-4/ch<N>.cue`, all in `package model`. `#Kickoff` in `se/process/chapters/kickoff.cue`, shared with PS1.4. | The card's `where`. One definition of the kickoff for eight chapters (F43). | One file for all four chapters: the diff of a chapter mixes with the others. `#Kickoff` in `step.cue`: it is SE's content, not the schema. |
| C2 | Step ids as on the board: `1.1` to `4.4`. The kickoff is `<N>.0`, name "Kickoff". Names as on the board. | The ids the person reads on the board. `<N>.0` sorts first in its chapter. | `kickoff-<N>`; one `kickoff` for all chapters (a project runs a kickoff per chapter). |
| C3 | `#StepModel` in `se/process/model/step.cue`: `suppliers`, `inputs`, `process`, `outputs`, `customers`, `enablers`, `why`, each `[string, ...string]`, and an optional `skip`. `#StepDef` gets `model?: #StepModel`. Each list holds the row's lines as on the board: split at `<br>`, a leading `- ` removed, numbering kept. | The card: step models into CUE. CUE checks that each row is there (the person's rule: CUE does the logic). Lines, not one text, so a diff shows the changed line. | The rows as guidance notes (PS1.2 Markdown): not CUE, and the step model would sit apart from the step. A top-level `models:` field: `Load` reads only `uses`. |
| C4 | (Depends on the question above; written for "No".) The step model counts as the use's values, not its definition. A changed row changes the use's resolved hash, not its definition hash. So the step is not out of date (WQ1.1 hashes the definition). | A step model is how to do the step, like guidance. PS1.2 flags a changed note and does not reopen the step. | Each step as its own definition (`#FunctionStructure`): a fixed typo would reopen the step and every step after it. |
| C5 | Inputs of 4.1 to 4.4 come from their Suppliers row: a supplier that names a step or a chapter's output is an input to the step that makes it. 4.1: `4.0`, `2.2`, `2.3`, `3.2`, `3.3`, `3.4`. 4.2: `4.0`, `1.1`, `1.5`, `1.6`, `3.2`, `3.3`, `3.4`. 4.3: `4.1`, `4.2`. 4.4: `4.1`, `4.3`, `3.2`, `3.3`. The person, the outside world and old systems give no input. | The board's suppliers are the inputs. The RAID register is written by 1.6 and 3.4. A change upstream then makes these steps unknown (WQ1.1). | Inputs from the board's order only: 4.2 would wait for 4.1, which it does not read. |
| C6 | Steps of chapters 1 to 3: each step takes the step before it, the first one its kickoff. | The board shows the order; the export loses which steps run side by side. | A guess at parallel steps from the export: not in the source. |
| C7 | Each step owns one folder `ch<N>/<name in lowercase, words joined by ->/`, for example `ch4/function-structure/`, `ch1/pr-faq-pressure-test/`. The kickoff owns `ch<N>/kickoff/`. No two steps own the same path. | A checkpoint commits only owned files, and the first owner wins (`ownerOf`). One folder per step holds every iteration. | One folder per chapter: every step of the chapter would own the same files. |
| C8 | Tags: each chapter file sets `chapter-<N>` on its uses by a CUE pattern on the id (`uses: [=~"^4\\."]: tags: ...`). Steps whose Enablers row names a method card get that card as a tag: 4.1 `function-structure`, 4.2 `decision-model` and `prioritization`, 4.3 `option-finders`, 4.4 `morphological-box`. | Tags pick guidance (PS1.2). CUE sets the chapter tag once per chapter. | No tags: chapter guidance could not reach its steps. A tag per finder: no note asks for it yet. |
| C9 | The input check is CUE in `step.cue`: a hidden field per use unifies the use's step inputs with the closed set of use ids. An unknown input gives "field not allowed" at the use's line. Inputs that hold a `/` are paths and are not checked. | The person's rule. Tried on PS1.1's loader: one finding at the use's line. A disjunction over all ids worked too, but its message lists every id. | The check in Go: CUE provides it. |
| C10 | Gate preparation and gates of chapters 1 to 4 are left to PS5.1. Their "Passes when" lists go to PS5.1 as a finding. | PS5.1's card: "Model gate preparation". A use of a definition that does not exist yet would be rewritten there. | Plain `#Step` uses now: PS5.1 would replace all eight. |
| C11 | No template is set. The templates of these outputs do not exist (DEC-U65: the template comes first). | No template, no content check. | Name templates that do not exist. |
| C12 | `Use` gets `Model *StepModel`, decoded from the `model` block. `se/process/process.go` embeds `chapters/` as one value `Chapters` (`//go:embed chapters`). `Installed()` does not change. | The test and later packages read the model from the use. PS5.1 switches the installed process. | Change `Installed()` now: SE's own projects would get chapters 1 to 4 and the old 6.x steps mixed. |
| C13 | The test reads `board-export/work.md` from the repository. | It is the source the card names. | A copy in `testdata`: a third source of the same rows. |

## Ports and message types

None of the hub. Types: `msg.Finding`. No contract row is listed for PS1.3.

## Tests

`se/process/chapters1to4_test.go` (package `processfiles_test`, on the embedded files):

- P-1 `TestChapters1to4Resolve` (the card): loading `chapters/kickoff.cue` and `chapters/1-4/` gives no finding. Each
  step of chapters 1 to 4 in the export (a line `N.M Name`, gate preparation left out) is a use with that id and
  name, and each kickoff is a use `<N>.0`. No use is left over.
- P-2 `TestStepModelRowsInOneStep` (the card): each row of each step model table of steps 1.x to 4.x in the export is,
  line by line, in the matching field of exactly one use's `model`. Each use with a `model` has a table in the export,
  while the export holds one.
- P-3 `TestKickoffDefinedOnce` (F43): the four kickoffs use `#Kickoff`, share one definition hash, and own
  `ch<N>/kickoff/` with tag `chapter-<N>`.
- P-4 `TestSuppliersAreInputs`: each supplier of 4.1 to 4.4 that names a step (`4.1:`) is an input of that step.
- P-5 `TestOwnsDisjoint`: no owned path of one use is a prefix of another use's owned path.

`se/internal/process/model_test.go` (PS1.1's file, in memory):

- M-10 `TestStepModelRowMissing`: a use whose `model` has no `customers` gives one finding at the use's line.
- M-11 `TestUnknownInputRefused`: an input `4.9` that names no use gives one finding at the use's line; an input
  `ch3/x/` is a path and passes.
- M-12 `TestStepModelDecoded`: a use with a `model` gives `Use.Model` with every row; a use without one gives nil.

## Open

- PS1.4 depends on PS1.3 and uses `#Kickoff`, the `model` block, the input check and the embed value `Chapters`.
- For PS5.1: the switch of the installed process; the four "Passes when" lists of chapters 1 to 4, and the gates that join the chapters (kickoff `<N>.0`
  then takes gate `<N-1>`).
- For PS1.2 and AB1.4: `steps/resolved` and the step context do not carry `model` yet.

## Red

Run against a stub: `Use.Model` and `StepModel` without the schema, an empty `chapters/kickoff.cue` and no chapter
files. Each test compiled and failed on behaviour:

- M-10: `model_test.go:288: finding = ch4.cue:5 "4.1: model: field not allowed", want ch4.cue:5 naming customers`
- M-11: `model_test.go:297: findings = [... 4.1: model: field not allowed ...], want one at line 5 naming 4.9`
- M-12: `model_test.go:311: findings: [... 4.1: model: field not allowed ...]`
- P-1: `chapters1to4_test.go:169: step 4.1 "Function structure": use gives "" (found false)` (and the 23 other steps)
- P-2: `chapters1to4_test.go:191: row suppliers of 4.2 is in uses [], want only 4.2` (and the other 30 rows)
- P-3: `chapters1to4_test.go:224: kickoff definition hashes = [], want four equal`
- P-4: `chapters1to4_test.go:247: no supplier names a step`
- P-5: `chapters1to4_test.go:255: no uses`

## Design output

Outcome: SE knows the steps of chapters 1 to 4 as process data. An agent can load each step with its name, inputs,
owned folder and, for 4.1 to 4.4, its full step model, instead of reading the board. **Reached** for any caller of
`process.Load` with the embedded `processfiles.Chapters`. SE's installed process does not read them yet (PS5.1).

### For the person

- The 20 steps and four kickoffs of chapters 1 to 4 are in CUE, with the board's ids and names. Steps 4.1 to 4.4
  carry their step model, all 31 rows line by line. A test checks each row against the board's export.
- The schema change you blessed is in: an optional `model` block, and every row but `skip` must have a line. A
  changed row changes only the use's resolved hash, as you answered ("No").
- An input that names no step is refused, with the use's place: "4.1 takes 4.9, which is no step of the process".
  This also applies to a project's own process and to PS1.4.
- One fix in PS1.1's loader was needed for this (see below). A load of 200 steps now costs 1.51 billion
  instructions, from 1.17 billion; the budget is 2.83 billion.

### What was built

- `se/process/model/step.cue`: `#StepModel`, `model?: #StepModel` on `#StepDef`, and the input check `_useIDs`.
- `se/process/chapters/kickoff.cue`: `#Kickoff`. `se/process/chapters/1-4/ch1.cue` to `ch4.cue`: the uses.
- `se/process/process.go`: the embed value `Chapters` (`//go:embed chapters`).
- `se/internal/process/model.go`: `StepModel`, `Use.Model`; an input finding in the Q5 form; `resolveAgain`.
- Tests: `se/process/chapters1to4_test.go` (P-1 to P-5), `se/internal/process/model_test.go` (M-10 to M-12).
- `gofmt -l .`, `go vet ./...` (also `GOOS=windows`) and `go test ./...` in `se/` pass.

### Differences from the design input

- **The loader binds names anew after the merge.** PS1.1 merges all files into one AST. The parser had bound each
  name in its own file, so the schema's reference to `uses` failed: "reference set to unknown node in AST".
  `resolveAgain` clears the bindings and resolves the merged file again with CUE's `astutil.Resolve`.
- **The input check looks a name up in a closed struct**, `_useIDs[i]`, instead of unifying with it. The first form
  (C9 as written) cost 11.7 billion instructions for 200 steps, ten times the budget, as each use copied the whole
  set. The lookup costs nothing measurable. The finding text is mapped in Go to the Q5 form; the check is CUE.
- The kickoff's `chapter` parameter is an integer of at least 1.

### Findings for later packages

- PS1.4: use `#Kickoff`, the `model` block and the embed value as they are now. Its test helper that reads the
  export can share P-2's parser (`boardModels`); the second to merge keeps one.
- PS5.1: the four "Passes when" lists of chapters 1 to 4; kickoff `<N>.0` then takes gate `<N-1>` as its input. The
  switch of the installed process.
- PS1.2 and AB1.4: `steps/resolved` and the step context do not carry `model` yet.
- The step models of chapters 1 to 4 are on the board and in CUE until the person removes them from the board.
  Then P-2 checks nothing for them, by design (DEC-U65).
- No template is set for any step (DEC-U65: the templates come first).

### Time

- **Work:** 35 minutes (design input 20, build 15).
- **Overhead:** 15 minutes (reading the brief, card, records, PS1.1, ST1.9, WQ1.1, PS1.2 and PS1.4; merging the
  base; reports).
- **Lost:** 10 minutes (an alignment with PS1.4 written and then undone, 5; the merged-AST binding failure, 2; the
  slow first form of the input check and its 52 s measurement, 3).

