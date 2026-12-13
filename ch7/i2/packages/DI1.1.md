---
id: DI1.1
title: Design input check
group: DI1
serves: [F44.d, F57.b]
in: [MSG1.2]
where: [se/internal/checks/designinput/]
---
# DI1.1 Design input check

## What the package does

It checks a design input against the design input shape of `prelim/README.md`. A missing front matter field, a
missing section and a goal with no test in the test plan each give one finding. A spike is checked against the
spike shape (claim, prediction, what refutes it, budget). The check is part of the Checks element: it reads
`items/changed` and checks each changed design input, and it calls `items/query` to check every design input.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | The check takes a `msg.Item` (front matter in `fields`, Markdown in `body`) and gives `msg.Finding`s. `Parse` makes the item from the bytes of a file, as the items element does. | The element gets items from the hub, never files. One function serves the hub, the tests and a run over files. | Read files from disk: the Checks element then needs a files door for what the items element owns. |
| D2 | A design input is an item whose template starts with `design-input`, or whose path has a folder `design-input`. | The preliminary inputs have no `template` field. The folder is how SE writes them today. | Only the template: no preliminary input would be checked. |
| D3 | A spike is an item whose id is `SP` and a number. It has the spike shape: `Claim`, `Prediction`, `What refutes it`, `Budget`, `Builds on`, `Sources`. | `prelim/README.md`: spikes have the spike shape of step 5.2. The ids tell them apart (plan.yaml). | A `kind` field: the inputs do not have one. |
| D4 | Fields: `id`, `title`, `status`, `element`, `serves`, `in`, `review`. A field is missing when the key is absent, or when a text field is empty. An empty list (`in: []`) is allowed. | A package with no input is legal. | Empty lists as missing: a root package then always fails. |
| D5 | Sections are the `## ` headings, compared without case. Extra sections are allowed. `Align notes` is optional. | The shape fixes content, not form (README). LN1 has an extra section. | Exact order: no rule in the README asks for it. |
| D6 | A goal is a line in "Goals and non-goals" that starts with `G<n>` (after a list mark). A goal has a test when "Test plan" names it, alone, in a list (`G1, G2`) or in a range (`G1 to G3`, `G1-G3`). | The preliminary inputs use all three forms. | One line per goal: 7 of 24 inputs would fail on form only. |
| D7 | Rules `design-input.field`, `design-input.section`, `design-input.goal-test`; severity `error`; finding id `<rule>/<path>/<what>`; a goal's finding has its line in the file. | Q5 shape of `findings/checks`; ids keyed per thing, so one fix closes one finding. | One finding per file: the person cannot see what is missing. |
| D8 | The element reads `items/changed` (reader) and calls `items/query` with `{template: design-input}` (caller), as the instance `checks`, actor `agent`. | `wiring.yaml`: `checks.items` and `checks.query`. The actor of an element's ask is `agent`, as the items element does for `vc/read`. | A new port: the contracts have none for this. |

## Ports and message types

Instance `checks` of `wiring.yaml`: reader of `items/changed` (type `item`); caller of `items/query` (ask `request`,
answer `item`). It gives `finding` messages. Publishing them on `findings/checks` is the Checks element's writer,
not this package.

## Tests

In `se/internal/checks/designinput/designinput_test.go`:

- T1 `TestPreliminaryInputsPass` (card): every file of `prelim/design-input/` gives no finding.
- T2 `TestPlantedMissingSection` (card): an input with "Story" removed gives one finding, rule `design-input.section`.
- T3 `TestPlantedMissingField` (card): an input with `element` removed gives one finding, rule `design-input.field`.
- T4 `TestPlantedGoalWithoutTest` (card): an input whose test plan drops G2 gives one finding, rule
  `design-input.goal-test`, with the line of G2.
- T5 `TestGoalRanges`: `G1 to G3`, `G1-G3` and `G1, G2` cover their goals.
- T6 `TestSpikeShape`: a spike with no "Budget" gives one section finding; package sections are not asked of it.
- T7 `TestNotADesignInput`: an item of another template gives no finding.
- T8 `TestFindingsMeetTheType`: each finding passes `msg.Finding.Check` and the kit's `Sends` against
  `finding/a-link-that-names-no-item.yaml`.

Contract tests (`ch6/i2/verification.md`, DI1.1: `items/changed` 3, `items/query` 2), in `contract_test.go`:

- C1 `items/changed` reads the default: no writer; the reader gets the empty default, not provided, and does not fail.
- C2 `items/changed` reads example "a hand edit of F12" (kit `Expects`).
- C3 `items/changed` refuses a newer major version with Q5.
- C4 `items/query` sends within assume: the ask has only `template` and `filter`, as texts; kit `Sends`.
- C5 `items/query` takes the answer of example "the interface requirements": the fake responder gives it; the caller
  does not fail.

## Red

The tests ran first against a stub: `Check`, `Parse` and `Applies` gave nothing; `Changed`, `ReadRaw` and `Query`
gave the error "not built". Each test failed:

