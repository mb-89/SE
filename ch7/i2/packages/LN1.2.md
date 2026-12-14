---
id: LN1.2
title: Notes artifact or local files
group: LN1
serves: [F54.b, DEC20]
in: [LN1.1, AB7, MSG1.2]
where: [se/internal/learn/notes/store.go]
estimate_min: 75
---
# LN1.2 Notes artifact or local files

Outcome: a note goes to the shared notes artifact where the session can reach it, else it stays on the machine and
moves to the artifact by itself later; the person always knows which.

For the person:

- Each note is first kept in the local store on the machine, as today. It moves to the notes artifact when the
  agent has written it there, and only then is the local copy deleted.
- A note that cannot go to the artifact stays local and stays open. It moves on a later step or session of the same
  project on that machine, with no action from you.
- The answer tells you when a note stays local: "noted n-… (kept locally: <reason>)". The plain "noted n-…" means
  it is on its way to the artifact.
- A project keeps all its notes local with the project setting `notes.store: local`. Its notes never go to the
  artifact.
- Note text never goes into Git: only the artifact, the local state folder and the hub's memory hold it.
- Rejected: the artifact first and local only on error. A failed agent step would lose the note.

The other half: [AB7](AB7.md) is the port to the artifact that this store calls; it writes through the agent.

## Changes at bless

The person blessed with one change: degrade properly where a harness has no artifact tools (Copilot, or any other).

- S7: where the session has no artifact tools, `notes/artifact` refuses "no artifacts here" (AB7 A14). The note
  stays local with no error. The answer reads "noted <id> (kept locally: no notes artifact here)" once per session;
  later notes of that session get the plain "noted <id> (kept locally)".
- New test S-9 `TestNoArtifactToolsStaysLocal`: a session with no artifact tools keeps every note local, with no
  error, and asks `notes/artifact` only once in that session.
- LN1.1 is merged into this branch from its own branch; it is not in the base yet.

## What the package does

