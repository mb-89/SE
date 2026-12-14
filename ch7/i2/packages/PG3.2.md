---
id: PG3.2
title: Comments in the file
group: PG3
serves: [F59.b, DEC-2d]
in: [PG3.1]
where: [se/internal/pages/review/comments/]
estimate_min: 270
---
# PG3.2 Comments in the file

Outcome: a colleague with only a browser opens a snapshot file that SE made, comments on it, saves it, and the
saved file holds every comment, theirs and the earlier ones, so that SE can read all of them back.

## Versions

| v | What changed |
|---|---|
| v1 | First design input. |
| v2 | Blessed without changes; built. Design output added. |

## For the person

Open the mockup first: [`PG3.2.mockup.html`](PG3.2.mockup.html). It is drawn by hand with made-up data; obs-html
draws the real page.

1. **The colleague's side is obs-html's, and it exists.** The Comments bar in every snapshot takes a name, a
   comment on a marked spot and a reply. Save writes the comments into the file: in place in Chrome and Edge, as a
   download in other browsers. PG3.2 adds no page code. It proves this round trip on SE's own snapshot in a real
   browser, also at phone width and with a second colleague on the first one's copy.
2. **CUE checks the comment format (your rule).** CUE reads obs's own `comments.schema.json` and checks every
   comment set with it. SE's extra rules (author in `names`, a reply answers a known comment, one decision per
   reviewer and target) are CUE too. PG3.1's Go check (about 170 lines) and PG1.2's second reader of the file go.
   Rejected: keep the Go check (it breaks your rule); a hand copy of the schema in CUE (it drifts from obs).
3. **One rule stays in Go:** a chain of replies that loops. CUE cannot follow a chain of any length.
4. **The browser run uses Node with the pre-installed Playwright, as CP1 does**, started from a Go test.
   Rejected: `chromedp` (a new Go dependency for a test); waiting for the page test kit (PG1.5), which would leave
   F59.b without a demonstration.
5. **Risks taken.** Only Chromium is in the container. The other browsers' path (download) runs in Chromium with
   the picker removed; the real save dialog needs a device. A colleague who types no name comments as "Reviewer",
   so two such colleagues look like one person: a finding for obs-html, not built here.

## Bottom line

The in-file comments work in obs-html today. PG3.2 makes them SE's in two ways. First, a real browser shows that a
comment made in an SE snapshot survives a save, on both save paths and at phone width. Second, SE gets one reader of
a saved file and one check of obs's comment format, and that check is CUE on obs's own schema.

## What obs-html already has

Read on obs-html's provisional branch (`claude/se-ui-provisional`), `bars/comments.js` and `comment-model.js`.

- **Comments bar**: a name field, a comment on selected text, a row or a figure, replies, resolve, accept and
  reject. The name is kept in the browser's storage.
- **Save** (`saveReviewedCopy`): with `showSaveFilePicker` (Chrome, Edge) it writes the file the reader picks;
  else, or when the write fails, it offers a download `<title>-reviewed.html`. Before it saves, it restores the
  page's scripts and assets, so the copy opens offline again.
- **The island** in the saved copy: `<script id="obs-comments" type="application/json" data-comment-island>` with
  `{version: 1, files, names: [reader], comments, decisions, states}`. It holds every comment on the page, the
  earlier ones too; only `names` is the reader's.