- T1 `TestPreliminaryInputsPass`: `prelim/design-input/AB1.md is not taken as a design input` (one line per file).
- T2 `TestPlantedMissingSection`: `got 0 findings, want 1 of design-input.section: []`.
- T3 `TestPlantedMissingField`: `got 0 findings, want 1 of design-input.field: []`.
- T4 `TestPlantedGoalWithoutTest`: `got 0 findings, want 1 of design-input.goal-test: []`.
- T5 `TestGoalRanges`: `got 0 findings, want 1 of design-input.goal-test: []` (the uncovered G3 case).
- T6 `TestSpikeShape`: `got 0 findings, want 1 of design-input.section: []`.
- T7 `TestNotADesignInput`: `an item of the template design-input/1 is not taken as a design input`.
- T8 `TestFindingsMeetTheType`: `no finding to check: got 0, want 3: []`.
- C1 `TestContractChangedReadsTheDefault`: `Changed: [] not built; want no finding and no error`.
- C2 `TestContractChangedReadsTheExample`: `kit: the reader fails on message 1 of the fixture
  item/a-hand-edit-of-f12.yaml: not built`.
- C3 `TestContractChangedRefusesNewer`: `kit: want a refusal with cause, expectation and remedy (Q5), got the plain
  error not built`.
- C4 `TestContractQuerySendsWithinAssume`: `Query: not built`.
- C5 `TestContractQueryTakesTheExample`: `Query on the answer "the interface requirements": not built`.

Two failures after the first build came from the test. The reply of `TestQueryChecksTheAnswer` held an item with no
`type` stamp; the test now encodes it with `msg.Encode`. The kit refused section and field findings against
`finding/a-link-that-names-no-item.yaml`, because they have no line; a new fixture records a finding with no line.

Mutation checks after green: with ranges not read (`G1 to G3` counts only G1), T1 and T5 fail, with 17 failure
lines. With an empty list as a missing field, T1, `TestSampleIsClean` and `TestQueryChecksTheAnswer` fail.

## Output

**Built.**

- `se/internal/checks/designinput/designinput.go`: `Check` (an item of the hub), `CheckFile` (a file, with the line
  of each goal's finding), `Parse`, `Applies`, `Spike`, `ReadAt` and `Doc.Section` (the "## " sections, used by
  DI1.2), `Changed` (reader of `items/changed`), `ReadRaw` (the bytes entry point that refuses a newer version) and
  `Query` (caller of `items/query`).
- `se/internal/checks/designinput/designinput_test.go`: T1 to T8 and `TestSampleIsClean`.
- `se/internal/checks/designinput/contract_test.go`: C1 to C5 and `TestQueryChecksTheAnswer`, on the fake hub as the
  instance `checks`.
- Fixtures: `request/the-interface-requirements.yaml` (the ask of the `items/query` example) and
  `finding/a-design-input-without-a-story.yaml` (a finding with no line).

**Differences from the design input.**

- D7 said a goal's finding has its line. It has it only through `CheckFile`. An item of the hub carries no front
  matter in its body, so `Check` cannot count file lines, and gives line 0 (not set).
- `Fields`, `Sections` and `SpikeSections` are functions, not lists: the old test `TestNoGlobalState` of
  `cmd/se` refuses package-level variables.
- A `# ` heading ends a "## " section. Then the design output half of a page (DI1.2) does not run into "Sources".

**The check over tonight's package files** (`ch7/i2/packages/*.md`, taken as design inputs; the files are not
changed). Every file is in the reduced form of the night brief, so every file fails:

| Files | Findings | What is missing |
|---|---|---|
| 14 package files (DI1.1, HUB1.1, HUB1.2, IT1.1, LOG1.1, MF1.1, MF1.2, MSG1.1 to MSG1.3, PR1, RG1.1 to RG1.3, VC1.1, VC1.2) | 15 each | fields `status`, `element`, `review`; all 12 sections |
| SP1 | 11 | fields `status`, `element`, `serves`, `in`, `review`; all 6 spike sections |
| SP10, SP12 | 8 each | fields `status`, `review`; all 6 spike sections |
| SP11 | 18 | no `id` field, so it is taken as a package: fields `id`, `status`, `element`, `serves`, `in`, `review`; all 12 sections |

No goal-test finding comes, because no file has a "Goals and non-goals" section. The reduced form has its own
sections ("What the package does", "Decisions", "Ports and message types", "Tests", "Red", "Output", "Open"). The
check is right about the shape of `prelim/README.md`; the night brief asked for another shape.

**Preliminary design inputs.** All 31 pass (24 packages, 7 spikes). None failed, so no decision between the check
and a file was needed. Six use a range or a list in the test plan (AB2, AB3, LN1, PS3, TL1 and others); D6 reads
them. AB2 and AB3 test G2 only through a range (`G1 to G3`).

**Findings for later packages.**

- The Checks element's writer of `findings/checks`: publish the findings of `Changed` and `Query`. This package
  gives them and does not write.
- The items element (`items/query` responder): answer `{template: design-input}`. The preliminary inputs have no
  `template` field, so a responder that matches on the field alone finds none. Either the inputs get
  `template: design-input`, or the responder also matches the folder, as `Applies` does.
- WQ5.1 (the person's queue): a design input with an open finding of these rules is not listed.
- `se help design-input.field`, `.section` and `.goal-test`: the links of the findings need help texts.

## Open

1. **The shape of tonight's package files.** Provisional decision: the check asks for the shape of
   `prelim/README.md`, and every package file of the night fails it (table above). Question for the person: is the
   reduced form of the night brief a second shape the check must accept, or must the package files take the full
   shape?
2. **How a design input is known.** Provisional decision: its template starts with `design-input`, or its path has a
   folder `design-input` (D2). The package files of `ch7/i2/packages/` are not taken. Question for the person:
   which template name do design inputs carry, and must the check take `ch7/*/packages/` too?
3. **A spike is known by its id** (`SP` and a number, D3). SP11 has no `id` and is checked as a package. Question for
   the person: is the id rule right, or must a spike say `kind: spike`?
