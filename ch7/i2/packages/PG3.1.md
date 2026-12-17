---
id: PG3.1
title: Review copy
group: PG3
serves: [F59.a, IF5.a]
in: [PG1.1, PG1.2, PG1.4]
where: [se/internal/pages/review/]
estimate_min: 300
---
# PG3.1 Review copy

Outcome: the person or a colleague marks a spot on any SE page or its snapshot, on a phone or a desktop, writes a
comment, and SE keeps it as a note: at once when SE serves the page, or from the snapshot file that comes back.

## Versions

| v | What changed |
|---|---|
| v1 | First design: an own export of a document. |
| v2 | Send-back (DEC-U54, DEC-U55): the review copy is a snapshot; served comments; notes; phones. |
| v3 | Send-back (DEC-U56): any page, not only documents; the snapshot keeps the reader's view. |
| v4 | Bless with changes (DEC-U64): comments become notes through `notes/add`, no `review/comment`; a snapshot carries the stored comments. |

## For the person

1. **Comments become notes.** SE takes the comments out of obs's comment model and adds one note per new or
   changed comment, through the notes path that exists. A note is outside information: private, not assumed
   correct (DEC-U64). Nothing new on the hub's contracts.
2. **A snapshot carries the comments on the page.** To keep a comment out of a snapshot, delete it first. A
   reader's post is that reader's whole set, so a deleted comment leaves the store.
3. **Risk taken:** obs-html cannot post a comment to a server yet (O8). I build and test SE's side against obs's own
   format. The browser tests of the served path wait for O8.

## Changes at bless

The person blessed PG3.1 with two changes.

1. **No `review/comment` contract and no new port.** Old R10 and the "Tell" row are gone. The comment format is
   obs's own. SE extracts the comments and makes notes of them (DEC-U64), through `notes/add`. R8 changes: no note
   files in `review/<page>/`. The comment model stays stored in obs's overlay format, in the state folder.
2. **A snapshot carries the comments on the page** (R13 reversed). No page option `Comments`, no default that
   strips them. `Feed` puts every stored comment into every build and every snapshot.

## Bottom line

PG3.1 is SE's review mechanism, the same for every page. obs-html's Comments bar is on every page already. PG3.1
takes a reader's comment model, checks it, stores it in obs's overlay format and adds a note per new or changed
entry. It feeds the stored comments into each build and each snapshot. It sets the snapshot's view. It writes no
page script, no style and no second snapshot mechanism.

## What obs-html already has

Read on obs-html's provisional branch (`claude/se-ui-provisional`) and in obs.

- **Comments bar**: a dock bar on every artifact, in every layout, always on. Save, Load, Copy comments. Comments on
  selected text, on a table row, on a figure, with replies, resolve, accept and reject.
- **Extract**: `obs-html --extract-comments COPY --comments-output F` gives one file per author:
  `{version, files, names: [author], comments, decisions, states}`.
- **Overlay files** (obs `overlay.py`, `comments.schema.json`): a principal's comments live in
  `<manifest stem>.comments.<principal>.json` next to the manifest, as `{version, principal, names, comments,
  decisions, states}`. obs puts their union, by id, into the page. An id is unique across all overlay files.
- **The principal** of an author is its file-name form: no accents, lower case, other characters as `-`.
- **View setting**: "Show as pages" on every layout. A saved copy opens with its declared `layout`.
- **Served answers**: a served page posts bless verdicts and field edits. Review comments are not in that payload
  (O8).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | Package `se/internal/pages/review`, with six small parts: `Intake`, the store, `Notes`, `Feed`, `View` and `Served`. The Interfaces table says what each does. | The card's `where` folder. Each part is small. | A review package per kind of page: DEC-U56. |
