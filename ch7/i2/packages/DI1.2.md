---
id: DI1.2
title: Design output check
group: DI1
serves: [F56.c]
in: [DI1.1]
where: [se/internal/checks/designoutput/]
---
# DI1.2 Design output check

## What the package does

It checks a design output against the design output shape of `prelim/README.md`. Each missing section gives one
finding. The worker fills the output in the second half of the package's page (DEC-U30), so the check finds that
half first. It is part of the Checks element and reads `items/changed`, as DI1.1 does.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| O1 | The output half of a page starts at the heading `# Design output` and runs to the end. Its sections are its "## " headings. An item of the template `design-output` is an output as a whole. | DEC-U30: one page, two halves. A `# ` heading is the only break that cannot clash with a "## " section of the input. | A heading "## Output", as tonight's reduced files have: it then clashes with a section name. |
| O2 | A page with no output half gives no finding. | The output is written after the build. A design input waiting for the build is not wrong. | A finding "no output": every input in work would carry one. |
| O3 | Sections: `Bottom line`, `Deviations you accept`, `Checks handed to later packages`, `Result`, `Evidence`, `Learnings`, `Planned versus actual files`, `What Accept means`. Compared without case. Extra sections are allowed. | The shape fixes content, not form (README). | Exact order. |
| O4 | Rule `design-output.section`, severity `error`, id `<rule>/<path>/<section>`. Through `CheckFile`, the line is the line of `# Design output`. | Q5 shape, as DI1.1 D7. WQ5.3 refuses the bless while the finding is open. | A warning: WQ5.3 must block on it. |
| O5 | Reuse DI1.1: `designinput.Parse` and `designinput.ReadAt`. The reader `Changed` has the same form as DI1.1's. | One parser of pages. | A second parser. |

## Ports and message types

Instance `checks`: reader of `items/changed` (type `item`). It gives `finding` messages. No contract tests on the
card (`ch6/i2/verification.md`: DI1.2 has no row).

## Tests

In `se/internal/checks/designoutput/designoutput_test.go`:

- T1 `TestCompleteOutputIsClean`: a page with an input half and a full output half gives no finding.
- T2 `TestPlantedMissingEvidence` (card): the output without "Evidence" gives one finding, rule
  `design-output.section`, naming Evidence.
- T3 `TestPlantedMissingDeviations` (card): the output without "Deviations you accept" gives one finding.
- T4 `TestInputHalfDoesNotCount`: a section of the input half with an output name ("Bottom line") does not fill the
  output.
- T5 `TestNoOutputYet`: a page with no output half gives no finding.
- T6 `TestOutputItem`: an item of the template `design-output` is checked as a whole.
- T7 `TestFindingsMeetTheType`: each finding passes `msg.Finding.Check` and the kit's `Sends`; through `CheckFile`
  it has the line of `# Design output`.
- T8 `TestChanged`: a value of `items/changed` with a page and a requirement gives the page's findings only.

## Red

The tests ran first against a stub: `Check`, `CheckFile` and `Changed` gave no finding.

- T1 `TestCompleteOutputIsClean` and T5 `TestNoOutputYet` did not fail: no finding is what a stub gives. They stay
  as guards against false findings.
- T2 `TestPlantedMissingEvidence`: `got 0 findings, want 1 of design-output.section naming "Evidence": []`.
- T3 `TestPlantedMissingDeviations`: `got 0 findings, want 1 of design-output.section naming "Deviations you
  accept": []`.
- T4 `TestInputHalfDoesNotCount`: `got 0 findings, want 1 of design-output.section naming "Bottom line": []`.
- T6 `TestOutputItem`: `got 0 findings, want 1 of design-output.section naming "Learnings": []`.
- T7 `TestFindingsMeetTheType`: `got 0 findings, want 2: []`.
- T8 `TestChanged`: `got 0 findings, want 1 of design-output.section naming "Evidence": []`.

Mutation check after green: with the whole body read as the output (the input half not cut off), T4 fails.

## Design output

**Built.**

- `se/internal/checks/designoutput/designoutput.go`: `Check`, `CheckFile`, `Half` (the output half of a page),
  `Sections` and `Changed` (reader of `items/changed`). It reuses `designinput.Parse` and `designinput.ReadAt`.
- `se/internal/checks/designoutput/designoutput_test.go`: T1 to T8.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass.

**Differences from the design input.** None in behaviour. `Sections` is a function, as in DI1.1, for the old test
`TestNoGlobalState`.

**The check over tonight's package files** (`ch7/i2/packages/*.md`; the files are not changed).

- As they are: no finding in any file. No file has the heading `# Design output`, so the check sees no output half
  yet (O2).
- I also ran it with `## Output` taken as the start of the output half, for data only. Then 18 files give 8
  findings each, one per section of the shape. DI1.2 and SP1 give none: DI1.2 had no output when the run was made, and SP1 has
  no "Output" section. The reduced output holds some of the content under other names. "Differences from the design
  input" is near "Deviations you accept". "Findings for later packages" is near "Checks handed to later packages".
  "Red" with the test run is part of "Evidence". "Result", "Learnings", "Planned versus actual files" and "What
  Accept means" have no counterpart.

**Findings for later packages.**

- WQ5.3 (output bless): refuse the bless while a `design-output.section` finding of the page is open. Together with
  "a failing test run blocks the bless", this is F56.c.
- PG11 (F56.c, "a deviation is listed"): `Half` and `designinput.ReadAt` give the "Deviations you accept" section to
  list.
- The Checks element's writer of `findings/checks`: publish these findings with DI1.1's.
- A spike's output is a note (the brief), not this shape. This check does not know spikes; a spike page with a
  `# Design output` heading is checked as a package. A later package decides whether a spike note has a shape.
- `se help design-output.section`: the link of the finding needs a help text.

## Open

1. **Where the output half starts.** Provisional decision: at the heading `# Design output` (O1). Tonight's files use
   "## Output", which this check does not take. Question for the person: which heading starts the output half, and
   must the night's reduced form be accepted?
2. **A missing output is no finding** (O2). Question for the person: should a page whose package is merged, but whose
   output half is missing, give a finding? That needs the package state (WQ), so it is not in this package.
