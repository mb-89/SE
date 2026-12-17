---
id: LN1.3
title: Field report
group: LN1
kind: feature
serves: [F54.c, DEC-10b]
in: [LN1.2, PC1]
do: "Map each note of a done worker to a finding or close it."
out: field report
where: [se/internal/learn/notes/report.go]
test: "every note accounted for; learnings in the DEC-U29 format; no report for an empty session"
estimate_min: 100
---
# LN1.3 Field report

Outcome: when a worker finishes its package, the person finds every note it took in one field report, each
either turned into a learning (what went wrong, the fix, the owner and place, done or proposed) or closed with a
reason; a session with nothing to say leaves no report.

## For the person

1. At the end of a worker's package, SE drafts its field report from the worker's open notes: one entry per note.
   The worker agent fills in each entry; SE checks that every note has one before the package is handed in.
2. Each entry is a learning in the DEC-U29 format (what went wrong, the proposed fix, the owner and place, the
   state done or proposed) or a closed note with its disposition: applied, dropped or backlogged, with a reason.
3. **Main choice: SE counts, the agent judges.** SE cannot decide what a note means; it drafts, checks the shape
   and refuses a report that misses a note. Rejected: SE maps notes to findings by itself (it would guess) and a
   free-text report with no check (notes get lost).
4. A session with no notes and no findings writes no report and needs no agent turn (DEC-10b).
5. The report is the file `docs/findings/field-report-<package>.md`, scrubbed of private data by PC1 before it is
   written. A raw note never leaves the session. The worker's step commits it; it does not push (DEC-U82).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| F1 | `Draft(pkg, notes) (Report, bool)`: false for no notes (DEC-10b). One entry per note, in note order, keyed by note id, with empty fields. | The card's three tests. | Draft only from notes the agent picks: a note can be left out. |
| F2 | Entry kinds: `learning` with `wrong`, `fix`, `owner`, `place`, `state` (`done` or `proposed`); or `closed` with `disposition` (`applied`, `dropped`, `backlogged`) and `reason`. A note left `open point` stays open for the collectors (LN1.4). | DEC-U29's learning format; `#Note.disposition` of the contract. | One free text field: no check is possible. |
| F3 | `Check(report, notes) []msg.Finding`: a note with no entry, an entry for no note, or an empty field gives a finding `learn.report-incomplete` (error) with the note id. | "Every note accounted for" by a rule, not by hand. | Trust the agent. |
| F4 | The file is a finding item: template `finding`, front matter `{package, notes: [ids]}`, body one section per entry. Written through `items/put` (source `learn`, path `docs/findings/field-report-<pkg>.md`) behind PC1's door, which scrubs the body. | The contract example "a field report without an issue". PC1 guards what leaves. | Write the file directly: no scrub, no ownership check. |
| F5 | When the forge is there, the report is also added to the package issue: read the body, add the report as its last section, write once (VC3.1). With no forge, the file alone. | The `notes/collect` example calls `host/issues`; IF6.c: works with no remote. | A comment on the issue: VC3.1's contract writes only the body. |
| F6 | After the report passes `Check`, each closed or learned note is deleted from the notes store (local and artifact) with its disposition written in `notes/open` until then. | A note in the report is no open note any more. | Keep notes after the report: the retro counts them twice. |
| F7 | `notes/collect` with `package` (LN1.4 answers it) calls `Draft` for a worker; this package gives `Draft`, `Check`, the report shape and the write. | Card split: LN1.4 owns the collectors. | |

## Interfaces

- **Worker agent → Learn.** Through: `notes/collect` with `{package: "WP-12"}` (LN1.4 answers; this package gives the
  draft). Answer `#Answer{text}`: the path of the drafted report and the count of entries to fill.
- **Worker agent → report file.** The agent fills the draft in `docs/findings/field-report-<pkg>.md`.
- **Gate → Learn.** Through: Go call `report.Check(report, notes)` in the gate's checks; findings
  `learn.report-incomplete` in `findings/checks`.
- **Learn → Items.** `items/put` `{source: "learn", args: {path, template: "finding", fields: {package, notes},
  body}}`, through PC1's door.
- **Learn → forge.** `host/issues` `{op: "read"|"write", number, body}` (VC3.1), only when a forge is there.
- **Learn → notes store.** `notes/artifact` and `notes/local` `{op: "delete", id, session}` after the report passes.

## Tests

In memory: fake hub, fake notes store, fake forge, PC1's check with made-up private terms.

- L-T1 `every note accounted for` (card): three notes; a report with two entries gives one
  `learn.report-incomplete` naming the third; with three, none.
