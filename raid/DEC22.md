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

Why: Accepted (a bless button on the page). Session overrides are free (chat, logged); a project setting is a reserved act on the page or the CLI (F11.a, F11.d, F64 reworded; 5.3 finding).

Binds: A reserved act (bless, project setting) needs the SE page or CLI; a chat message never counts as a person.

Rejected: C1 Typed command caught before the model (Without an agent -1: The act exists only inside an agent chat; a person working by hand with the CLI has no route through it, where C3 is a plain command.); C3 Terminal command (scored 0 against 9 for the choice); C7 Harness ask (Two fronts -1: The yes needs the person at that agent's chat, so a background worker waits while the person designs elsewhere; Copilot's cloud agent treats ask as deny (Copilot CLI hooks reference, row 7 C7).); C5 OS user (Efficiency -1: Each reserved act adds an OS check (sudo or UAC) the person must pass.); C6 Signed act (Efficiency -1: Each reserved act costs the person a passphrase or a key touch on top of the act.).

## Proposed, not decided

Agents changed the entry in later commits. No person decided on what follows, so it is no part of the entry above.

- `7903d5091` (21 December) splits sentences in the entry. Only punctuation, the order and small words differ.
