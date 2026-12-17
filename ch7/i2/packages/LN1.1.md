---
id: LN1.1
title: Capture a note
group: LN1
serves: [F54.a, F8.e]
in: [LOG1.3, MSG1.2]
where: [se/internal/learn/notes/add.go]
estimate_min: 75
---
# LN1.1 Capture a note

Outcome: the person or an agent types "/se:note <text>" in the middle of a step, gets "noted" at once and goes on
working; the note is kept privately with its session, and SE counts it as open.

For the person:

- "/se:note <text>" records the note and answers "noted" at once; the work goes on in the same turn.
- The note goes to the private local store now (LOG1.3's notes store, outside the repository). The private notes
  artifact follows once the SP8 spike reports; the store sits behind one interface for it.
- SE counts the open notes, but the count and the log never hold the note's text.
- The same note sent twice in a session is kept once.
- Left out: which step the note was taken in (the session is recorded, the step comes later); the field report and
  the retro.

## Changes at bless

The person blessed the design input as it was. Notes go to the private local store now; the artifact store follows
once the SP8 spike reports.

- N2: Learn keeps the note through one store interface. Today its one store calls `notes/local`. The artifact
  store (`notes/artifact`) is added behind the same interface after SP8. Before, Learn called the artifact first.
- N3: Learn always makes the id (the hash id). Before, the artifact's answer gave it.
- N7: the log line is `<id> kept locally`.
- Tests: A-2 is now `TestKeptLocallyOnly`, A-3 is `TestLocalStoreRefuses`. C1 and C2 script `notes/local` in place
  of the `notes/artifact` call of the examples (see Open 1).
- DEC-U52: no old note code is kept beside this one. DEC-U53: the Outcome sentence above. DEC-U54: this package
  touches no page.

## What the package does

It builds the Learn element's answer to `notes/add` (`/se:note`, `se note`). The ask carries the note's text and
the session. Learn keeps the note in the private local store of the Log (`notes/local`). It adds the note to
`notes/open`, without the text, and answers "noted" at once. The work goes on in the same turn (DEC-U9).

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| In: capture | the person (typed `/se:note <text>`), an agent, the shell (`se note <text>`) | hub request `notes/add`, answered by the instance `learn` | `request`: `kind`, `args.text` (the note, not empty), `actor`, `proof`, `session` (needed) | `answer`: `text: "noted <id>"`, `needs_person: false`; or a Q5 refusal (`cause`, `expectation`, `remedy`) |
| Out: keep | Learn calls the Log element | hub request `notes/local` | `note`: `op: keep`, `id`, `session`, `text` | `note`: `id`, `session` (no text) |
| Out: count | Learn writes, the agent, pages, process and work read | hub value `notes/open` (a set keyed by `id`) | | `note` per open note: `id`, `session`; never `text` |
| Out: trace | Learn calls the Log element | hub request `log/append` | `log`: `session`, `kind: note`, `text: "<id> kept locally"` | `answer` |

The commands `/se:note` and `se note` that send the ask are AB6 and the command line packages, not this one.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| N1 | Package `se/internal/learn/notes`, `Add(ask)`, served as the instance `learn` on the port `add`. | The card's `where`. | |
| N2 | Store: one interface `Store` (`Keep`, `Where`). Its one store today, `Local`, calls `notes/local` with `op: keep`, the id, the session and the text. A refusal is passed on with Q5. | Bless: the local store now, the artifact store after SP8, without a change to Learn. | The artifact first, then local (the first design input): it waits for SP8. Calls in `Add` itself: the artifact store would need a rewrite. |
| N3 | The id: `n-` and the first 12 hex digits of SHA-256 of the session, a newline and the text. | LOG1.3's finding: keep the same id on a retry. The same text twice in one session is one note. | A counter: a retry after a crash makes a second note. |
| N4 | The source is the ask's `session`. An ask with no session is refused with Q5 (remedy: send it from a session). The note's `step` stays empty here. | The ask's args are only `text` (contract). The session value has a package, not a step, and it does not outlive the hook (AB1.2 finding). | Read `session/events` for the step: a port with no contract row here, and its value is not reliable yet. |
| N5 | `notes/open` is a set keyed by id: `{id, session}`, never the text (its invariant). Learn holds the set and writes it after each add. It starts from the saved value it is given (DEC-U41: elements save their values at an idle stop). | The contract's `writes`. DEC-U41 answers LOG1.3's open point 1 for the ids Learn needs. | List the local store at start: the contract has no `list` op. |
| N6 | The answer is `text: "noted <id>"`, `needs_person: false`. | The examples want `=~"noted"`. The id lets a person refer to it. | Echo the text: a note is private; the answer may reach a log. |
| N7 | One `log/append`, `kind: note`, text `<id> kept locally`. Never the note's text. | The log shows that a note was taken. The text stays in the private store (F54.b). | No log line: a lost note would leave no trace. |
| N8 | An empty text, or one of only spaces, is refused with Q5 before any call. | `#Text` is non-empty; a blank note is a slip. | |

## Ports and message types

- Answers `notes/add` (`request` → `answer`) as the instance `learn`.
- Calls `notes/local` (`note` → `note`) and `log/append`.
- Writes `notes/open` (`note`, a set by `id`).
- Not called yet: `notes/artifact` (wired as `learn.store-best`). Its store comes after SP8; the wire stays.
- Types: `msg.Request`, `msg.Answer`, `msg.Note`, `msg.Log`, `msg.Refusal`.

## Tests

Contract (`se/internal/learn/notes/contract_test.go`, instance `learn`, fake hub):

- C1, C2 answer the asks of the examples "a note on the climate chamber" and "a note on the examples". The scripted
  call is `notes/local` in place of `notes/artifact` (Open 1). The answer matches "noted"; `notes/open` is written.
- C3 refuses a newer major version (through `fakehub.AskRaw`).
- C4, C5 `notes/local`: the ask is within assume; the answer of "a session without artifact tools" is taken.
- C6, C7 `log/append`: within assume; the answer of "an operation" is taken.

Element (`se/internal/learn/notes/add_test.go`):

- A-1 `TestNoteMidStepRecordedWithSource` (the card): a note in session `s-41` is kept with its session and listed
  in `notes/open` without its text.
- A-2 `TestKeptLocallyOnly`: the note goes to `notes/local` with the hash id; no `notes/artifact` call.
- A-3 `TestLocalStoreRefuses`: the refusal reaches the caller with cause, expectation and remedy; `notes/open` is
  unchanged.
- A-4 `TestSameNoteSameId`: a retry gives the same id and one entry.
- A-5 `TestNoSessionOrBlankTextRefused`.
- A-6 `TestLogLineHasNoText`.
- A-7 `TestOpenSetStartsFromSavedValue`: two adds after a start with one saved note give three entries.
- A-8 `TestStoreBehindOneInterface`: another store gets the note; `notes/local` is not called; the log line names
  the store.

## Red

The tests ran first against a stub `Add` that gave the plain error "not built".

- A-1, A-2, A-4, A-6, A-7, C1, C2, C4/C5, C6/C7: `Ask: refused: learn failed to answer notes/add: not built.`
- A-3: `the cause "learn failed to answer notes/add: not built"; want the store's cause`, `notes/open: map[]; want
  only the saved note`, `the scripted call 1, notes/local, did not happen`.
- A-5: `kit: want a refusal with cause, expectation and remedy (Q5), got the plain error not built`.
- C3 passed in red: the hub refuses a newer version before the element sees it. The test stays as a guard.

After the first build, two tests were still red. A-3: `notes/open: map[]`, because Learn wrote the saved set only
on the first add. Now `Serve` writes it at start. C6: `the element's log message lacks the fields step, tokens`;
a fixture of the note's log line was recorded (`log/a-note-kept-locally.yaml`).

A-8 came with the store interface, after the integrator's note that SP8 is blessed too. Its red was a build failure
(`undefined: NewWith`), not a test failure.

## Design output

Outcome: the person or an agent types "/se:note <text>" in the middle of a step, gets "noted" at once and goes on
working; the note is kept privately with its session, and SE counts it as open. **Reached** for the Learn element:
an ask on `notes/add` is answered "noted <id>", the note is in `notes/local`, and `notes/open` lists it. Not yet
reachable by a person: nothing starts the Learn and Log elements in the hub (HUB1.4), and the `/se:note` and
`se note` commands are other packages (AB6, command line).

**Built.**

- `se/internal/learn/notes/add.go`: `Store` (`Keep`, `Where`), `Local` (on `notes/local`), `New(port, saved)` (with
  `Local`), `NewWith(port, store, saved)`, `Serve()` (writes the saved `notes/open`, then answers
  `notes/add`), `Add(ask)`, `ID(session, text)`.
- Fixtures: `request/a-note-on-the-climate-chamber.yaml`, `request/a-note-on-the-examples.yaml` (the asks),
  `answer/noted.yaml`, `log/a-note-kept-locally.yaml`.
- Tests: `se/internal/learn/notes/contract_test.go` (C1 to C7), `add_test.go` (A-1 to A-8).

`gofmt -l .`, `go vet ./...` and `go test ./...` in `se/` pass. `SE_HUB_OFF=1 go test -race` passes for the
package. No door was touched.

**Differences from the design input.**

- `Serve` writes the saved `notes/open` at start, so a reader sees the saved notes before the first add.
- A failed `log/append` does not undo a kept note. The note is kept; only its trace is lost.
- A failed write of `notes/open` after a keep is refused; the note stays in the local store under its id, and a
  retry gives the same id (N3), so nothing is doubled.

**Findings for later packages.**

- **HUB1.4.** `New` takes the saved `notes/open`. The hub's start of the Learn element passes the value it saved at
  the idle stop (DEC-U41).
- **LN1.2.** No conflict. LN1.2 ("artifact where offered, else local") stays and waits for SP8. It adds the artifact
  store behind `Store` and picks the store per harness (`NewWith`).
- **LN1.4 (collectors).** A note on another machine cannot be collected: only local notes exist now (LOG1.3's
  finding).
- **AB6 and the command line.** They send `notes/add` with `args.text` and the session. An ask with no session is
  refused.

## Open

1. **The contract examples of `notes/add` and `notes/open` script `notes/artifact`.** They wait for SP8 and stay
  unchanged. Until then, C1 and C2 run the examples' asks with `notes/local` scripted in its place, and Learn gives
  hash ids, not `n-1` and `n-2`. When the artifact store is built, the examples run as they are written.