- L-T2 `learnings in the DEC-U29 format` (card): a learning with an empty `owner` is a finding; a full one passes;
  `state` other than done or proposed is refused.
- L-T3 `no report for an empty session` (card): no notes gives no draft, no `items/put`, no issue write.
- L-T4 `a private term never leaves`: a note with a made-up private name; the written body holds the label.
- L-T5 `the issue gets the report once`: two runs write the issue body once.
- L-T6 `no forge: the file alone`.
- L-T7 `reported notes are deleted`: after a passing check, the store holds none of them.
- Contract case: `items/put` "a field report without an issue".

## Open

1. **Who runs `Check` at hand-in** is the gate of WQ4.2 (`se push`). If that gate is built first, it calls
   `Check`; else the check runs with the other checks on the changed files.

## Red

Run on a stub with the same API that did nothing. Each line is the first failure of the test.

- `TestEveryNoteAccountedFor`: `report_test.go:49: the findings []; want one learn.report-incomplete naming n-5`
- `TestLearningsInFormat`: `report_test.go:67: a learning with no owner gives []; want one naming owner`
- `TestNoReportForEmptySession`: `report_test.go:93: Draft with no notes gives a report; want none`
- `TestPrivateTermNeverLeaves`: `report_test.go:193: fakehub: the scripted call 1, items/put, did not happen`
- `TestIssueGetsReportOnce`: `report_test.go:207: fakehub: the scripted call 1, items/put, did not happen`
- `TestNoForgeFileAlone`: `report_test.go:244: fakehub: the scripted call 1, items/put, did not happen`
- `TestReportedNotesDeleted`: `report_test.go:262: File of a report that misses a note: [], <nil>; want one finding`
- `TestNoArtifactsStillDeletesLocal`: `report_test.go:292: fakehub: the scripted call 1, items/put, did not happen`

## Design output

Bottom line: built as designed. The outcome is reached for the report itself: SE drafts it, checks that every note
has an entry, scrubs it and files it. The call at the end of a worker comes with LN1.4.

### For the person

- What SE does: for a done worker, SE drafts `docs/findings/field-report-<package>.md` with one empty entry per
  open note. The agent fills each entry.
- An entry is a learning (wrong, fix, owner, place, state done or proposed) or a closed note (disposition and
  reason). SE refuses a report with a missing note, an empty field or a wrong state.
- A report that passes is scrubbed by the private check, written, added to the package issue once, and its notes
  are deleted.
- A session with no notes writes nothing and calls nothing.
- No choice was taken beyond the blessed design input.

### What was built, where

- `se/internal/learn/notes/report.go`: `Draft`, `Check` (rule `learn.report-incomplete`), `Report.Render` and
  `Parse` (the file the agent fills), `Reporter.File` (private check, `items/put`, `host/issues`, delete), and
  `Learn.Close` (removes notes from `notes/open`).
- `se/internal/learn/notes/report_test.go`: L-T1 to L-T7, and one test for a session with no artifact tools.

### How it differs from the design input

- The file format: front matter `{package, notes}`, then one section `## <note id>` with one `key: value` line
  per field. The draft holds no note text: a raw note never goes into a file. The agent reads the text with
  `notes/list`.
- On the issue, the report is the last section under `## Field report`. A second run replaces that section; an
  equal body is not written (L-T5).
- PC1 is a Go library, not a door: `Reporter` calls `private.List.Check` with kind `field-report` before it
  writes.
- Issue number 0 means no forge (L-T6). The caller (LN1.4) gives the number.
- A refusal "no artifacts here" from `notes/artifact` does not stop the local delete. Any other refusal stops
  the report before `notes/open` changes.
- The contract case of `items/put` is covered by the scripted call in L-T4 to L-T7 (path, template, fields).

### Findings for later packages

- LN1.4: call `Draft` from `notes/collect` with a package, and `Reporter.File` when the agent hands the report
  in. The person's change at LN1.4's bless replaces the disposition "open point": `Dispositions()` and the
  `OpenPoint` skip in `close` change there.
- WQ4.2 (`se push`): run `Check` on the field report at hand-in (Open 1 of the design input still holds).
- PS2.6 or ST1.6: the template `finding` must allow the fields `package` and `notes`.

### Open

1. **Who runs `Check` at hand-in** is the gate of WQ4.2 (`se push`). If that gate is built first, it calls
   `Check`; else the check runs with the other checks on the changed files.

### Time

- **Work:** 35 minutes: tests, code, this write-up.
- **Overhead:** 25 minutes: reading the brief, records, contracts, fake hub and the private check; the full checks.
- **Lost:** 6 minutes: one test panicked on an empty slice in the red run; a package-level variable failed the global state test.