- **Leave guard**: leaving with unsaved comments asks first. A notice offers "Download changed HTML".
- **Load**: the bar merges other saved copies by id. That is the browser's merge; SE's is PG3.3.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | PG3.2 writes no page code. The colleague's comment, save and leave guard are obs-html's Comments bar, unchanged. | It exists and works on every page (PG3.1 R2). DEC-U56: one comment system. | An SE save script in the snapshot: a second mechanism. |
| C2 | The comment format is checked by CUE. SE embeds a copy of obs's `comments.schema.json` and reads it with CUE's JSON Schema import at start. No Go mirrors the schema. | The person's rule: where CUE provides the logic, use CUE. obs owns the format, so its file is the source. The probe read it and checked PG3.1's fixtures. | Keep PG3.1's Go check (R6): breaks the rule. A schema rewritten by hand in CUE: drifts from obs. A JSON Schema library in Go: the logic is in Go again. |
| C3 | One file `comments.cue` defines the three forms on obs's definitions: `#Island` (a saved copy), `#Returned` (one reader's set, PG3.1's intake) and obs's own `#Overlay` (the stored file). It also holds SE's rules across entries: an author is in `names`, ids are unique, a reply answers a comment of the set, a state names a comment, a reviewer decides a target once. | One place for the format and its rules. CUE comprehensions express each of these rules. | The rules in Go beside the schema: two languages for one format. |
| C4 | A reply chain that loops (A answers B, B answers A) is the one check in Go, about 15 lines. | CUE cannot follow a chain of any length. | Leave it out: obs refuses such a set at the build, and a page would break. |
| C5 | The CUE errors become SE's refusal: the first error gives the cause (path and value), the form gives the expectation, and the remedy is "send the comments as obs-html writes them". | A refusal names cause, expectation and remedy. CUE's raw text is long. | Pass CUE's text through: unreadable for the person. |
| C6 | One reader of a saved file: `comments.Read(page)`. It walks the script elements only, as SP5's reader does, takes the one island, and checks it as `#Island`. PG1.2's reader in `data/readback.go` goes; `ReadBack` calls `comments.Read`. | DEC-U52: one path, the old one removed. PG3.3 needs the same reader. | Keep two readers: they would drift. obs-html's `--extract-comments`: Python on the read path. |
| C7 | PG3.1's intake calls `comments.Check(Returned, model)` and `comments.CheckSets(stored)`. Its Go check (`check`, `parseTarget`, `target.check`, most of `checkUnion`) goes. Its tests stay and must stay green. | DEC-U52. PG3.1's tests guard that nothing is lost in the port. | Leave PG3.1 alone: two checks of one format. |
| C8 | The embedded schema is pinned: a header comment names obs's branch and commit. A real test compares the copy with the installed obs's file. | A copy must not drift without a red test. | Read the schema from the installed obs at run time: the normal suite has no obs. |
| C9 | The browser run is a Node script with the pre-installed Playwright, started by a Go real test (`SE_REAL=1`). Go builds the snapshot before and reads the saved files after. | CP1 D13 and SP5 use this pattern. Playwright for Go is not installed. | `chromedp`: a new dependency (DEC-U57) for a test. Wait for PG1.5: F59.b stays undemonstrated. |
| C10 | Two save paths are run. Download: the picker is removed, as in Firefox and Safari. In place: the picker is replaced by one that returns a handle to a file the test owns; obs-html's write code runs as it is. The real dialog is a device demonstration (Open). | Headless Chromium cancels the real picker (SP5). The download path is what the other browsers take. | Mark the in-place path held without a write. |
| C11 | Every browser case opens the snapshot from `file://` with the network off. | F59.a and F59.b: only a browser, offline. | A served page: that is PG3.1's path. |
| C12 | The comments stay private (DEC-2d): snapshot files and saved copies stay in `review/`, outside Git (PG1.2). PG3.2 changes nothing there. | DEC-2d binds it. | |

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Comment in the file | the colleague | obs-html's Comments bar in the snapshot file, opened from `file://` | name; a marked spot (text, row or figure); the comment's text; or a reply to a comment | the island in the page holds the comment; the leave guard is on |
| Save | the colleague | Save in the Comments bar | none | Chrome, Edge: the picked file is written. Others: a download `<title>-reviewed.html`. The bar says "HTML saved." or "Download started." |
| Read a saved file | PG1.2's `ReadBack`; PG3.3's import | Go: `comments.Read(page []byte) (Island, error)`; the caller reads the file through the files door | the saved file's bytes | `Island{Files, Names []string; Comments []Comment; Decisions, States []json.RawMessage}`, `Comment{ID, Author, Created, State, MediaType, Text, InReplyTo string; Target json.RawMessage}`; or `*io.Refused` with cause, expectation, remedy |
| Check one set | PG3.1's `Intake.Take` | Go: `comments.Check(f Form, b []byte) error`, `Form` one of `Island`, `Returned`, `Overlay` | the set as JSON | nil, or `*io.Refused` |
| Check stored sets together | PG3.1's `Intake.Take` | Go: `comments.CheckSets(sets [][]byte) error` | every author's overlay file | nil, or `*io.Refused` (an id twice, a reply to no comment, a loop, a second decision) |
| Notes | unchanged | `notes/add` on the wire `pages.note` (PG1.2, PG3.1) | `{text}` | the note's answer |

