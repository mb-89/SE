---
id: SP8
title: Notes artifact spike
kind: spike
element: Agent binding
serves: [IF1.f]
in: []
where: ch5/i2/spikes/notes-artifact/
---
# SP8 Notes artifact spike

For the person:

- A short trial: can SE keep your notes in one private notes artifact per project, written and read by the agent, in the main session and in a worker?
- It measures what one note costs in tokens and model turns. If each note needs a turn of its own, the fallback is the private local store.
- Each note is one entry in the artifact's own small database, so two sessions do not overwrite each other. Rejected: one page holding all notes.
- The spike makes one private test notes artifact in your claude.ai account, with made-up notes. It stays until you delete it; nothing else is needed from you.
- A local session and Copilot are answered from documentation, marked "not run".

## What it does

RAID A28: SE keeps notes in the project's private notes artifact through the agent's artifact tools, in main and
worker sessions, local and cloud, at an acceptable cost per note (DEC-U9, DEC-U20). The spike writes, lists and
deletes notes that way and measures the cost. The tripwire: each note needs its own model turn, or a worker's
harness has no artifact tools. The note is `ch5/i2/spikes/notes-artifact/README.md`. AB7.1 and LN1.2 build on it.

## Decisions

| # | Decision | Because | Rejected |
|---|---|---|---|
| D1 | The notes artifact is one private artifact per project with a shared database. A note is one document in a collection `notes`, keyed by the note's id, with the fields of `#Note`. | DEC-U9: one document per note. The artifact database gives set, list, query and delete per document, so a note needs no page rewrite. | One Markdown page with all notes: each write rewrites the page, and two sessions collide. |
| D2 | The page of the artifact lists the open notes, read-only. It is not the note store's interface; SE reads and writes through the database. | A person can look at the notes; the store stays data. | No page: the person could not see them. |
| D3 | Cases: write one note; write five in one call (batch); list the open notes; query by session; delete the notes a collector took; read from a second session (a worker child session of this one, D5). | DEC-U9's flow: write, a collector lists and deletes. | |
| D4 | Cost per note: the tokens and the model turns that a write takes, in a main session and in a worker session. A write that needs a turn of its own is measured against a note caught by SP7's typed command (no turn). | The tripwire. | |
| D5 | Harnesses and places: Claude in this cloud session and in one child cloud session (a worker), run by the spike. Claude local, and Copilot (backlogged, Story 13), from documentation, with links and dates, marked "not run". | The container cannot run a local session. A child session is how workers run (standing rule "no sub-agents": child sessions). | Mark local held from the cloud run. |
| D6 | Each case is held or failed, with the call count, the time from write to a list that shows it, and the token cost. | The card's test. | |
| D7 | Notes in the spike hold made-up text only. Nothing private of the person goes into a note or the spike note. | DEC-10c, the private pattern scrub. | |
| D8 | Throw-away code (none expected: the calls are the agent's tools) and the run log beside the note. No code in `se/`. The spike does not delete its artifact. | A spike's code may be thrown away (brief). Deleting an artifact needs the person's word. | |

## Questions the note answers

1. Does a note write, list, query and delete through the artifact database, in a main and a worker session?
2. What does one note cost in tokens and turns, and five in one batch?
3. Does a worker see the notes of the main session's artifact, and may it delete them?
4. What does a harness without artifact tools fall back to (DEC-U9: the local log), and how does SE detect it?

## Ports and messages

None in SE. The spike informs AB7.1 (the notes adapter in the Agent binding) and LN1.2 (Learn keeps notes).

## Checks

Per case and per place: held, failed, or "from documentation, not run", with calls, time and tokens.
