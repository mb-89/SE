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
| N2 | The door `log.NoteStore` (`Put`, `Get`, `Delete`) in `se/internal/io/logfile`: the real module and a fake, one door suite. `OpenNotes` refuses a folder in the repository, as `Open` does. | LOG1.1 A1 and A3: only door modules touch the disk. | The files port: it serves the repository only. |
| N3 | A put writes a temp file, then renames it into place, with mode 0600. | A crash leaves the old note or the new one, never a part. The notes are private. | Write in place: a cut write breaks the note. |
| N4 | `keep` needs `id`, `session` and `text`. A keep of an id with the same note again answers it again; with another note it is refused with Q5, and the first stays. | Learn may retry a keep; a second note under one id would lose the first silently. | Overwrite: a silent loss. |
| N5 | The answer of `keep` is the note with no text and no `op` (`id`, `session`, `step`, `path`). `return` gives the whole note with its text. | The text stays in the private store; Learn asked for it only on `return`. The example answers `id`. | Echo the text on keep: more copies of private text on the hub. |
| N6 | `delete` removes the file and answers the note's id and session. A delete of a missing note answers the same, with no error. | A retro may delete twice (a retry); the end state is the same. | Refuse: a retry would fail. |
| N7 | `return` of a missing note is refused with Q5. An id is a file name (as a session is, LOG1.1 A8). | An empty note cannot tell "no note". | Escape the id: two ids could share a file. |
| N8 | `Notes.Serve(port)` answers `notes/local` on the instance `log`, beside `Log.Serve`. | Wiring: `log.notes-local`. Two small types, one per store. | One type for log and notes. |

## Ports and message types

- Answers `notes/local` (`note` → `note`) on `sio.HubPort`, as the instance `log`.
- Uses its own door `log.NoteStore` and `sio.OS` (only for the folder).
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

Door (`se/internal/io/logfile/notes_test.go`, fake always, real with `SE_REAL=1`):

- D7 `put, get and delete`; a missing note is `fs.ErrNotExist`; a bad name is refused.
- D8 `nothing inside the repository` (the card): `OpenNotes` in the repository is refused; the real module writes no
  file under it; the file is not readable by others.
- D9 `a note survives a restart` (real): a note put by one door is read by a new door on the same folder.
- D10 `TestNotesDir`: the folder beside `sessions/`.
