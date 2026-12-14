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

- "/se:note <text>" records the note and answers "noted" at once; the work goes on in the same turn.
- The note goes to the private notes artifact where the agent has one, else to a private local store. Never into the repository.
- SE counts the open notes, but the count and the log never hold the note's text.
- The same note sent twice in a session is kept once.
- Left out: which step the note was taken in (the session is recorded, the step comes later); the field report and the retro.

## What the package does

It builds the Learn element's answer to `notes/add` (`/se:note`, `se note`). The ask carries the note's text and
the session. Learn keeps the note in the best store there is: the notes artifact through the agent
(`notes/artifact`), else the local store of the Log (`notes/local`). It adds the note to `notes/open`, without the
text, and answers "noted" at once. The work goes on in the same turn (DEC-U9).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| N1 | Package `se/internal/learn/notes`, `Add(ask)`, served as the instance `learn` on the port `add`. | The card's `where`. | |
| N2 | Store order: call `notes/artifact` with `op: keep`, the text and the session. When the hub refuses it for no responder, or the responder refuses it, call `notes/local` with the same note. A refusal of both is passed on with Q5. | DEC-U9: the artifact where the harness has one, else the local store. The contract examples script the artifact call. | Local first and copy later: a note on another machine would be lost to a collector. |
| N3 | The id: the artifact's answer gives it. For `notes/local`, Learn makes it: `n-` and the first 12 hex digits of SHA-256 of the session, a newline and the text. | LOG1.3's finding: keep the same id on a retry. The same text twice in one session is one note. | A counter: a retry after a crash makes a second note. |
| N4 | The source is the ask's `session`. An ask with no session is refused with Q5 (remedy: send it from a session). The note's `step` stays empty here. | The ask's args are only `text` (contract). The session value has a package, not a step, and it does not outlive the hook (AB1.2 finding). | Read `session/events` for the step: a port with no contract row here, and its value is not reliable yet. |
| N5 | `notes/open` is a set keyed by id: `{id, session}`, never the text (its invariant). Learn holds the set and writes it after each add. It starts from the hub's saved value (DEC-U41: elements save their values at an idle stop). | The contract's `writes`. DEC-U41 answers LOG1.3's open point 1 for the ids Learn needs. | List the local store at start: the contract has no `list` op. |
| N6 | The answer is `text: "noted <id>"`, `needs_person: false`. | The examples want `=~"noted"`. The id lets a person refer to it. | Echo the text: a note is private; the answer may reach a log. |
| N7 | One `log/append`, `kind: note`, text `<id> kept in <artifact|local>`. Never the note's text. | The log shows that a note was taken and where. The text stays in the private store (F54.b). | No log line: a lost note would leave no trace. |
| N8 | An empty text, or one of only spaces, is refused with Q5 before any call. | `#Text` is non-empty; a blank note is a slip. | |

## Ports and message types

- Answers `notes/add` (`request` → `answer`) as the instance `learn`.
- Calls `notes/artifact` and `notes/local` (`note` → `note`), and `log/append`.
- Writes `notes/open` (`note`, a set by `id`).
- Types: `msg.Request`, `msg.Answer`, `msg.Note`, `msg.Log`, `msg.Refusal`.

## Tests

Contract (`se/internal/learn/notes/contract_test.go`, instance `learn`, fake hub):

- C1, C2 answer the examples "a note on the climate chamber" and "a note on the examples": the scripted
  `notes/artifact` call, the answer, and `notes/open` written.
- C3 refuses a newer major version (through `fakehub.AskRaw`).
- C4, C5 `notes/local`: the ask is within assume; the answer of "a session without artifact tools" is taken.
- C6, C7 `log/append`: within assume; the answer of "an operation" is taken.

Element (`se/internal/learn/notes/add_test.go`):

- A-1 `TestNoteMidStepRecordedWithSource` (the card): a note in session `s-41` is kept with its session and listed
  in `notes/open` without its text.
- A-2 `TestFallsBackToLocal`: with no `notes/artifact` responder, the note goes to `notes/local` with the hash id.
- A-3 `TestBothStoresRefuse`: the refusal reaches the caller with cause, expectation and remedy; `notes/open` is
  unchanged.
- A-4 `TestSameNoteSameId`: a retry gives the same id and one entry.
- A-5 `TestNoSessionOrBlankTextRefused`.
- A-6 `TestLogLineHasNoText`.
- A-7 `TestOpenSetStartsFromSavedValue`: two adds after a start with one saved note give three entries.
