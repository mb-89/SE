---
id: PS1.4
title: Chapters 5 to 8 in CUE
group: PS1
serves: [F43]
in: [PS1.1, PS1.3]
where: [se/process/chapters/5-8/]
estimate_min: 120
---
# PS1.4 Chapters 5 to 8 in CUE

| Version | Event | What changed |
|---|---|---|
| 1 | Initial version | |
| 2 | Aligned with PS1.3's design input (the integrator) | Same row form, kickoff, owned folders, tags and input check as PS1.3. PS1.4 depends on PS1.3. One choice is left for the person: whether a step model change makes its step out of date. |

Outcome: an agent or SE can read the method of each step of chapters 5 to 7 from SE's process in CUE, not from the
board. That is the suppliers, inputs, process, outputs, customers, enablers, why it pays and when to skip it, with
each step linked to the steps it takes from.

## For the person

- The 18 step models of the board's chapters 5 to 7 (5.1 to 5.6, 6.1 to 6.8, 7.1 to 7.4) become 18 CUE steps.
  The text of each row is copied word for word. A test proves that each row of the export is in exactly one step.
  Each chapter also gets its kickoff (`5.0`, `6.0`, `7.0`) from PS1.3's shared `#Kickoff`.
- **Chapter 8 has no steps:** the board has no chapter 8 and no chapter 8 step model. I port nothing for it and
  invent nothing. The gate preparation steps (5.7, 6.9, 7.5), the gates and the "Passes when" lists belong to
  PS5.1, which also makes the chapters SE's installed process.
- **Question for you (PS1.3 and PS1.4 together):** does a change of a step model make its step out of date? The
  first of the two packages built implements your answer; the other follows.
  - **No (recommended):** the model is the use's values and changes only its resolved hash. A fixed typo does not
    reopen the step and the steps after it; PS1.2 flags changed guidance.
  - **Yes:** one CUE definition per step, so a change of its model shows as out of date (F43).
- The schema change is PS1.3's (one optional block `model` with the eight rows; CUE refuses an input that names no
  step). PS1.4 uses it and adds nothing to the schema.
- PS1.4 now depends on PS1.3. Steps 5.1 to 5.5 take steps 4.1 to 4.4, and the CUE input check refuses an input
  that names no step. So chapters 5 to 7 load only together with chapters 1 to 4.
- Risk: until you remove the step models of chapters 5 to 7 from the board, they exist twice. The test keeps the
  two equal. After you remove them, the CUE files are the only source (DEC-U65).

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| The chapter files | a person or an agent edits them | CUE files `se/process/chapters/5-8/ch5.cue`, `ch6.cue`, `ch7.cue`: `uses: "5.1": #Step & {name, inputs, owns, model: {...}}` and `uses: "5.0": #Kickoff & {with: chapter: 5}` | | |
| The embedded chapters | the tests now; PS5.1's switch later | Go value `processfiles.Chapters` (`embed.FS` of `se/process/chapters/`, PS1.3) | | the `.cue` files |
| Load the chapters | another module of SE | Go call `process.Load(fsys)` (PS1.1, unchanged) on `chapters/kickoff.cue`, `chapters/1-4/` and `chapters/5-8/` | the files | `*Model` and `[]msg.Finding` |
| Read a step | the caller of a load | Go call `Model.Uses()`; `Use.Model *StepModel` (PS1.3): `suppliers`, `inputs`, `process`, `outputs`, `customers`, `enablers`, `why`, `skip`, each a list of lines; nil for a kickoff | none | `[]Use` |
| A fault | the caller of a load | `msg.Finding`, rule `process.model` (PS1.3) | | the use's file and line |
| The reference | the test only | file `board-export/work.md`, section "Step models", read from the repository as `se/tests/contracts` does | | |

