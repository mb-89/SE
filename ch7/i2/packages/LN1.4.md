---
id: LN1.4
title: Collectors
group: LN1
kind: feature
serves: [F54.c, IF1.f]
in: [LN1.2, MSG1.2]
do: "Collect open notes at a gate and a retro; delete what was collected."
out: note collectors
where: [se/internal/learn/notes/collect.go]
test: "an open main-session note is collected by the next gate and the next retro"
names: [notes/collect, notes/open, notes/list]
estimate_min: 110
---
# LN1.4 Collectors

Outcome: no note is forgotten: every open note is picked up at the next gate or retro, given one disposition (a
learning, applied, dropped, backlogged, or an open decision), and then deleted; the person can list the open notes
at any time.

## Changes at bless

The person: "We cant give the option to keep notes open. an open point should be one of the dispositions, likely a
"decision" with state open. keep the possible dispositions dynamic so we can add/remove more later. for now: no
note is left after a collect".

- The disposition "open point" goes. An open point is the disposition `decision` with `state: open` and the
  question. The note is deleted; the decision stays in the report (items 2, 3; C3; C-T2).
- The dispositions are one table in the Learn element: name, what it says, the fields it needs, and the states it
  allows. A learning is one row too. Adding or removing a row changes no other code (new C8).
- A collect that passes leaves no note. A collect that fails leaves every note and says what to fill.
- Contract change: `#Note.disposition` becomes text, checked against the table. `notes/open` never carries a
  disposition. `notes/collect` takes `at` (the gate's step or the retro), and its example follows the built flow.

## For the person

1. `notes/collect` is asked at each gate (by Process steps) and at each retro (by the Work queue). It reaches every
   open note of the project: in the local store and in the notes artifact.
2. A collect drafts a notes report with one entry per open note, as a worker's field report does (LN1.3). The
   agent fills each entry with one disposition from the table: learning, applied, dropped, backlogged or decision.
   The agent asks the collect again; SE checks that every note has an entry, then deletes every collected note.
3. An open point is a decision with state open and its question. It stays in the report, not as a note. No note is
   left after a collect that passes. A note is never deleted without an entry. Rejected: SE closes notes by itself
   at a gate (it would guess what they mean); a note kept open (the person's change).
4. The report goes to `docs/retro/notes-<gate or retro>.md`, scrubbed by PC1; a raw note never enters Git. With no
   open notes, nothing is drafted and no agent turn is needed (DEC-10b).
5. `notes/list` gives the person the text of the open notes (the click on N); `notes/open` keeps their ids and
   count, never their text. Note: after a hub stop `notes/open` is rebuilt from the stores at the Learn element's
   start, because hub values reset (DEC-U73).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | `notes/collect` without `package`: the main session's collector. It lists the open notes from `Shared.Moving()` (local) and `notes/artifact` `return` (the mirror), counted once per id (LN1.2 finding). | The contract; LN1.2 finding. | Read only one store: a note in transit is missed. |
| C2 | It calls LN1.3's `Draft` with the target `docs/retro/notes-<id>.md`; `<id>` is the gate's step id or `retro-<n>`, from the asker. The answer text names the file and the count to fill. | One report shape for workers and the main session. | A second format. |
| C3 | The second collect reads the filled file. When `Check` passes, every note is deleted from both stores and from `notes/open`. A failing check leaves every note and refuses with what to fill. | "Delete what was collected" only after an entry exists; no note is left (change at bless). | Delete at draft time: a note is lost if the agent stops. Keep open points as notes (change at bless). |
| C4 | With `package`: the worker's collector, LN1.3's path. | Card split. | |
| C5 | `notes/list` answers one `#Note` per open note with its text, read from the private store; only a person (proof "page button" or "typed command") gets the text. An agent gets a refusal. | The contract: "the open notes the person may read". | Give the text to any caller: notes are private (LN1.2). |
| C6 | `notes/open` is written at each add (LN1.1), each delete (here) and at the Learn element's start from both stores. | DEC-U73: the value resets at a hub stop; the stores keep the notes. | Keep LN1.1's "saved at idle stop" (DEC-U41, amended by DEC-U73). |
| C8 | The dispositions are one table: `learning` (wrong, fix, owner, place, state done or proposed), `applied`, `dropped`, `backlogged` (reason), `decision` (question, state open). The contract holds text; the table checks it. | Change at bless: "keep the possible dispositions dynamic". | An enum in the contract: each change is a contract change. |
| C7 | The store calls go through `notes/local` and `notes/artifact`. When LOG1.4 moves local notes to the log module's private state, this package does not change. | One port; LOG1.4 waits for the person. | |

## Interfaces

- **Process steps (gate) or Work queue (retro) → Learn.** Through: hub request `notes/collect`, `{args: {}, actor,
  session}` (main session) or `{args: {package}}` (worker). Answer `#Answer{text}`: `notes report
  docs/retro/notes-3.2.md: 2 entries to fill` or `no open notes`.
- **Person → Learn.** Through: `notes/list` `{args: {}, actor: "person", proof}`; answer `#Note{id, session, text}`
  per open note. Pages (the N click) and the agent binding are callers.
- **Learn → every reader.** Value `notes/open`: `{<id>: {session, step?, disposition?}}`, never text.
- **Learn → stores.** `notes/local` and `notes/artifact` with `op: return | delete`.
- **Learn → Items.** `items/put` through PC1's door for the report.

## Tests

On the fake hub, fake stores. Contract cases: `notes/collect` 2, `notes/list` 2, `notes/open` 3 (`verification.md`).

- C-T1 `an open main-session note is collected by the next gate` (card): a note, then a gate's collect drafts one
  entry; after a full entry and the check, the note is deleted and `notes/open` is empty.
- C-T2 `and by the next retro` (card): a note added after the gate is collected by the retro; a note with the
  disposition decision (state open) is deleted, and the decision is in the report.
- C-T8 `the dispositions are one table`: a disposition not in the table is refused; a row added in the test is
  taken with no other change.
- C-T3 `a note in both stores counts once`.
- C-T4 `no open notes: no draft, no items/put`.
- C-T5 `notes/list gives text only to a person`: an agent ask is refused.
- C-T6 `notes/open is rebuilt at start` from both stores after a fake hub stop.
- C-T7 `a collect with a package goes to LN1.3's draft`.

## Open

1. **Which retro number** names the report file comes from the retro's ask; if `retro/run` does not pass it, I use
   the count of earlier `docs/retro/notes-retro-*.md` files plus one.

## Red

Run on a stub `Collector` that served nothing, and on the table with "open point" still in it. Each line is the
first failure of the test.

- `TestOpenNoteCollectedByNextGate`: `collect_test.go:109: collect: [], refused: no responder answers notes/collect.`
- `TestNoteCollectedByNextRetro`: `collect_test.go:142: collect: [], refused: no responder answers notes/collect.`
- `TestFailingCollectLeavesEveryNote`: `collect_test.go:167: collect: [], refused: no responder answers notes/collect.`
- `TestNoteInBothStoresCountsOnce`: `collect_test.go:183: collect: [], refused: no responder answers notes/collect.`
- `TestNoOpenNotesNoDraft`: `collect_test.go:193: collect: [], refused: no responder answers notes/collect.`
- `TestListGivesTextOnlyToPerson`: `collect_test.go:217: list: [], refused: no responder answers notes/list.`
- `TestListFallsBackToLocal`: `collect_test.go:238: list: [], refused: no responder answers notes/list.`
- `TestPackageCollectIsFieldReport`: `collect_test.go:250: collect: [], refused: no responder answers notes/collect.`
- `TestDispositionsAreOneTable`: `collect_test.go:286: the table holds open point; an open point is a decision with state open`
- `TestContractCollectWorkerFinishes`: `collect_test.go:307: collect: [], refused: no responder answers notes/collect.`
- `TestContractCollectAndListRefuseNewer` passed on the stub for the wrong reason (no responder). I then sent the
  ask as raw JSON with `v: 2`; it now fails if the version check goes.
- `TestContractOpenTwoNotes` passed on the stub: LN1.1 already writes `notes/open` from the saved notes.

## Design output

Bottom line: built with the person's change. The outcome is reached, except after a hub stop: the open notes are
then unknown until the stores can list them (Open 1).

### For the person

- What SE does: a gate, a retro or a worker asks `notes/collect`. SE drafts a report with one empty entry per open
  note, in `docs/retro/notes-<gate or retro>.md` or the worker's field report. The draft holds no note text.
- How your change was applied: every entry takes one disposition from one table: learning, applied, dropped,
  backlogged or decision. "Open point" is gone. An open point is a decision with `state: open` and its question.
- The agent fills the report and asks the collect again. SE checks it, files it and deletes every collected
  note. No note is left after a collect that passes.
- A report that misses a note or a field is refused with the note and the field named. Every note then stays.
- The table is one function in the Learn element. A row added or removed changes no other code. The contract now
  holds the disposition as text.
- Risk taken: LN1.4 contains LN1.3 (merged in), because the collectors call its report. Accept LN1.3 first.

### What was built, where

- `se/internal/learn/notes/collect.go`: `Collector` answers `notes/collect` (draft, then file) and `notes/list`
  (text for a person only, from the notes artifact, else the local store). `Learn.Open` gives the open notes.
- `se/internal/learn/notes/report.go` (LN1.3's file): `Disposition` and `Dispositions()` (the table), `CheckWith`,
  `Entry{Note, Disposition, Fields}`, `Report.At`, `Reporter.put`. Every reported note is deleted.
- `ch6/i2/contracts/contracts.cue`: `#Note.disposition` is `#Text`; `notes/open` holds no disposition;
  `notes/collect` takes `at`, and its example drafts the field report through `items/put`. `contracts.json` and its
  copy in `se/internal/hub/contracts/` follow. `se/internal/msg/check.go` drops the disposition enum.
- `se/internal/learn/notes/add.go`: an open note keeps no disposition.
- Tests: `collect_test.go` (C-T1 to C-T5, C-T7, C-T8, a failing collect, a list from the local store, and the
  contract cases `CT.learn.notes/collect.1`, `.2`, `CT.learn.notes/list.1`, `.2`, `CT.learn.notes/open.1`, `.2`).

### How it differs from the design input

- C6 and C-T6 are not built. The stores have no operation that lists their notes, so `notes/open` cannot be
  rebuilt at a start (Open 1).
- C1: the collector takes the open notes from the note capture's set, which is keyed by id. It does not read both
  stores to count; a note in both counts once all the same (C-T3).
- The second collect reads the filled file from the project files (a read function given to the collector). The
  drafted paths are the collector's private state; after a hub stop the next collect drafts again.
- A worker's notes are those of the asking session. The package issue is the forge issue whose title starts with
  the package id. No forge or no such issue gives the file alone.
- The worker's report uses LN1.3's entry, now with the table. LN1.3's fixed kinds (learning, closed) are gone.

### Findings for later packages

- LOG1.3 and AB7: add an operation `list` to `notes/local` and `notes/artifact`, so Learn rebuilds `notes/open` at
  its start (DEC-U73). Until then, open notes are lost from view at a hub stop; they stay in the stores.
- A records package: lift each `decision` entry with `state: open` from `docs/retro/` and `docs/findings/` into
  the open decisions. Today it lives only in the report.
- PS2.6 or ST1.6: the template `finding` must allow the fields `package`, `at` and `notes`.
- Process gates (PS) and the retro (WQ, LN2.2): ask `notes/collect` with `at` set to the step id or `retro-<n>`.
- `contracts63.py` gives one error that the base had before: the outside thing `git-host` has two owning modules,
  work and vc.
- No caller builds the Learn element at run time yet (`notes.New` has no caller outside the tests).

### Open

1. **Rebuild `notes/open` after a hub stop.** It needs a `list` operation on both note stores, a small contract
   addition (DEC-U75). I did not add it: it changes LOG1.3 and AB7, not this package.

### Time

- **Work:** 70 minutes: the change at bless, the contract change, tests, code, this write-up.
- **Overhead:** 20 minutes: reading the contracts, the fake hub and the note stores; installing cue; the checks.
- **Lost:** 8 minutes: test helpers that did not compile (a name clash, a two-value call); a note ask with no
  session; the version test sent through the typed port; contract tests whose comment lines began "Contract:"
  with no case ids.
