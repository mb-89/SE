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

Outcome: no note is forgotten: every open note of the main session is picked up at the next gate or retro, turned
into a learning or closed with a reason, and then deleted; the person can list the open notes at any time.

## For the person

1. `notes/collect` is asked at each gate (by Process steps) and at each retro (by the Work queue). It reaches every
   open note of the project: in the local store and in the notes artifact.
2. A collect drafts a notes report with one entry per open note, as a worker's field report does (LN1.3). The
   agent fills each entry: a learning, or closed as applied, dropped or backlogged, or kept as an open point. SE
   checks that every note has an entry, then deletes the collected notes.
3. A note kept as an "open point" stays open, and the next gate or retro asks again. A note is never deleted
   without an entry. Rejected: SE closes notes by itself at a gate (it would guess what they mean).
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
| C3 | Deletion happens on the next collect or on the gate's check: when `Check` passes, every note with a final disposition is deleted from both stores; `open point` notes stay. | "Delete what was collected" only after an entry exists. | Delete at draft time: a note is lost if the agent stops. |
| C4 | With `package`: the worker's collector, LN1.3's path. | Card split. | |
| C5 | `notes/list` answers one `#Note` per open note with its text, read from the private store; only a person (proof "page button" or "typed command") gets the text. An agent gets a refusal. | The contract: "the open notes the person may read". | Give the text to any caller: notes are private (LN1.2). |
| C6 | `notes/open` is written at each add (LN1.1), each delete (here) and at the Learn element's start from both stores. | DEC-U73: the value resets at a hub stop; the stores keep the notes. | Keep LN1.1's "saved at idle stop" (DEC-U41, amended by DEC-U73). |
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
- C-T2 `and by the next retro` (card): a note left `open point` at the gate is drafted again by the retro.
- C-T3 `a note in both stores counts once`.
- C-T4 `no open notes: no draft, no items/put`.
- C-T5 `notes/list gives text only to a person`: an agent ask is refused.
- C-T6 `notes/open is rebuilt at start` from both stores after a fake hub stop.
- C-T7 `a collect with a package goes to LN1.3's draft`.

## Open

1. **Which retro number** names the report file comes from the retro's ask; if `retro/run` does not pass it, I use
   the count of earlier `docs/retro/notes-retro-*.md` files plus one.
