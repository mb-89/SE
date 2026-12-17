---
id: PS1.2
title: Guidance per step
group: PS1
serves: [F8.a, DEC-6b, DEC-6e]
in: [PS1.1]
where: [se/internal/process/guidance.go]
estimate_min: 180
---
# PS1.2 Guidance per step

Outcome: when a step opens, SE gives it exactly the guidance and tools its tags pick, and SE can say which version
of each note that use got.

## For the person

- A guidance note is a Markdown file under `se/process/guidance/`, with `name`, `description`, `kind` (skill,
  rule or tool) and `tags`. Each folder name is a tag too (old SE's rule).
- A note reaches a step use that has **all** of the note's tags. A derived step has its parent's tags and its own,
  so it gets the parent's notes and its own. General notes come before specific ones.
- **CUE does the logic** (your rule): it picks the notes, orders them, and computes each note's digest and the pin
  check. Go only reads the files, hands them to CUE and reads the answer.
- **Pinned per use (DEC-6b):** a pins file lists, per use, each note it got with the digest of its text. A note that
  changed since its pin gives a warning on that use, naming the note, until the use is pinned again.
- **Question for you:** a changed note is **flagged**, not frozen: the use gets the new text and a warning. Do you
  agree? Rejected: a copy of the pinned text kept in the project (two sources of one note, DEC-U52).
- Removed (DEC-U52): `se/internal/guidance/guidance.json` and its lookup by step id. Its five notes for step 6.1
  move into tagged note files; `se explain` and the agent's step context read the new resolution.
- Left out: the hub writer of `steps/resolved` (the process module on the hub), a project's own guidance and its
  pins file (with a project's CUE process), overrides between notes, the delivery to the agent (AB1.4).

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Resolve the guidance | another module of SE (guidance, later the process module on the hub and AB1.4) | Go call `process.Resolve(m *Model, fsys fs.FS)` | the loaded model (PS1.1) and a file system with `guidance/**/*.md` and the pins file `pins.cue` | `*Resolution` and `[]msg.Finding` |
| One use's guidance | the caller of `Resolve` | Go call `Resolution.Use(id string)` | a use id | `Resolved`: `id`, `notes` (`name`, `kind`, `description`, `tags`, `path`, `digest`, `text`), `tools`, `template`, `drift` (the note names whose digest differs from the pin) |
| The value `steps/resolved` | the caller of `Resolve` (the hub writer is a later package) | Go call `Resolution.Steps(states map[string]string)` | the state per use id from the state element; a use not named is `not started` (a gate: `not ready`) | `[]msg.Step`: `id`, `kind`, `state`, `guidance` (note names in order), `tools`, `parameters` (the use's `with`), `templates` |
| The installed guidance | `guidance.StepContext` | Go call `process.InstalledGuidance()` | none: files embedded from `se/process/installed/` and `se/process/guidance/` | `*Resolution` and `[]msg.Finding` |
| Write the pins again | a developer or an agent after a change of a note | `go test ./internal/process -run TestInstalledPins -update` | none | `se/process/installed/pins.cue` rewritten; its diff is what a reviewer reads |
| The step context (unchanged shape) | the agent | the call `E3.step_context` (`{"step": "6.1"}`) | `step` | `skills`, `rules`, `tools`, `template`; the notes also go into the chat's load ledger |
| What was loaded | the person or the agent | `se explain` | none | the notes loaded for the step, each with why (`tags <tags>`) and source |
| A fault | the caller of `Resolve` | `msg.Finding` | | `rule` `process.guidance` (a bad note: error; a note no use gets: warning) or `process.pin` (drift: warning), `path`, `line`, `cause`, `expectation`, `remedy` |
| The note files | a person or an agent | Markdown with YAML front matter: `name`, `description`, `kind`, `tags` | | |

No CLI command, NATS subject, MCP tool or HTTP route is added.

## What the package does

It reads the guidance notes, lets CUE pick each use's notes by tags, order them and check them against the pins,
and gives the result per use and as the value `steps/resolved`. It replaces the old lookup by step id
(`guidance.json`) and keeps the answer of `E3.step_context` and `se explain`.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| G1 | The selection, the order, the digests, the pin check and the orphan check are written in CUE, in `se/process/model/guidance.cue`, embedded beside `step.cue`. Go fills `notes` and reads `resolved`. | The person's rule: where CUE provides the logic, use CUE. CUE has comprehensions, `list.Sort`, `crypto/sha256` and `encoding/hex`. | The selection in Go: logic written twice, once in the schema's terms and once in Go. |
| G2 | A note is Markdown with YAML front matter: `name` (unique, lowercase words joined by `-`), `description`, `kind`: `skill`, `rule` or `tool`, `tags` (a list). CUE's `#Note` checks it. Go only splits the front matter from the body; CUE's YAML decoder reads it. | DEC-6a: items stay Markdown with YAML front matter. Old SE: every note is also a skill (`name`, `description`). | A note in CUE: a person reads and writes Markdown. A template kind: the step's `template` field names it (PS1.1). |
| G3 | Each folder under `guidance/` is a tag. The note's tag set is its folders and its front matter tags. | Old SE's rule; PS7 already places notes in `se/process/guidance/chat/`. | Front matter tags only: the folder repeats in every note. |
| G4 | A note reaches a use that carries all of the note's tags. A note with no tags reaches every use. | Old SE's rule (R6.1); DEC-6e: a derived step inherits its parent's tags, so guidance narrows to the step. | Any shared tag: a general step would get every specific note. Step ids as tags (old `guidance.json`): a note must name every step again. |
| G5 | Order: fewer tags first, then by name. | Old SE: general before specific, so a specific note comes after the rule it narrows. Folder depth is part of the tag count. | Overrides between notes: no note needs one yet; a later package adds it with a test. |
| G6 | Pins: `pins.cue` holds `pins: "<use>": "<note>": "<digest>"`. The digest is the SHA-256 of the note's text, first 12 hex digits, as in PS1.1. CUE gives per use the `drift`: a picked note with another or no pin, and a pinned note no longer picked. Drift is a warning `process.pin` on the use. | DEC-6b: SE can say exactly which guidance a use got. Old SE: a committed pin table whose diff a reviewer reads. | Freeze the old text: needs a copy of every note in the project (DEC-U52). A drift as an error: a note fix would stop every project until it pins again. This is the question above. |
| G7 | SE's installed pins are `se/process/installed/pins.cue`, committed. `TestInstalledPins` fails on any drift; `-update` writes the file again. A project's own pins file comes with a project's CUE process (PS1.1's finding). | The same pattern as `registry`'s `-update` fixture. No port is needed: no file is written at run time. | A pins writer at run time now: it needs `vc/write` or `items/put`, and no project process is read yet. |
| G8 | A note that reaches no use is a warning `process.guidance`, naming the note and its tags; the remedy says to fix its tags or delete it. A note CUE refuses (no name, unknown kind, two notes of one name) is an error with the note's file. | Old SE's "no orphan note" check; Q5. | An orphan as an error: a note may be written before its step. |
| G9 | `Resolution.Steps(states)` gives `steps/resolved`. `parameters` is the use's `with`; `templates` maps the use's template to its version. Template versions come with PS2.2; until then the version is the template file's digest where one exists, else the map is empty. The state is an input from the state element. | The card names `steps/resolved`. State and change requests are other packages' work. | Compute the state here: the state element owns checkpoints and change requests. |
| G10 | Port, then remove (DEC-U52): `guidance.json` and `notes()` go. `StepContext` reads `process.InstalledGuidance()`. The five notes of step 6.1 become files under `se/process/guidance/interfaces/`; step 6.1 gets the tag `interfaces` and the template `contract` in `installed/steps.cue`. The ledger's why becomes `tags <tags>`. | No two sources. The S2 case of `E3.step_context` stays as it is. | Keep `guidance.json` as a fallback: grandfathering (DEC-U52). |
| G11 | No hub port is called. Contract rows of `steps/resolved` built: "step 6.3 in work", the default, the invariant. Skipped: "CR-4 at chapter 3" (state `out of date` and `changes` belong to the change request and out of date packages). | Brief: build only what the package calls. | |

## Draft of a note (DEC-U65)

`se/process/guidance/interfaces/des-004.md`:

```markdown
---
name: des-004
description: The interface rule of step 6.1. Load it before you write a contract.
kind: rule
tags: []
---

Each interface between two elements has one contract with an example and an error case.
```

Its tags are `interfaces` (its folder). It reaches step 6.1, which has the tag `interfaces`.

## Ports and message types

No hub port. Types: `msg.Step` (the value `steps/resolved`), `msg.Finding`.

## Tests

`se/internal/process/guidance_test.go` (in memory, `fstest.MapFS`):

- G-1 `TestSessionLoadsOnlyItsStepsGuidance` (the card, F8.a): two steps with different tags and notes for each.
  Each use gets only its own notes; `StepContext` puts only them into the chat's ledger.
- G-2 `TestNoteNeedsAllItsTags`: a note tagged `a`, `b` reaches a use tagged `a`, `b`, `c`, not one tagged `a`.
- G-3 `TestFolderNamesAreTags`.
- G-4 `TestDerivedStepGetsParentsGuidance` (DEC-6e): a derived step gets its parent's notes and its own.
- G-5 `TestGeneralBeforeSpecific`: the order by tag count, then by name.
- G-6 `TestChangedNoteDrifts` (DEC-6b): a changed note text gives a `process.pin` warning on each use that got it,
  and no other use; a pin for a note no longer picked drifts too.
- G-7 `TestInstalledPins`: the installed guidance has no drift; `-update` writes `pins.cue`.
- G-8 `TestBadNoteRefused`: no name, an unknown kind, and two notes of one name each give an error with the file.
- G-9 `TestOrphanNoteWarns`.
- G-10 `TestResolveCost`: the instruction count of 200 uses and 100 notes stays under a budget (DEC-U38).

`se/internal/process/resolved_contract_test.go` (contracts.md, process, `steps/resolved`):

- C1 Writes example "step 6.3 in work": with 6.3 in work, the value meets `then` and `#Steps`.
- C3 Writes the default: with no process, the value is empty.
- C4 Writes within the invariant: every step of the installed process meets `#Steps`.

`se/internal/guidance/guidance_test.go`: `TestStepContext` and `TestExplainFromTheLedger` ported to the new why. The
S2 case of `E3.step_context` passes unchanged.

## Changes at bless

None: the person blessed the design input with no changes. The integrator added the card's grown do-text: steps/resolved
carries the step model, its writer fills `inputs`, `owns` and `def_hash` from `process.Use`, and the resolved hash
goes into `SE-Inputs` too. See "Open".

## Red

Run against a stub `guidance.go` with the types and empty functions, so each test compiles and fails on behaviour:

- G-1: `guidance_test.go:96: no use ch5/kickoff`
- G-2: `guidance_test.go:110: no use ch5/gate`
- G-3: `guidance_test.go:128: no use ch5/kickoff`
- G-4: `guidance_test.go:136: no use ch5/gate`
- G-5: `guidance_test.go:150: no use ch5/gate`
- G-6: `guidance_test.go:163: no pins`
- G-7: `guidance_test.go:206: no use 6.1`
- G-8: `guidance_test.go:231: guidance/a.md: no error finding with its file: []` (and b, c, d)
- G-9: `guidance_test.go:241: findings: []`
- G-10: `guidance_test.go:264: no use s3`
- C1: `resolved_contract_test.go:51: steps = []`
- C4: `resolved_contract_test.go:85: steps = 0, uses = 0`
- C3 passed against the stub: an empty value is also its expectation.
- `guidance.TestSessionLoadsOnlyItsStepsGuidance` was written after the port, so it has no red line.

## Design output

Outcome: when a step opens, SE gives it exactly the guidance and tools its tags pick, and SE can say which version
of each note that use got. **Reached** for SE's installed process and guidance. A project's own guidance and pins
are not read yet.

### For the person

- Guidance notes are Markdown files under `se/process/guidance/`. A note reaches a step that has all of its tags.
  Each folder is a tag. CUE picks, orders, hashes and checks the pins; Go only reads the files.
- Each use is pinned: `se/process/pins.cue` lists each note a use got, with the digest of its text. A changed note
  gives a warning on each use that got it. A test fails until the pins are written again.
- The old `guidance.json` is gone. Step 6.1 gets the tag `interfaces` and its four notes from tagged files.
- Two visible changes to the old answer of the step context: the tools come in name order (`iface check`, then
  `iface list`), and step 6.1 names no template. A template on the step would make the check demand
  `templates/contract.md`, and DEC-U65 says no step gets a template before the template exists. The old case
  S2.r2b is changed to match.
- Not built, because it needs WQ1.1's code: `steps/resolved` carrying `inputs`, `owns`, `def_hash` and the step
  model, and the resolved hash in `SE-Inputs`. See "Open".

### What was built

- `se/process/model/guidance.cue`: `#Note`, the selection, the order, the digests, the pins check and the orphans.
- `se/internal/process/guidance.go`: `Resolve`, `InstalledGuidance`, `Resolution.Use`, `Uses`, `Steps`, `Pins`;
  `Note` and `Resolved` (which holds the whole `Use`: inputs, owns, both hashes and the step model).
- `se/process/guidance/interfaces/`: the four notes of step 6.1. `se/process/pins.cue`: their pins.
  `se/process/process.go`: embeds both as `Guidance`. `se/process/installed/steps.cue`: 6.1 has the tag `interfaces`.
- `se/internal/guidance/context.go`: `StepContext` reads the resolution; `guidance.json` and its lookup are removed.
- Tests: `se/internal/process/guidance_test.go` (G-1 to G-10), `resolved_contract_test.go` (C1, C3, C4),
  `se/internal/guidance/guidance_test.go` (the card's test at the ledger, and the ported explain tests).
- `gofmt`, `go vet ./...` and `go test ./...` in `se/` pass after the merge of the base. G-10: 1.52 billion
  instructions for 200 uses and 100 notes, budget 2.83 billion.

### How it differs from the design input

- **Tool and rule names may have blanks** (`iface check`); a skill's name stays one word joined by `-`, as a harness
  names a skill. The step context keeps the old tool names this way.
- **No template on step 6.1** (above). The design input had moved the old `contract` template onto the step.
- **The pins file is `se/process/pins.cue`**, not `installed/pins.cue`: one embed holds the notes and their pins,
  and the process loader does not read the pins as process files.
- **No pins file means nothing is pinned yet**, so nothing drifts. With a pins file, a use missing from it drifts.
- **Order:** fewer tags first, then by name (as designed); ties by path are not needed.
- **Speed:** the notes go into CUE in one fill, and the notes are picked once per distinct tag set. Filling note by
  note took 14.6 s for 80 uses and 40 notes, because each fill evaluates the whole value again.
- `templates` in `steps/resolved` is always empty until template versions exist (PS2.2).

### Findings for later packages

- WQ1.1 (or the merge of WQ1.1 and PS1.2): `steps/resolved` should take `inputs`, `owns` and `def_hash` from
  `Resolved.Use`. They are there; `msg.Step` and `#Step` do not have the fields yet.
- WQ1.1's `InputHash`: add a line `resolved <res_hash>` beside `definition <def_hash>`. Every step written as
  `#Step & {...}` shares one definition hash, so only the resolved hash sees a change of the step's own values.
- AB1.4: give the agent `Resolved.Notes` (name, kind, text); the ledger's why is now `tags <tags>`.
- PS1.3, PS1.4, PS5.1: a step gets guidance only through its tags. The chapters' steps have no tags yet.
- A project's own guidance and pins: read them beside the project's CUE process (now read by the base), and give
  the project a way to pin again. `StepContext` reads SE's installed guidance by step id, also in such a project.
- CUE: `FillPath` evaluates the whole value each time. Fill once with a Go map, not in a loop.
- Contract row skipped: `steps/resolved` "CR-4 at chapter 3" (state and change requests are other packages').

### Time

- **Work:** 85 min: design input 25, tests 15, CUE logic and resolver 25, port of the step context 10, output 10.
- **Overhead:** 35 min: reading the brief, card, records, PS1.1, PS1.3 and WQ1.1; two merges of the base; reports;
  waiting for test runs.
- **Lost:** 25 min: the CUE resolve too slow and out of memory (a fill per note) 15, a field that hid the top-level
  `notes` 3, the template on step 6.1 set and taken back 5, a test expectation fixed twice 2.

## Open

- The resolved hash in `SE-Inputs` (the second finding): WQ1.1's `InputHash` is merged now, but a new line there
  changes the input hash of every existing checkpoint, so it is left to a package that owns `work/state`. Nothing
  for the person.

## Merge port

After WQ1.1 was merged, a `step` message carries no state: the Work queue owns it (`work/state`).

- `Resolution.Steps` sends no state for a step. A gate keeps its gate state (default `not ready`) until PS5.1; the
  argument now takes only the gates' states.
- `Steps` now fills `inputs`, `owns` and `def_hash` from the use, as the card asked (the first finding above is done).
- Deviation from the accepted output: a step message no longer has `not started` or another state. Nothing else of
  PS1.2's behaviour changes.
- Checks: `gofmt`, `go vet ./...`, `GOOS=windows go vet ./...`, `go test -count=1 ./...` in `se/` and
  `ch6/i2/verify65.py` (errors 0) pass.