No new hub request, port, door or contract. The package does no I/O: the schema is embedded with `go:embed`.

## Tests

Normal suite, in memory (`se/internal/pages/review/comments/comments_test.go`):

- C-1 `TestObsSchemaReadByCUE`: the embedded schema compiles through CUE and gives the comment, decision, state and
  target definitions.
- C-2 `TestFormsAcceptObsFixtures`: PG3.1's fixtures pass as `Returned`; their overlay files pass as `Overlay`; an
  island made of them passes as `Island`.
- C-3 `TestBadSetsRefused`: wrong version, no `names`, an author not in `names`, an unknown state, a reply with a
  target, a reply to no comment, an id twice, a second decision: each refused with cause, expectation and remedy.
- C-4 `TestReplyLoopRefused`: a loop of two replies is refused; a chain of three that reaches a root passes.
- C-5 `TestReadSavedCopy`: a small saved page gives its island's comments, with author, text and target.
- C-6 `TestReadNeedsOneIsland`: no island, two islands, or island text inside a script's code: refused, and the
  code is not taken for an island.
- C-7 `TestEscapedTextReadsBack`: a comment `</script> stays text`, written as obs-html escapes it, reads back
  unchanged.

The ports (existing tests, unchanged, must stay green): PG3.1's `review_test.go` (R-3 to R-13, the refusals of R-7
now through CUE) and PG1.2's `readback_test.go` (S-10).

Real suite (`SE_REAL=1`, `se/internal/pages/review/comments/real_test.go`; obs and obs-html from their provisional
branches, Node with the pre-installed Playwright and Chromium):

- B-1 `TestRealCommentSurvivesDownload` (the card's test): Go builds a snapshot with stored comments. The browser
  opens it from `file://`, network off, picker removed. It types a name, marks text, comments and saves. The
  download, opened again offline, shows the comment; `comments.Read` gives it with author, text and quote, and the
  stored comments too.
- B-2 `TestRealCommentSurvivesSaveInPlace`: the same with the picker's handle; the written file holds the comment.
- B-3 `TestRealSecondColleague`: a second reader opens the first one's saved copy, replies and adds a comment, and
  saves. `comments.Read` gives both readers' entries; the first one's text is unchanged.
- B-4 `TestRealPhoneWidth`: B-1 at 412 px (DEC-U45).
- B-5 `TestRealSavedCopyKeepsMarker`: the saved copy still has the snapshot's marker (PG1.2) and passes the
  frame's offline check (PG1.1).
- B-6 `TestRealSchemaCopyIsObs`: the embedded schema equals the installed obs's `comments.schema.json`.

## Open

- **The real save dialog** in Chrome and Edge, on Windows and Linux: needs a device (as SP5).
- **Firefox and Safari:** not in the container. They take the download path, which B-1 runs in Chromium.
- **For obs-html:** in a snapshot, ask for the name before the first comment. Without a name, every colleague is
  "Reviewer", and PG3.1's intake takes their sets as one person's.
- **For PG3.3:** `comments.Read` gives the whole island, every author's entries. Split it by author before the
  intake; take only the returning reader's set or merge (PG3.1's note).

## Red

With a stub that compiled (every function gave zero values), each new test failed for its own reason:

- C-1: `CUE did not give #comment from obs's schema`, and the same for `#decision`, `#state`, `#target`, `#resolved`.
- C-2 was green on the stub: it guards that obs's fixtures pass.
- C-3: `no JSON: <nil>; want a refusal`, and the same for each of the 13 bad sets.
- C-4: `a loop: <nil>; want a refusal`.
- `TestCheckSetsAcrossAuthors`: `an id in two sets: <nil>; want a refusal`.
- C-5: `read 0 comments, 0 decisions, 0 states, names []; want 6, 1, 1, Ben Okafor`.
- C-6: `no island: <nil>; want a refusal`; the same for two islands and a bad island.
- C-7: `index out of range [0] with length 0` (no comment read).
- PG1.2's S-10, after the port: `comments[0].target.note: field not allowed` (its fixture was not obs's format).

The real tests B-1 to B-5 first failed in the driver: `page.click: Timeout 30000ms exceeded` (the Comments bar is
opened from the bars menu), then on Reply (see the obs-html findings). SE's side was green once the driver was right.
B-6 was green at its first run.

