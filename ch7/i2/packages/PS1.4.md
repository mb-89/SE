---
id: PS1.4
title: Chapters 5 to 8 in CUE
group: PS1
serves: [F43]
in: [PS1.1]
where: [se/process/chapters/5-8/]
estimate_min: 120
---
# PS1.4 Chapters 5 to 8 in CUE

| Version | Event | What changed |
|---|---|---|
| 1 | Initial version | |

Outcome: an agent or SE can read the method of each step of chapters 5 to 7 from SE's process in CUE, not from the
board. That is the suppliers, inputs, process, outputs, customers, enablers, why it pays and when to skip it, with
each step linked to the steps it takes from.

## For the person

- The 18 step models of the board's chapters 5 to 7 (5.1 to 5.6, 6.1 to 6.8, 7.1 to 7.4) become 18 CUE steps.
  The text of each row is copied word for word. A test proves that each row of the export is in exactly one step.
- **Chapter 8 has no steps:** the board has no chapter 8 and no chapter 8 step model. I port nothing for it and
  invent nothing. The gate preparation steps (5.7, 6.9, 7.5) and the "Passes when" lists belong to the gate
  steps (PS5.1).
- **Schema change (needs your bless):** PS1.1's `#StepDef` has no place for the step model's text. I add one
  optional field `model` with the eight rows, and `Use` gives it to its reader. PS1.3 (chapters 1 to 4) needs the
  same field; whichever of the two is built first adds it, the other uses it. Rejected: the text in guidance files
  (PS1.2 does not exist yet, and a step would live in two places); a second top field `models:` beside `uses:`.
- **Each step is its own definition** (`#PughMatrix`, used once as `"5.1"`). So a change of a step's text makes that
  step out of date and its readers unknown (F43, WQ1.1). Risk: a typo fix does the same. Rejected: the inline form
  `#Step & {...}` of the installed process: there, all uses share one definition hash, and a text change shows
  nowhere.
- **Question for you:** after the port, CUE is the master of these step models, and the board's copy is not
  edited again. The export stays as it is: the test reads it as the reference of the port, and `prelim/plan.py`
  reads it too. Agree? Rejected: delete the step models from the export now (DEC-U65): the card's test needs them.
- **Not yet the installed process:** `se state` still shows the five old steps (kickoff, 6.1 to 6.3, notes). Their
  ids clash with the board's 6.1 to 6.3. I propose one later switch, once chapters 1 to 4 and the gates exist,
  that makes chapters 1 to 7 and the gates the installed process and removes the old five (DEC-U52). The integrator
  places it (after PS1.3, PS1.4 and PS5.1).

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| The chapter files | a person or an agent edits them | CUE files `se/process/chapters/5-8/ch5.cue`, `ch6.cue`, `ch7.cue`: `#PughMatrix: #Step & {name, inputs, model: {...}}`, then `uses: "5.1": #PughMatrix` | | |
| The embedded chapters | another module of SE (the later switch, PS1.2) | Go value `processfiles.Chapters` (`embed.FS` of `se/process/chapters/`, all sub-folders) | | the `.cue` files |
| Load the chapters | the tests now; later `process.Installed` | Go call `process.Load(fs.Sub(processfiles.Chapters, "chapters/5-8"))` (PS1.1, unchanged) | the files | `*Model` and `[]msg.Finding` |
| Read a step | the caller of a load | Go call `Model.Uses()` (PS1.1) | none | `[]Use` as in PS1.1, plus new `Model *StepModel`: `suppliers`, `inputs`, `process`, `outputs`, `customers`, `enablers` (lists of text), `why`, `skip` (text). `nil` for a step with no model. |
| A fault | the caller of a load | `msg.Finding` (PS1.1) | | rule `process.model` for an unknown row in `model` |
| The reference | the test only | file `board-export/work.md`, section "Step models", read from the repository as `se/tests/contracts` does | | |

