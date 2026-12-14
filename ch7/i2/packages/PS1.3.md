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
| 2 | Aligned with PS1.4 before the bless | One definition per step; `why` and `skip` as text; the installed switch moves to PS5.1. |

Outcome: SE knows the steps of chapters 1 to 4 as process data. An agent can load each step with its name, inputs,
owned folder and, for 4.1 to 4.4, its full step model, instead of reading the board.

## For the person

- SE gets the steps of chapters 1 to 4 in CUE, as written on the board: 20 steps and four kickoffs. Steps 4.1 to 4.4
  also carry their step model, row by row: suppliers, inputs, process, outputs, customers, enablers, why, skip rule.
  Chapters 1 to 3 have no step models on the board, so their steps have none.
- **Schema change (PS1.1's `step.cue`), for your bless, shared with PS1.4:** a step gets an optional block `model`
  with the eight rows. CUE refuses a step model with a missing row (`skip` may be left out). Rejected: the rows as
  Markdown guidance notes (the card says CUE), and a second top-level field beside `uses`.
- **Each step is its own definition** (`#FunctionStructure`, used once as `"4.1"`), as in PS1.4. So a change of a
  step's text makes that step out of date and the steps after it unknown (F43). Risk: a typo fix does the same.
  Rejected: inline `#Step & {...}`, where a text change shows nowhere.
- **Second schema change:** CUE refuses an input that names no step and is not a path (a path has a `/`). The
  finding names the use and its line. This also applies to a project's own process.
- The kickoff is defined once, `#Kickoff`, and used four times with its chapter (F43). Its id is `1.0` to `4.0`.
  Rejected: `kickoff-1` (does not sort with the chapter's steps).
- Left out: gate preparation (1.10, 2.4, 3.5, 4.5) and the gates. PS5.1 defines them; I hand it the four "Passes
  when" lists. So the chapters are not joined to each other through gates yet.
- SE's installed process does not change: it stays the five old steps. PS5.1 installs chapters 1 to 7 with the
  gates and removes the old five steps.
- Risk: until you remove the step models of chapters 1 to 4 from the board, they exist twice. A test keeps the two
  equal. After you remove them, the CUE files are the only source (DEC-U65).

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| The chapter files | a person or an agent | CUE files `se/process/chapters/1-4/ch1.cue` to `ch4.cue`, and `se/process/chapters/kickoff.cue` with `#Kickoff` | `uses: "<id>": #Step & {...}` or `#Kickoff & {with: chapter: <n>}` | |
| The embedded chapters | the tests now; later `process.Installed()` (PS5.1) | Go variable `processfiles.Chapters` (`embed.FS` of `chapters/`) | | the `.cue` files |
| Load the chapters | another module of SE | Go call `process.Load(fsys fs.FS)` (PS1.1, unchanged) | the chapter files | `*Model` and `[]msg.Finding` |
| A use with its step model | the caller of a load | Go call `Model.Uses()` | none | `[]Use` as in PS1.1, with a new field `Model *StepModel` (`suppliers`, `inputs`, `process`, `outputs`, `customers`, `enablers` as lists of lines, `why` and `skip` as text); nil for a step without a model |
| A fault | the caller of a load | `msg.Finding`, rule `process.model`, error | | the use's file and line; cause names the missing row or the unknown input |

No CLI command, NATS subject, MCP tool or HTTP route is added. The value `steps/resolved` does not carry the step
model yet (finding for PS1.2 and AB1.4).

## What the package does

It ports the steps of chapters 1 to 4 from `board-export/work.md` into CUE uses of PS1.1's schema. Each step gets
its own definition, its id, its name, the steps it takes, the folder it owns and its chapter tag. Steps 4.1 to 4.4 get their step model,
one list of lines per row. It does not use the old `model.toml` (the card's reference).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | One file per chapter: `se/process/chapters/1-4/ch<N>.cue`, all in `package model`. Each step is its own definition named after the step (`#Vision`, `#FunctionStructure`), `#Step & {...}`, used once under the board's id. `#Kickoff` in `se/process/chapters/kickoff.cue`, shared with PS1.4. | The card's `where`. One definition of the kickoff for eight chapters (F43). | One file for all four chapters: the diff of a chapter mixes with the others. `#Kickoff` in `step.cue`: it is SE's content, not the schema. |
| C2 | Step ids as on the board: `1.1` to `4.4`. The kickoff is `<N>.0`, name "Kickoff". Names as on the board. | The ids the person reads on the board. `<N>.0` sorts first in its chapter. | `kickoff-<N>`; one `kickoff` for all chapters (a project runs a kickoff per chapter). |
| C3 | `#StepModel` in `se/process/model/step.cue`, closed: `suppliers`, `inputs`, `process`, `outputs`, `customers`, `enablers` as `[string, ...string]`, `why` as text, an optional `skip` as text. `#StepDef` gets `model?: #StepModel`. Each list holds the row's lines as on the board, split at `<br>`, without the `- ` or `1. ` in front; the order stays. The same shape as PS1.4. | The card: step models into CUE. CUE checks that each row is there (the person's rule: CUE does the logic). Lines, not one text, so a diff shows the changed line. One shape for all chapters. | The rows as guidance notes (PS1.2 Markdown): not CUE, and the step model would sit apart from the step. A top-level `models:` field: `Load` reads only `uses`. |
| C4 | The step model is part of the step's definition (C1). A changed row changes the definition hash, so the step is out of date and its readers unknown (WQ1.1). | F43; PS1.4 does the same, so all chapters behave alike. | The model as the use's values (inline `#Step & {...}`): a changed method would show nowhere, since all such uses share `#Step`'s hash. |
| C5 | Inputs of 4.1 to 4.4 come from their Suppliers row: a supplier that names a step or a chapter's output is an input to the step that makes it. 4.1: `4.0`, `2.2`, `2.3`, `3.2`, `3.3`, `3.4`. 4.2: `4.0`, `1.1`, `1.5`, `1.6`, `3.2`, `3.3`, `3.4`. 4.3: `4.1`, `4.2`. 4.4: `4.1`, `4.3`, `3.2`, `3.3`. The person, the outside world and old systems give no input. | The board's suppliers are the inputs. The RAID register is written by 1.6 and 3.4. A change upstream then makes these steps unknown (WQ1.1). | Inputs from the board's order only: 4.2 would wait for 4.1, which it does not read. |
| C6 | Steps of chapters 1 to 3: each step takes the step before it, the first one its kickoff. | The board shows the order; the export loses which steps run side by side. | A guess at parallel steps from the export: not in the source. |
| C7 | Each step owns one folder `ch<N>/<name in lowercase, words joined by ->/`, for example `ch4/function-structure/`, `ch1/pr-faq-pressure-test/`. The kickoff owns `ch<N>/kickoff/`. No two steps own the same path. | A checkpoint commits only owned files, and the first owner wins (`ownerOf`). One folder per step holds every iteration. | One folder per chapter: every step of the chapter would own the same files. |
| C8 | Tags: each chapter file sets `chapter-<N>` on its uses by a CUE pattern on the id (`uses: [=~"^4\\."]: tags: ...`). Steps whose Enablers row names a method card get that card as a tag: 4.1 `function-structure`, 4.2 `decision-model` and `prioritization`, 4.3 `option-finders`, 4.4 `morphological-box`. | Tags pick guidance (PS1.2). CUE sets the chapter tag once per chapter. | No tags: chapter guidance could not reach its steps. A tag per finder: no note asks for it yet. |
| C9 | The input check is CUE in `step.cue`: a hidden field per use unifies the use's step inputs with the closed set of use ids. An unknown input gives "field not allowed" at the use's line. Inputs that hold a `/` are paths and are not checked. | The person's rule. Tried on PS1.1's loader: one finding at the use's line. A disjunction over all ids worked too, but its message lists every id. | The check in Go: CUE provides it. |
| C10 | Gate preparation and gates of chapters 1 to 4 are left to PS5.1. Their "Passes when" lists go to PS5.1 as a finding. | PS5.1's card: "Model gate preparation". A use of a definition that does not exist yet would be rewritten there. | Plain `#Step` uses now: PS5.1 would replace all eight. |
| C11 | No template is set. The templates of these outputs do not exist (DEC-U65: the template comes first). | No template, no content check. | Name templates that do not exist. |
| C12 | `Use` gets `Model *StepModel`, decoded from the `model` block (the same as PS1.4; the first built adds it). `se/process/process.go` embeds `chapters/` as one value `Chapters` (`//go:embed chapters`). `Installed()` does not change. | The test and later packages read the model from the use. PS5.1 switches the installed process. | Change `Installed()` now: SE's own projects would get chapters 1 to 4 and the old 6.x steps mixed. |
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
- P-6 `TestTextChangeTouchesOnlyItsStep` (C4): with one process line of 4.1 changed in a copy, 4.1's definition hash
  changes and every other hash stays.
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

- For PS1.4 (through the integrator): use `#Kickoff` from `se/process/chapters/kickoff.cue` and the input check
  (C9). Two differences remain: PS1.4 leaves `owns` empty and lets a row be empty; PS1.3 owns one folder per step
  (C7) and requires every row but `skip`. The second package to merge keeps one helper that reads the export.
- For PS5.1: the switch of the installed process; the four "Passes when" lists of chapters 1 to 4, and the gates that join the chapters (kickoff `<N>.0`
  then takes gate `<N-1>`).
- For PS1.2 and AB1.4: `steps/resolved` and the step context do not carry `model` yet.
