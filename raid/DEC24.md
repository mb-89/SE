---
id: DEC24
template: se-std/item/raid
type: decision
probability: 3
impact: 2
state: open
from: "5.4 record 10a"
tripwire: A collector finds note-like lines SE did not catch.
fallback: "Hub note (runner-up of 10a): the agent calls an SE tool."
---

N7 Marker in the transcript (Agent binding).

Why: A note is a tagged line in the agent's output; SE takes it out of the ACP stream as it passes and keeps it in memory and the local log (private). A person uses `se note` or `/se:note`. SE keeps it in a private notes artifact where the harness offers artifacts, else in the local log (DEC-U9). A worker's field report, a gate and a retro collect notes and give each a disposition; until then a note stays open (F54.c). Risk: a forgotten or garbled tag loses the note.

Binds: Notes depend on the agent writing a tag SE recognises in its output; a garbled tag loses the note.

Rejected: N3 One file per note, outside the repo (scored 0 against 1 for the choice); N4 Session artifact (Version moves -1: The store depends on each harness's artifact interface, an outside tool that moves with the harness (row 10 N4).); N5 Hub note (scored 4 against 1 for the choice; the person chose otherwise (see Why)).

## Proposed, not decided

Agents changed the entry in later commits. No person decided on what follows, so it is no part of the entry above.

- `7903d5091` (21 December) splits sentences in the entry. Only punctuation, the order and small words differ.