No CLI command, NATS subject, MCP tool, HTTP route or hub value is added or changed. No port is called. The hub
value `steps/resolved` (Process steps) does not carry the text yet; that is PS1.2's guidance per step.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | Schema: `#StepDef` gets `model?: #StepModel`. `#StepModel` is closed: `suppliers`, `inputs`, `process`, `outputs`, `customers`, `enablers` as `[...string]`, `why` and `skip` as `string`. The board's "Skip rule" and "Skip" are both `skip`; "Why the step pays" is `why`. | One place per step. The rows nest under `model`, so the row "Inputs" (text) does not clash with the step's `inputs` (step ids, WQ1.1). | Fields at the top of the step: `inputs` would mean two things. Text in guidance files: PS1.2's job, and two sources. |
| C2 | `Use` gets `Model *StepModel`, decoded in `resolve`, cloned in `Uses`. A few lines in `se/internal/process/model.go`, outside the card's `where`. | A reader needs the text without its own CUE code. | Read the text with CUE in the test only: then no reader of SE can get it. |
| C3 | One definition per step, named after the step (`#PughMatrix`, `#WhenStuck`), each `#Step & {...}`, used once under the board's id. | PS1.1's definition hash then covers the text: a changed method makes its step out of date (F43; WQ1.1 W3 and W5). | Inline `#Step & {...}`: every use has `#Step`'s hash. A parameterised definition: no step of 5 to 7 is used twice. |
| C4 | One file per chapter: `ch5.cue`, `ch6.cue`, `ch7.cue` in `se/process/chapters/5-8/`. No `ch8.cue`. | The card's `where`; one file per chapter is what a person looks for. | One file per step: 18 small files. An empty `ch8.cue`: shows nothing that earns its place (DEC-U62). |
| C5 | `name` is the step model's title, word for word: "Synergies (combination search, then the winner)", "Spikes (optional)". | The card: the step models are the source. | The chapter list's short name ("5.3 Selection"): another source. A field `optional`: no schema field and no reader; the row `skip` says it. |
| C6 | Row text word for word. A list row becomes a list: one item per `<br>` line, without the "- " or "1. " in front; the order stays. Backticks, quotes and arrows stay. | Nothing lost, nothing added. The order is the process's order. | Keep the numbers: the list order says it. Rewrite to the house style: that is a content change, not a port. |
| C7 | `inputs` holds the step ids that start a supplier line: "4.4 and Gate 4" gives `4.4`, "7.2 and 7.3" gives both. Chapters ("Chapter 3"), gates, the person and tools are not inputs. | WQ1.1 derives unknown from the input steps. The gates are PS5.1's; their links come with them. | Derive `inputs` in CUE from the text: needs the `regexp` package, and PS1.1's loader takes no imports. A gate id now: PS5.1 names the gates. |
| C8 | `owns`, `tags` and `template` stay empty; `kind` is `step`; `repeatable` is false, also for chapter 7. | The board names outputs in words, not paths, and no tags or templates. Chapter 7 repeats per package, and the Work queue tracks packages, not the step. | Invent paths such as `ch5/pugh.md`: the project layout is not decided here. |
| C9 | The CUE is written once by a script in the session's scratchpad. I check it by eye and the test checks it. The script is not kept. | After the port, CUE is the source (the question above). | Keep a generator: then the board stays the master. |
| C10 | The embed is one value `processfiles.Chapters` with `//go:embed chapters`, for every chapter folder. My tests load only `chapters/5-8`. | PS1.3 adds `chapters/1-4` to the same value. A test of mine must not depend on files another package adds (brief). | One value per folder: two embeds to merge. |

## Ports and message types

No port. Types: `msg.Finding`; `process.Use` and the new `process.StepModel`. No contract row.

## Tests

`se/process/chapters_5_8_test.go` (package `processfiles_test`, in memory, reads the export as `se/tests/contracts`
does):

- C-1 `TestChapters5To8Resolve` (the card): loading `chapters/5-8` gives no finding and 18 uses, `5.1` to `7.4` in
  order, each of kind `step`, with the board's title as its name and a model.
- C-2 `TestEachStepModelRowInOneStep` (the card): each of the 18 tables of the export, each of its eight rows, is
  equal to the row of exactly one use, after the list split of C6. No use has a step model that the export lacks.
- C-3 `TestInputsAreTheSupplierSteps` (C7): each use's `inputs` are the step ids that start its supplier lines, in
  their order.
- C-4 `TestTextChangeTouchesOnlyItsStep` (C3): with one process line of 5.1 changed in a copy, 5.1's definition hash
  changes and every other hash stays.

`se/internal/process/model_test.go` (schema, C1 and C2):

- M-10 `TestStepModelRead`: a use with a `model` gives it in `Use.Model`; a use without one gives `nil`.
- M-11 `TestUnknownStepModelRowRefused`: a row `risks` in `model` gives one finding, rule `process.model`, at the
  use's file and line.

PS1.1's tests M-1 to M-9 stay green: the installed process has no `model`.

## Open

- Finding for PS1.3: use the same `model` field (C1), one definition per step (C3) and the embed value
  `Chapters` (C10). Two test helpers that read the export may come out of the two packages; the second to merge
  keeps one.
- Finding for PS5.1: the supplier lines name gates ("Gate 4", "Gate 5"); the gates' links to their steps come with
  PS5.1. Each chapter's "Kickoff" with its goals and its "Passes when" list are not step models; they belong to
  the gate or chapter definition.
- Finding for the later switch: once all chapters load together, a test should check that every input names a
  use, and that no definition name is used twice.