It adds a second `Store` to the Learn element (LN1.1's interface): `Shared`. `Shared.Keep` keeps the note in
`notes/local` first, then asks `notes/artifact` (AB7) to queue it. Learn holds a set of moving notes. On each later
add and each session event, it asks `notes/artifact` to `return` each moving note. A note that the artifact holds
is deleted from the local store. A note that the artifact refused stays local and moves later. The choice per note
depends on the project setting and on the answer of `notes/artifact`, not on a guess about the harness.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| S1 | Local first, always: `Keep` calls `notes/local` before `notes/artifact`. A failed or refused `notes/artifact` call does not fail the note. | The local store answers in the same process tree at once. The artifact write needs a later agent step (AB7 A2). | The artifact first: a note lost if the agent never takes the step. Both in parallel: no order to rely on. |
| S2 | A note moves when `notes/artifact` `return` gives it. Then Learn deletes the local copy (`notes/local`, op `delete`). A `keep` answer alone means "queued", not "stored". | Only the agent's tool result is proof (AB7 A5). Until then, the local copy is the source. | Delete the local copy on the `keep` answer: a hint the agent ignores loses the note. |
| S3 | The moving set lives in Learn's state set, like `notes/open`, as ids only. It is saved at an idle stop. After a restart it is rebuilt: each open note that `notes/local` still returns is moving. | The local store holds the text; Learn needs only the ids. | A marker in the note file: LOG1.3 refuses a second note under the same id. |
| S4 | Learn re-sends a moving note with `keep` when the agent's `return` refuses it and the outbox lost it (hub restart). AB7 A5 turns a duplicate into "stored". | The local store is the source, so a re-send is safe and needs no person. | Keep a durable outbox in the Agent binding: one more private copy on disk. |
| S5 | A session moves only notes of its own project (the workspace). | AB7 A12: a hint puts note text into the session's context. | Move every note on the machine. |
| S6 | Opt-out: the project setting `notes.store` with values `shared` (default) and `local`. With `local`, `Shared` acts as `Local`: `notes/artifact` is never called. | DEC-U59 gives one artifact for all projects; a project with sensitive notes needs a way out. The value is not private, so it can sit in the project's settings. | A list of projects in the user settings: the project would not show its own choice. |
| S7 | The answer of `notes/add`: "noted <id>" while the note moves; "noted <id> (kept locally: <reason>)" when it stays local. Reasons: "no notes artifact here", "this project keeps notes local", "the artifact refused: <cause>". The log line says `<id> kept locally` or `<id> sent to the notes artifact`. | The person sees at once where the note is. No new field on `notes/open` (its invariant). | A silent fallback: the person would believe the note is shared. |
| S8 | When local notes of the project wait at a session start, the start hint says: "<n> notes of this project wait on this machine for the notes artifact". | The person sees notes that only this machine holds. | No line: a local note is forgotten when the person changes machines. |
| S9 | Never into Git: `Shared` writes only through `notes/local` (the state folder, which refuses a folder in a repository) and `notes/artifact`. It has no files port. | DEC-U9: notes stay private. | |
| S10 | DEC-U52: `Local` stays as the store for `notes.store: local`. `New` gives `Shared` by default. | No second path for the same job: `Shared` uses `Local` inside. | Keep `New` on `Local` and add a flag: two defaults. |

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| In: capture | the person, an agent, the shell | hub request `notes/add` (LN1.1, unchanged ask) | `request`: `args.text`, `session` | `answer`: `text` per S7 |
| Out: keep local | Learn | hub request `notes/local` (port `store-local`) | `note`: `op` `keep`, `return` or `delete`, `id`, `session`, `text` on `keep` | `note` |
| Out: artifact | Learn | hub request `notes/artifact` (port `store-best`, AB7) | `note`: `op` `keep`, `return` or `delete`, `id`, `session`, `text` on `keep` | `note`, or a Q5 refusal |
| In: when to move | the Agent binding writes | hub value `session/events` (port `sessions`) | | `session`: `event`, `session` |
| In: opt-out | settings | hub value `settings/effective` (port `settings`) | | `notes.store` |
| Out: count | Learn | hub value `notes/open` (unchanged, no text) | | `note`: `id`, `session` |
| Out: trace | Learn | hub request `log/append` | `log`: `kind: note`, `text` per S7, never the note text | `answer` |

For the collectors (LN1.4): `Shared` gives `List(project)`: the moving and local notes from `notes/local`, and the
stored notes from `notes/artifact` `return`. A collector that needs notes from another machine first asks AB7 for a
fresh `query` hint.

## Tests

In `se/internal/learn/notes/store_test.go`, in memory, fake hub, fake `notes/local` and `notes/artifact`:

- S-1 `TestPerHarness` (card): with an artifact that accepts and later returns the note, the local copy is deleted.
  With an artifact that refuses "no artifacts here", the note stays local and the answer says why.
- S-2 `TestLocalFirst`: `notes/local` gets the keep before `notes/artifact`; a failing `notes/artifact` still gives
  "noted".
- S-3 `TestAQueuedNoteStaysLocal`: `keep` answered, `return` refused: the local copy stays.
- S-4 `TestALocalNoteMovesLater`: a note kept while the artifact refused moves at the next session start event, and
  then its local copy is deleted.
- S-5 `TestReSendAfterRestart`: Learn starts from a saved state with one moving note; the outbox is empty; the note
  is sent again and moves once.
- S-6 `TestOptOut`: `notes.store: local`: no call to `notes/artifact`; the answer says "this project keeps notes
  local".
- S-7 `TestOnlyOwnProjectMoves`: local notes of two workspaces; a session of one moves only its own.
- S-9 `TestNoArtifactToolsStaysLocal` (bless): a session with no artifact tools keeps every note local, with no
  error, and calls `notes/artifact` once.
- S-8 `TestNoTextInLogOrCount`: the log lines and `notes/open` never hold a note text.

Contract tests (`verification.md`, LN1.2: `notes/artifact` 3), as the instance `learn`, caller side:

- C1 the ask of "Learn stores a note" is within `assume` and its answer is taken.
- C2 the refusal "the harness has no artifact tools" is taken; the note stays local.
- C3 the ask with `op: return` is within `assume`.

## Open

1. LN1.1 is built, not merged. This package builds on its branch content once it is in the base.
2. The contract examples of `notes/open` and `notes/add` script `notes/artifact` first. With S1, `notes/local`
   comes first (LN1.1 Open 1 says the same). The integrator decides whether the examples change.