| R2 | Comments are on for every page: obs-html's Comments bar is always on. PG3.1 changes no page's layout. A page cannot turn comments off. | DEC-U56: one menu on every page. obs-html already does it. | A flag per page: some pages would lack comments. |
| R3 | A review copy is PG1.2's snapshot. Its view is the choice `view`: `page` (the page's own layout, default) or `document` (`layout: paged`). An unknown value is refused. `frame.Page` gets a `Layout` field for it. | DEC-U56. obs-html does not save the session toggle, so the snapshot sets it. | Always the document view: the last-but-one version. |
| R4 | The view setting is obs-html's "Show as pages". PG3.1 adds nothing to it. | DEC-U56. | An SE view switch. |
| R5 | One intake for every source: `Intake.Take(page, model)`. `model` is obs's returned form, one author (`names: [author]`), as `--extract-comments` gives it and as O8 posts it. | obs owns the format. One path for the served page and PG3.3. | A format of SE's own. |
| R6 | The intake checks the model as obs's schema does: fields, enums, id and time patterns, target or reply, authors in `names`. A refused model writes nothing and adds no note. The check is Go code; the real suite checks the fixtures with obs. | Q5. A page is untrusted input. No JSON-schema library in SE. | Trust the page. A new Go dependency. |
| R7 | The model is that author's whole set. It replaces the author's stored set: new id is added, a changed payload is a change, a missing id is a delete. An id that another author's stored set holds is refused. | obs-html's bar posts the reader's whole set. A delete must work (change 2). obs: an id is unique across files. | Union only: a deleted comment would come back. |
| R8 | The store is one overlay file per author, `comments.<principal>.json`, in the page's state folder beside its vault (PG1.2 D3). Private: outside the repository. | Feed needs obs's format. The state folder is private. | Note files in `review/<page>/` (v3): the person's change 1. |
| R9 | One note per added or changed entry, through `notes/add` (`{text}`). The text starts "Outside comment, not checked:" and names page, item, author and the comment's text. A delete adds no note. Notes go first; the store is written only when all notes are added. | DEC-U64: outside information, private, not assumed correct. The existing notes path. A failed note leaves the store unchanged, so a repost adds it again. | A new message to the hub (old R10). |
| R10 | `item` comes from the target: the page gives a map from note slug to item ID. A target in an item's chapter, or a row whose record ID is an item's slug, gets that item. Else the comment is on the page. | PG1.4's seam: a comment goes to the item's own note. | A lookup call to PG1.4. |
| R11 | `Feed(store)` gives the stored overlay files as vault files `manifest.comments.<principal>.json`. Pages adds them to every build and every snapshot through `frame.Page.Files`. | A comment sent at once must not vanish at the next build. A snapshot carries the comments on the page (change 2). | A comment option per page (v3 R13). |
| R12 | Served transport: O8 in obs-html. `obs-html serve` writes the reader's post to `comments.<principal>.json` beside the artifact. `Served.Poll` reads each such file on a clock tick and passes it to the intake. An unchanged file changes nothing (R7). | DEC-U55: a comment goes to the server at once. No state in the poller: the intake's compare is enough. | An SE script in the page. NATS from the browser. |
| R13 | A snapshot keeps the Comments bar and Save on and has no token (PG1.2 D15). Reading a returned snapshot is PG3.3, through `Intake.Take`. | DEC-U55, DEC-U56. The card split. | Read returned files here. |
| R14 | Phones: the real suite checks the bar at 412 px. A failure is an obs-html finding. | DEC-U45. | |
| R15 | The cockpit is not on the page system yet (CP1). Once it is, R2 gives it comments with no work here. | DEC-U56. | A comment bar in CP1's file now. |

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Comment, served | the reader | the page's Comments bar, HTTP `POST` to its own address with `obs-answers` (O8) | obs's returned form, one author | `{written}`; the bar shows "Sent" or "Not sent" |
| Served file to SE | Pages, on clock ticks | `review.Served{Dir, Read, List, Intake}.Poll(page)` | each `comments.<principal>.json` in `Dir` | passed to `Intake.Take` |
| Intake | Pages; PG3.3 | Go: `review.Intake.Take(p Page, model []byte) (Result, error)` | `Page{Name string; Items map[string]string}`; the model | `Result{Added, Changed, Deleted, Same int}`; `*io.Refused` with cause, expectation, remedy |
| Store | the intake | Go interface `review.Store{Read, Write, List}`, bound to the state folder | `comments.<principal>.json` | written |
| Note | the intake | Go interface `review.Notes{Add(text string) error}`; `review.HubNotes` calls `notes/add` on the port `note` of Pages (wire `pages.note`) | `{text}` | the note's answer |
| Feed | Pages at each build and snapshot | Go: `review.Feed(s Store) (map[string]string, error)` | the store | vault files `manifest.comments.<principal>.json` |
| View | PG1.2's snapshot | Go: `review.View(p frame.Page, view string) (frame.Page, error)` | `page` or `document` | the page with its layout |
| Make a review copy | the person, the agent | PG1.2's `se snapshot <page> [--choice view=document]` | as PG1.2 | as PG1.2 |

## Tests

Normal suite, in memory (`se/internal/pages/review/review_test.go`; a map store and a notes fake):

- R-1 `TestEveryPageKeepsItsLayout`: `View` with `page` keeps an app page's layout; Feed's files change no layout.
- R-2 `TestSnapshotKeepsReadersView`: `document` gives `layout: paged` in the vault; an unknown value is refused
  with cause, expectation and remedy.
- R-3 `TestCommentBecomesNote`: one comment gives one note with page, author and text, marked as outside and not
  checked; the store holds the author's overlay file.
- R-4 `TestStoreRoundTrip`: comments, replies, decisions, states, a row comment and a batch go to the store and back
  to equal entries.
- R-5 `TestRepostIsHarmless`: the same model twice adds no note and writes nothing the second time.
- R-6 `TestOwnChangeStoredOtherRefused`: an author's edit is a change with one note; a model with an id of another
  author is refused, nothing written.
