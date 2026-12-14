---
id: LN1.1
title: Capture a note
group: LN1
serves: [F54.a, F8.e]
in: [LOG1.3, MSG1.2]
where: [se/internal/learn/notes/add.go]
---
# LN1.1 Capture a note

For the person:

- You type `/se:note <your words>` in a session or `se note <your words>` in the shell. SE answers "noted" at once,
  and the open notes count (N) goes up by one. Nothing else happens; the work goes on.
- The agent can do the same for you when you say "make a note of this". When you correct a term, the agent notes
  the correction this way too; the retro then decides if it becomes a rule (DEC-U7).
- Each note keeps its source: the session and the time. The retro can then see the step it came from. SE does not
  ask you for a step, a category or a title. Rejected: a form with fields, which costs you time mid-step.
- Notes stay private on this machine, outside the repository. Risk taken: until LN1.2 adds the notes artifact, a
  note does not reach another machine. If a cloud box is replaced before a retro, its notes are lost (DEC-U9 gap).
- If SE cannot store a note, it says so and gives your words back, so you lose nothing.

## What the package does

It builds the Learn element's answer to `notes/add` (instance `learn`, wiring `learn.add`). A note comes from the
shell, from a typed `/se:note` (AB6) or from the agent's tool. Learn gives the note an id and keeps it in the local
notes store (`notes/local`, LOG1.3). It adds the id to the value `notes/open`, appends one line to the session's
log, and answers "noted". It runs in the hub as an element, started on the first request of a workspace (DEC-U41).
The choice between the notes artifact and the local store is LN1.2; this package always keeps locally.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| L1 | Learn calls `notes/local` only. `Learn.store` is a small interface with one implementation now; LN1.2 adds the artifact and the choice. | The card's input is LOG1.3. Build a port only when something calls it: no `notes/artifact` adapter exists yet (AB7). | Call `notes/artifact` as the contract example shows: no responder exists, and SP8 may change how the artifact is filled. |
| L2 | The source is the session (from the ask), the actor and the clock's time. A log line `note <id>` of kind `note` goes into the session's log through `log/append`. | F54.a. Learn has no reader of `steps/resolved` in `wiring.yaml`. The log already has the step on its lines, so the retro finds the step by time. | Ask the person for the step: a mid-step note must cost nothing. Add a reader of `steps/resolved` to Learn: a change of the chapter 6 wiring, for a fact the log has. |
| L3 | The id is `n-` and the first 8 hex digits of a hash of session, time, text and a counter of the element. | Unique across machines, which the shared artifact of LN1.2 needs. The counter keeps two equal notes at one instant apart. | A counter alone (`n-1`, `n-2`): two machines would make the same id. |
| L4 | `notes/open` gets the note without its text: `id` and `session`, and no disposition yet. The value is a set keyed by id. | The invariant of `notes/open`: never the text outside the private store. | Put the text in the value for the status bar: a private text on the hub. |
| L5 | The log line holds the id, not the text. | Each fact once; the text lives in the store. | The text in the log too: two private copies. |
| L6 | The answer is `noted (<id>)` as `answer.text`, after one store call. No other call waits. | "Returns at once" (the contract). The id lets the person refer to the note. | Answer before the store call: a failed keep would be silent. |
| L7 | A failed keep is a refusal with Q5 parts. Its remedy holds the note's words, so the person can type them again. `notes/open` and the log are not changed. | A lost note is the worst case (R18). | Keep the note in memory and retry later: the hub may stop. |
| L8 | `notes/open` survives an idle stop of the hub through the save and load of the elements' values (DEC-U41, HUB1.4). Learn writes no file of its own. | The hub's rule for every element. | Rebuild the set from the store at start: `notes/local` has no list operation in the contract. |
| L9 | An empty text, or a text of only blanks, is refused before any call. A text over 4000 characters is refused with the remedy "split it". | The `#Text` type; a note is short by nature. A store and an artifact document have limits. | Cut a long text silently. |
| L10 | The cost of an add without the store is counted with the Cachegrind helper against 5 ms times the conversion factor. | DEC-U38. 5 ms keeps a note well inside the hub's "answer at once". | A wall-clock assert. |

## Ports and message types

- Answers `notes/add` (`request` → `answer`) as the instance `learn`.
- Calls `notes/local` (`note` → `note`, op `keep`) and `log/append` (`log`).
- Writes the value `notes/open` (`note`, a set keyed by `id`).
- Uses the clock port for the time. Types: `msg.Request`, `msg.Answer`, `msg.Note`, `msg.Log`, `msg.Refusal`.
- Not built here: `notes/list`, `notes/collect` (LN1.4) and the call of `notes/artifact` (LN1.2).

## Tests

In memory, on the fake hub as the instance `learn`, with a fake clock. Each can fail:

- N1 `TestNoteMidStepIsRecordedWithSource` (card): with log lines of step 3.2 in session `s-41`, a `notes/add` gives
  one `notes/local` keep with id, session and text. The log gets `note <id>` after the step lines; the answer holds
  "noted".
- N2 `TestNotesOpenHoldsNoText`: after two notes, `notes/open` has two ids with their session and passes the
  value's invariant; no text in it.
- N3 `TestEqualNotesGetTwoIds`: the same text twice at the same time gives two ids and two keeps.
- N4 `TestStoreRefusesNoteNotLost`: a refusing store gives a refusal whose remedy has the words; `notes/open` and the
  log are unchanged.
- N5 `TestEmptyOrLongTextRefused`: blanks, and a text of 4001 characters, are refused with Q5; no call is made.
- N6 `TestAgentNote` (F8.e): the agent's note of a correction ("use issue, not ticket"), with actor `agent` and
  no proof, is kept the same way. This is LN1.1's part of IT21.
- N7 `TestNoteCost`: an add on fakes stays within its instruction budget (L10).
- N8 `TestNotesOpenAfterRestart`: after the hub's save and a new element's load, `notes/open` has the same ids.
- Contract tests (`verification.md`, LN1.1): the `notes/open` example "two open notes" and the two `notes/add`
  examples. Their call names `notes/artifact`; here it is `notes/local`. The tests run them with the store call
  mapped to `notes/local` and say so in their names. LN1.2 runs them unchanged.
