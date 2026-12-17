---
id: LOG1.3
title: Local notes store
group: LOG1
serves: [F54.b]
in: [LOG1.1, MSG1.2]
where: [se/internal/log/notes.go]
---
# LOG1.3 Local notes store

## What the package does

It builds the Log element's answer to `notes/local`, Learn's fallback note store where the harness has no artifact
tools. It keeps, returns and deletes private notes. Each note is one file in the user's state folder, outside the
repository, so a note survives a restart and never enters the repository.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| N1 | One file per note: `<state>/se/<workspace>/notes/<id>.json`, the note as its JSON message without `op`. `logfile.NotesDir` gives the folder, beside `sessions/`. | `notes/artifact` keeps one document per note; the same shape makes the two stores alike. The folder is LOG1 D1's. | Notes as lines in the session log (the contract says "in the local log"): a delete would rewrite a log file, and the log is append only. |
| N2 | The door `log.NoteStore` (`Read`, `Write`, `Delete`) is `statedir` (IT1.1's door of the state folder) opened on `logfile.NotesDir`. This package adds `Delete` to `statedir`. `statedir.Open` refuses a folder in the repository. | LOG1.1 A1 and A3: only door modules touch the disk. Reuse: `statedir` merged while this package was built and already writes whole files. | A notes door of its own in `logfile` (the first build, dropped at the merge); the files port: it serves the repository only. |
| N3 | A write goes to a temp file (mode 0600), then is renamed into place (`statedir.Write`). | A crash leaves the old note or the new one, never a part. The notes are private. | Write in place: a cut write breaks the note. |
| N4 | `keep` needs `id`, `session` and `text`. A keep of an id with the same note again answers it again; with another note it is refused with Q5, and the first stays. | Learn may retry a keep; a second note under one id would lose the first silently. | Overwrite: a silent loss. |
| N5 | The answer of `keep` is the note with no text and no `op` (`id`, `session`, `step`, `path`). `return` gives the whole note with its text. | The text stays in the private store; Learn asked for it only on `return`. The example answers `id`. | Echo the text on keep: more copies of private text on the hub. |
| N6 | `delete` removes the file and answers the note's id and session. A delete of a missing note answers the same, with no error. | A retro may delete twice (a retry); the end state is the same. | Refuse: a retry would fail. |
| N7 | `return` of a missing note is refused with Q5. An id is a file name (as a session is, LOG1.1 A8). | An empty note cannot tell "no note". | Escape the id: two ids could share a file. |
| N8 | `Notes.Serve(port)` answers `notes/local` on the instance `log`, beside `Log.Serve`. | Wiring: `log.notes-local`. Two small types, one per store. | One type for log and notes. |

## Ports and message types

- Answers `notes/local` (`note` → `note`) on `sio.HubPort`, as the instance `log`.
- Uses its door `log.NoteStore` (`statedir`) and `sio.OS` (only for the folder).
- Types: `msg.Note`, `msg.Refusal`.

## Tests

Element (`se/internal/log/notes_test.go`, fake store, fake hub as instance `log`):

- N-1 `TestContractNotesAnswersTheExample` (contract test 1): the example ask is answered with id `n-1`; the
  answer meets the kit; no call is made.
- N-2 `TestContractNotesRefusesNewer` (contract test 2): the ask with v: 2 is refused with Q5, through `AskRaw`.
- N-3 `TestNoteSurvivesARestart` (the card): a note kept by one element is returned by a new element on the same
  store, with its text.
- N-4 `TestKeepTwice`: the same note again is answered; another note under the id is refused, the first stays.
- N-5 `TestReturnAndDelete`: return gives the text; after a delete it is refused; a second delete is answered.
- N-6 `TestBadNoteAsks`: a bad id, a keep with no text, no op, another type: each refused with Q5.

Door (fake always, real with `SE_REAL=1`):

- S7 `a delete removes one file` (`statedir` door suite); a missing file is `sio.ErrNotFound`; a bad name is refused.
- D8 and D9 `TestRealNoteSurvivesARestartOutsideTheRepository` (`logfile/notes_test.go`, the card): a note written
  by one door is read by a new door on `NotesDir`; no file lands in the repository, also through a link; the file
  is not readable by others.
- D10 `TestNotesDir`: the folder beside `sessions/`.

## Red

The tests ran first against stubs that returned "not built". The door suite ran with `SE_REAL=1`. At that time the
door was a notes door of its own in `logfile` (`OpenNotes`, `RealNotes`, `FakeNotes`).

- N-1, N-3, N-4, N-5: `refused: log failed to answer notes/local: not built.`
- N-2, N-6: `kit: want a refusal with cause, expectation and remedy (Q5), got the plain error not built`.
- D7 (fake): `Get of a missing note: not built; want fs.ErrNotExist`; (real): `not built` from `OpenNotes`.
- D8: `OpenNotes(/w/repo) in the repository /w/repo: not built; want a refusal that names the repository`.
- D9: `not built`. D10: `NotesDir: "" not built`. Its bad-workspace half passed in red (the stub refuses all).

A mutation check after green: with the "one note per id" rule off, N-4 fails (`got no refusal`).

Before the report, the night branch brought `statedir` (IT1.1), which took the state folder rule out of `logfile`.
The merge conflicted in `logfile.go`. The notes door moved onto `statedir` (N2). D7 became S7 in the `statedir`
suite; it was written after the build, so it has no red of its own.

## Design output

**Built.**

- `se/internal/log/notes.go`: `NotesName`, `NoteStore`, `Notes`, `NewNotes(store)`, `Serve(port)` (answers
  `notes/local`), `Local(ask)`.
- `se/internal/io/logfile/logfile.go`: `NotesDir(os, workspace)`.
- `se/internal/io/statedir/statedir.go`: `Delete` on `Real` and `Fake`.
- Fixtures: `note/keep-a-note-locally.yaml` (the ask), `note/a-note-kept-locally.yaml` (the answer).
- Tests: `se/internal/log/notes_test.go` (N-1 to N-6), `se/internal/io/logfile/notes_test.go` (D8 to D10), S7 in
  `se/internal/io/statedir/suite_test.go`.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass after the merge. `SE_REAL=1 go test -race` passes for
`internal/io/logfile`, `internal/io/statedir`, `internal/hub/...` and `internal/log`. `GOOS=windows go build ./...`
passes.

**Differences from the design input.** The contract says "in the local log". The notes are files beside the logs,
not log lines (N1). The first door of its own was replaced by `statedir` at the merge (N2).

**Findings for later packages.**

- **LN1.1 (note capture).** It calls `notes/local` with an id it makes. Keep the same id on a retry; another text
  under a used id is refused.
- **LN1.2 and the retro.** A retro "on another machine" cannot reach local notes. Only `notes/artifact` crosses
  machines.
- **No list.** The contract has no op that lists the kept notes. After a restart, Learn must know its ids (see
  Open 1).
- **Who serves it.** As for LOG1.1: nothing starts the Log element yet, so no process answers `notes/local`.

## Open

1. **No op to list the local notes.** `#Note` has `keep`, `return` and `delete`. After a restart, Learn needs the
   ids to write `notes/open`. Provisional: none; the door could list `*.json` at little cost. Question for the
   person: add an op `list` to `#Note` (a change to `contracts.cue`), or does Learn keep its ids elsewhere?
2. **Notes beside the log, not in it (N1).** The contract says "in the local log". Question: is a folder of note
   files in the state folder what was meant?
3. **The answer of a keep has no text (N5).** Question: is that right, or should the answer echo the whole note?