No CLI command, NATS subject, MCP tool, HTTP route or hub value is added or changed. No port is called. The hub
value `steps/resolved` does not carry the step model yet (PS1.3's finding for PS1.2 and AB1.4).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | Use PS1.3's schema: `model?: #StepModel`, its `Use.Model`, its input check and its `#Kickoff`. Add nothing to the schema. | One schema for all chapters. | My first version's own `model` field: the same thing twice. |
| C2 | One file per chapter: `ch5.cue`, `ch6.cue`, `ch7.cue` in `se/process/chapters/5-8/`, `package model`. No `ch8.cue`. | The card's `where`; PS1.3's form. | An empty `ch8.cue`: it shows nothing that earns its place (DEC-U62). |
| C3 | Steps are inline uses `#Step & {...}`. The step model is the use's text: its change moves the resolved hash, not the definition hash (PS1.3 C4). If the person answers Yes, each step becomes its own definition. | One rule for all chapters; a typo fix does not reopen work. | One definition per step (version 1 of this file): see the question. |
| C4 | `name` is the step model's title, word for word: "Synergies (combination search, then the winner)", "Spikes (optional)". | The card: the step models are the source. | The chapter list's short name ("5.3 Selection"): another source. |
| C5 | Rows as in PS1.3 C3: a list of the row's lines, split at `<br>`, a leading "- " removed, numbering kept. "Skip rule" and "Skip" both go to `skip`; "Why the step pays" to `why`. Every row except `skip` is non-empty (CUE refuses an empty one). | One form for all chapters. | Rewrite to the house style: a content change, not a port. |
| C6 | `inputs`: the chapter's kickoff, then the step ids that start a supplier line, in their order. "4.4 and Gate 4" gives `4.4`; "7.2 and 7.3" gives both. Chapters, gates, the person and tools are not inputs. | PS1.3 C5. WQ1.1 derives unknown from the input steps. | Gate ids now: PS5.1 names the gates. |
| C7 | `owns`: one folder per step, `ch<N>/<name in lowercase, words joined by ->/`, without a part in brackets: `ch5/pugh-matrix/`, `ch5/spikes/`, `ch5/synergies/`, `ch7/when-stuck/`. The kickoff owns `ch<N>/kickoff/` through `#Kickoff`. | PS1.3 C7: a checkpoint commits only owned files; no two steps own the same path. | Paths from the board's output words: the board names no files. |
| C8 | Tags: `chapter-<N>` on every use of the chapter, by the CUE pattern of PS1.3 C8. No method card tags: the Enablers rows of 5 to 7 name skills and tools, no method card that has guidance yet. | PS1.3's form. | A tag per enabler: no guidance asks for it. |
| C9 | `kind` is `step`, `repeatable` false, also for chapter 7, and `template` empty. | Chapter 7 repeats per package; the Work queue tracks packages, not the step. The board names no templates. | Chapter 7 repeatable: it would never block, so a gate could pass with it open. |
| C10 | The CUE is written once by a script in the session's scratchpad. I check it by eye and the test checks it. The script is not kept. | CUE is the source after the port. | Keep a generator: then the board stays the master. |

## Ports and message types

No port. Types: `msg.Finding`, `process.Use`, `process.StepModel` (PS1.3). No contract row.

## Tests

`se/process/chapters5to8_test.go` (package `processfiles_test`, on the embedded files; it loads
`chapters/kickoff.cue`, `chapters/1-4/` and `chapters/5-8/`, because the inputs need chapter 4):

- C-1 `TestChapters5to8Resolve` (the card): no finding. The uses `5.0` to `7.4` are there in order, each step of
  kind `step` with the board's title as its name and a model, each kickoff a `#Kickoff` use with its chapter.
- C-2 `TestStepModelRowsInOneStep5to8` (the card): each row of each step model table of 5.x to 7.x in the export
  is, line by line, in the matching field of exactly one use's `model`. No use of 5 to 7 has a model that the export
  lacks.
- C-3 `TestSupplierStepsAreInputs5to8` (C6): each use's `inputs` are its kickoff and the step ids that start its
  supplier lines, in their order.
- C-4 `TestOwnsDisjoint5to8` (C7): no owned path of a use of chapters 1 to 7 is a prefix of another's.

The schema tests are PS1.3's (M-10 to M-12). If PS1.3's test helper that reads the export is merged, my tests use
it; I add no second one.

## Open

- For the person, through the integrator: the question above, for PS1.3 and PS1.4 together.
- For PS5.1: the supplier lines name gates ("4.4 and Gate 4", "Gate 5" in customers); the gates' links come with
  PS5.1, and so do the "Passes when" lists of chapters 5 to 7.
