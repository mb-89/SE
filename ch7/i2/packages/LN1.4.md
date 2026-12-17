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
| C7 | The store calls go through `notes/local` and `notes/artifact`. When LOG1.4 moves local notes to a KV bucket, this package does not change. | One port; LOG1.4 waits for the person. | |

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
