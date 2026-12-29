---
id: DEC22
template: se-std/item/raid
type: decision
probability: 1
impact: 4
state: open
from: "5.4 record 7c"
tripwire: "A reserved act is done without a person, for example an agent pressing the page's button through a browser tool."
fallback: Typed command caught before the model (runner-up of 7c) as a second proof.
---

C4 Act on an SE page (Pages).

Why: Accepted (a bless button on the page). A setting is free, for the chat and for the project, and logged (F11.a, F11.d).

Binds: A reserved act needs the SE page or CLI. For a design, a result and a release a yes of the person in the chat counts too; for a design and a result the agent writes it on the issue.

Rejected: C1 Typed command caught before the model (Without an agent -1: The act exists only inside an agent chat; a person working by hand with the CLI has no route through it, where C3 is a plain command.); C3 Terminal command (scored 0 against 9 for the choice); C7 Harness ask (Two fronts -1: The yes needs the person at that agent's chat, so a background worker waits while the person designs elsewhere; Copilot's cloud agent treats ask as deny (Copilot CLI hooks reference, row 7 C7).); C5 OS user (Efficiency -1: Each reserved act adds an OS check (sudo or UAC) the person must pass.); C6 Signed act (Efficiency -1: Each reserved act costs the person a passphrase or a key touch on top of the act.).

## Decided since 21 December

24 December, answers of the person in `ch5/i2/decisions-2026-12-24.md`: a yes in the chat counts for designs and results, and the agent writes it on the issue (q1); a yes in the chat is enough to release a version (q21). 28 December, said in a chat; Git shows only this note: no setting is stopped for agents. The words before:

- the entry: "Session overrides are free (chat, logged); a project setting is a reserved act on the page or the CLI (F11.a, F11.d, F64 reworded; 5.3 finding)."
- the entry: "A reserved act (bless, project setting) needs the SE page or CLI; a chat message never counts as a person."

## Proposed, not decided

Agents changed the entry in later commits. No person decided on what follows, so it is no part of the entry above.

- `7903d5091` (21 December) splits sentences in the entry. Only punctuation, the order and small words differ.

Our reading, and no part of the entry above:

- the gate of a chapter is an issue (q16), so a yes in the chat passes it as it does a result.