## Design output

### For the person

1. **Outcome reached.** A colleague opens an SE snapshot from the disk, offline, comments and saves. The saved copy
   holds the comment, the stored ones and a second colleague's reply. SE reads all of them back. This was shown in
   Chromium on both save paths and at 412 px.
2. **CUE now checks the comment format**, on obs's own schema, with SE's rules in `comments.cue`. PG3.1's Go check
   and PG1.2's second island reader are gone: about 230 lines of Go fewer in those two packages. Only the reply-loop check is Go.
3. **Found in obs-html:** a click on Reply straight after typing a name is lost; the second click works. Without a
   name, a colleague comments as "Reviewer". Both are obs-html findings, not built here.

### What I built, where

| File | What |
|---|---|
| `se/internal/pages/review/comments/obs.schema.json` | A byte copy of obs's `comments.schema.json` (commit `95cb7c9` of `claude/se-ui-provisional`). |
| `.../comments/comments.cue` | `#Island` (obs's `#resolved`), `#Returned`, `#Authored`, `#Set`: author in names, unique ids, replies and states name a comment, one decision per reviewer and target. |
| `.../comments/comments.go` | `New() (*Checker, error)`; `Checker.Check(Form, []byte)`, `CheckSets([][]byte)`, `Read(page) (Island, error)`; the CUE error to a refusal; the reply-loop check. |
| `.../comments/comments_test.go` | C-1 to C-7 and `TestCheckSetsAcrossAuthors`. |
| `.../comments/real_test.go`, `browser.cjs` | B-1 to B-6: Go makes the snapshot through `data.Snapshot`, Node with Playwright drives Chromium, Go reads the saved file. |
| `se/internal/pages/review/model.go`, `review.go` | The intake checks through the `Checker` (field `Intake.Check`, built at first use). Only decoding is left. |
| `se/internal/pages/data/readback.go` | `ReadBack` reads the island with `Checker.Read`; the SP5 reader port is gone. |

### How it differs from the design input

- **A `Checker` value, not package functions.** SE's standing check (`TestNoGlobalState`) forbids package-level state.
  `comments.New()` compiles the CUE once (about 7 ms); the intake keeps one in `Intake.Check`. `ReadBack` builds one
  per read-back.
- **The forms are `FormIsland`, `FormReturned`, `FormOverlay`**: the name `Island` is the reader's result type.
- **obs's schema has the island form already** (`#resolved`), so `#Island` is obs's definition with SE's rules.
- **PG1.2's read-back fixture changed**: its island was not obs's format (a target `note`, no times, no media types).
  It is now a valid island with the same three comments; the test asks the same.
- **The overlay check takes obs's root schema** and adds `#Authored` and `#Set` in Go, by unifying the CUE values.

### Findings for later packages

- **obs-html:** the name field's `change` re-renders the comment list on blur. A click on Reply right after typing the
  name lands on a removed button and is lost. Fix: keep the cards when only the name changed, or render on `input`.
- **obs-html:** in a snapshot, ask for the name before the first comment; else every colleague is "Reviewer".
- **obs-html:** the built page's island says `names: ["Reviewer"]` before anyone typed a name. Harmless for SE: the
  island form does not tie authors to names.
- **PG3.3:** `Checker.Read` gives the whole island; split it by author before `Intake.Take`. A saved copy's island
  holds the stored comments too, so the intake sees them as the same (R7).
- **PG1.5 (page test kit):** `browser.cjs` shows the steps a kit needs: open the bars menu, dock a bar, close the menu,
  pick a save path. The kit may take it over.

### Checks

`gofmt -l` empty, `go vet ./...` and `go test ./...` pass in `se/`. With `SE_REAL=1` (obs and obs-html of
`claude/se-ui-provisional`, the style, Node with Playwright and Chromium) `go test ./internal/pages/...` passes:
B-1 to B-6, and PG1.1's, PG1.2's and PG3.1's real suites on the CUE check.

### Time

- **Work:** 50 min (design input with the CUE probe and the mockup, the comments package, the port, the browser
  driver).
- **Overhead:** 20 min (reading obs-html and PG1.2 and PG3.1, two base merges, installing obs and obs-html, reports).
- **Lost:** 10 min (the global-state check forced the `Checker` rework; the driver missed the bars menu; the lost
  Reply click took a probe to explain).