- R-7 `TestBadModelRefused`: a wrong version, no `names`, an author not in `names`, or no JSON is refused.
- R-8 `TestCommentOnItem`: a target in an item chapter or on its row names the item; elsewhere no item.
- R-9 `TestDeleteLeavesStoreWithoutNote`: an entry missing from the author's next model leaves the store; no note.
- R-10 `TestFeedGivesOverlayFiles`: one file per author with obs's name pattern, in overlay form.
- R-11 `TestSnapshotCarriesStoredComments`: a page built with `Feed` has every stored comment in its vault.
- R-12 `TestServedFileReachesIntake`: a `comments.<principal>.json` reaches the intake on `Poll`; unchanged, nothing.
- R-13 `TestNoteFailureKeepsStore`: a failed note leaves the store unchanged; the repost adds the note.
- R-14 `TestNotesGoThroughNotesAdd`: on the fake hub, `HubNotes.Add` calls `notes/add` with the text alone.

Real suite (`SE_REAL=1`, `se/internal/pages/review/real_test.go`, obs and obs-html from their provisional branches):

- R-R1 `TestRealFixturesPassObsSchema`: each fixture, stored and fed, passes obs's own check (`obs-document` builds a
  vault with the overlay files).
- R-R2 `TestRealSnapshotCarriesComments`: a page built with Feed has the comment in its island; `--extract-comments`
  gives it back, and `Intake.Take` sees it as the same.
- R-R3 `TestRealDocumentView`: a page with `view=document` opens paged.

Browser tests at 412 px (comment on a row, both views, the served path) need O8 and a page test kit (PG1.5). They
are not built here; see Open.

## Open

- **O8, an obs-html change:** on a page served with the `obs-answers` token, the Comments bar posts the reader's
  whole set after each change; `obs-html serve` writes it to `comments.<principal>.json` beside the artifact.
- **For PG1.2:** its build and snapshot of a vault page call `Feed` and put the files in `frame.Page.Files`; its
  snapshot calls `View` with the choice `view`; it binds `Store` to `<state>/pages/<workspace>/<page>/comments/`.
- **For PG3.3:** a returned copy holds old sets of other authors. Take only the returning reader's set, or merge.
- **The menu's Snapshot entry** (PG1.2 D17) should pass the reader's view as `view`.

## Red

With stubs that compile, each test failed for its own reason:

- R-1 was green on the stub: it guards that `View` and `Feed` keep the page's layout.
- R-2: `the document view is not paged`; `an unknown view gives <nil>; want a refusal`.
- R-3: `result {Added:0 ...}; want one added`; `notes []; want ["Outside comment, not checked. ..."]`.
- R-4: `unexpected end of JSON input` (no overlay file in the store).
- R-5: `a repost gives {Added:0 ...}, 0 writes, 0 notes; want 7 same, nothing new`.
- R-6: `an edit gives {Added:0 ...}; want one changed`.
- R-7: `bad state: <nil>; want a refusal`, and the same for each bad model.
- R-8: `notes:` (empty) against the seven expected notes.
- R-9: `result {Added:0 ...}; want 1 same, 6 deleted`.
- R-10: `Feed gives []`.
- R-11: `the vault lacks c-ana-1`, and each other id.
- R-12: `the first poll gives {Added:0 ...} and 0 notes; want one added`.
- R-13: `a failed note gives no error`.
- Frame: `the manifest has not the layout of the page`; `the file "manifest.md" gives <nil>; want a refusal`.

The real tests R-R1 to R-R3 were written after the code and were green at their first run.

## Design output

### For the person

1. **Outcome reached for SE's side.** A comment in obs's format becomes a note, marked as outside and not checked.
   Every build and every snapshot of the page carries the stored comments.
2. **Notes go through `notes/add`.** Pages calls the existing request on the wire `pages.note`, the same wire as
   PG1.2's. No new contract.
3. **Risk taken:** the served path waits for O8 in obs-html. The browser tests at 412 px are not built.

### Details

Outcome reached for SE's side: a comment in obs's format becomes a stored overlay file and one note per change, and
every build and snapshot of the page carries it. The served path waits for O8 in obs-html.

- **Built:** `se/internal/pages/review/` (`review.go`, `model.go`, tests, fixtures in `testdata/`).
  `frame.Page` has two new fields: `Layout` and `Files`.
- **Checked against obs:** the fixtures go through the store into a vault, and obs builds the page with them.
  `obs-html --extract-comments` gives them back, and the intake finds them all the same.
- **Differs from the design:** none of substance. The R-1 test checks the layout only. Comments are on in
  obs-html for every page, so there is no flag to test.
- **Dependency:** `golang.org/x/text` became a direct dependency for the author's file-name form. It was already in
  the module graph.
- **Not built:** the browser tests at 412 px and on the served page. They need O8 and a page test kit (PG1.5).
- **Wire:** `pages.note: notes/add`, the same line as PG1.2's. It is a wire to an existing request, not a new
  contract. `wiring.yaml` merges cleanly with PG1.2. `ports.yaml` conflicts; take PG1.2's file, which holds every
  line of PG3.1's. R-14 failed first with "no port of pages is bound to it".
- **Findings:** a reply or state of another author keeps its
  comment from a delete: the intake refuses a set that would break obs's build.
