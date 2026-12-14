---
id: PG3.1
title: Review copy
group: PG3
serves: [F59.a, IF5.a]
in: [PG1.1, PG1.2, PG1.4]
where: [se/internal/pages/review/]
estimate_min: 360
---
# PG3.1 Review copy

Outcome: the person or a colleague comments on an SE document in its review sidebar, on a phone or a desktop, and
each comment reaches SE: at once when SE serves the document, or inside a snapshot file that goes back.

## For the person

Open the sketch at phone width: https://claude.ai/artifact/XQkhahc7SfbD6KyDz3gaDp (the same file is
[`PG3.1/review.html`](PG3.1/review.html)). It is drawn by hand; obs-html draws the real pages and its Comments bar.

1. **Answer to your note:** you are right, it overlapped with DEC-U54. PG3.1 no longer exports anything of its own.
   A review copy is a document snapshot (PG1.2's one mechanism) with the review sidebar on. The sidebar is
   obs-html's existing Comments bar, not a new one. PG3.1 builds only the shared mechanism; what each document does
   with its comments is decided later, per document.
2. **Served:** a comment goes to SE at once. SE stores it as a note, one note per comment, and tells a connected
   agent through the hub. Nothing to save. If SE is gone, the page says "Not sent" and Save keeps the comments in a
   file (PG1.3's fallback).
3. **Snapshot:** a colleague comments with a browser only and presses Save. The comments are stored in the file,
   and the file goes back. Snapshot files go to the project's `review/` folder, out of Git. Reading a returned file
   into the same notes is PG3.3; it uses the same intake that PG3.1 builds.
4. **Views:** a document opens in the document view (pages). The reader can turn "Show as pages" off, as in
   obs-html today, and still comment. The sidebar works at 412 px; the real suite checks both views on a phone.
5. **A choice I made for you:** a snapshot holds the document's content but not the comments stored so far, unless
   the document says otherwise. So internal comments do not leave with a copy by mistake. Rejected: comments in by
   default.
6. **Risk taken:** obs-html's Comments bar cannot send a comment to a server today; it only saves and loads files.
   The served path needs a small obs-html change (O8, below). I build and test SE's side against the format obs
   already defines. If O8 is not in obs-html when I build, the one real test of the served path stays red and I
   report it.

## Bottom line

PG3.1 is the review mechanism for documents. It marks a page as a document so it opens in the document view with
the Comments bar. It takes comments from a served page, stores each as a note in `review/<document>/`, and tells
the hub. It feeds the stored comments back into the next build so the served page shows them. A review copy is a
document snapshot through PG1.2's `pages/snapshot`; PG3.1 gives it its rule. It writes no page script and no style.

## Changes after send-back

DEC-U54 and DEC-U55.

- **Removed:** the own export `review.Export`, the `review/export` request and its contract change (old R1, R7). A
  review copy is now `pages/snapshot` of a document page (PG1.2 D11).
- **Removed:** "the copy looks like a document, not like the app". A document opens in the document view; the reader
  can switch views and still comment.
- **Moved to PG1.2:** the `review/` file path and `.git/info/exclude` (old R4 is PG1.2 D16).
- **New:** the served path (comments to SE at once, stored as notes, the agent told), the notes fed back into the
  next build, the snapshot rule for comments, the phone checks.
- **Kept:** the offline check of the snapshot file (old R5), the comment bar on (old R6), the card's test "the copy
  opens with the network off".

## What obs-html already has

Read on obs-html's provisional branch (`claude/se-ui-provisional`) and obs's spec.

- **Comments bar** (`bars/comments.py`, `bars/comments.js`): a dock bar the reader opens. Reviewer name, Save
  (download the HTML), Load (merge returned copies by id), Copy comments. Selection comments, replies, resolve,
  accept and reject per item. Opening it turns on the review gutter.
- **The island** `script#obs-comments`: the comments and decisions in obs's core format (version, files, names,
  comments, decisions, states). Save writes it into the file.
- **Extract**: `obs-html --extract-comments COPY` gives one file per author in the core format, and the
  `obs-document --import-comments FILE --principal NAME` line that imports them.
- **Overlay files** (obs input model, "Comments and reviews"): a principal's comments live in
  `<manifest stem>.comments.<principal>.json` next to the manifest. obs reads every overlay file at build and puts
  their union, by id, into the island.
- **View switch**: Settings + exports, "Show as pages". Paged is the default for a document; the gutter follows the
  paper edge in pages.
- **Served answers** (`obs-html serve`, `sendAnswers`): a served page posts its answers (bless verdicts, field
  edits) to its own address with the `obs-answers` token. Review comments are not in that payload. This is the gap
  O8 closes.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | Package `se/internal/pages/review`. Four parts: `Document` (mark a page as a document), `Intake` (take a comment model), `Store` (comments as notes), `Feed` (notes back into the next build). | The card's `where` folder. Each part is small and pure but the store's file writes, which go through the hub. | One `export.go` (the first version): the export is PG1.2's now. |
| R2 | `review.Document(p data.Page, opts) data.Page` marks a page as a document for PG1.2's page list: `Document` true, the frame layout `paged`, the Comments bar shipped, and the snapshot rule of R8. PG1.4's `ItemPage.Document` goes through it. | DEC-U55: a document opens in the document view and has the sidebar. One place sets it, so every document behaves the same. | A flag that each page package sets by hand: the three settings would drift. |
| R3 | The view switch is obs-html's "Show as pages". PG3.1 adds nothing to it. The real suite comments once in each view. | DEC-U55: "the reader can switch to the other view and still comment". obs-html already does it. | An SE view switch: a second one. Lock the paged view: against the person's note. |
| R4 | One intake for every source: `Intake.Take(doc, model)`. `model` is obs's core comment format, as in the island and in an overlay file. The served page, a returned snapshot (PG3.3) and a Load all end here. | Only the mechanism is generic: one format, one path. obs owns the format, so SE does not invent one. | A format of SE's own: a mapping to keep in step with obs. An intake per source: three merges. |
| R5 | The intake checks the model against obs's schema (`comments.schema.json`, read from the obs install). A model the schema refuses is refused with cause, expectation and remedy, and nothing is written. | Q5. A page is untrusted input. | Trust the page. |
| R6 | Merge by id, as obs does. A new id is stored; a known id with the same payload is nothing; a known id with another payload is a change only for the same author (a state entry or an edit of the author's own comment), else it is refused. | obs's own union rule (overlay files). A repost of the whole model is then harmless. | Append only: a resolve would be lost. Last write wins: one reader could overwrite another. |
| R7 | One note per entry, `review/<document>/<entry id>.md`. Front matter: `id`, `kind` (comment, decision, state), `document`, `item`, `author`, `created`, and the entry's other core fields as they are (`target`, `inReplyTo`, `state`, `batch`). The body is the comment's text. A round trip note to entry gives the same entry. | The person: "stored as notes". A note is what agents and the person read. The review folder is DEC-U55's place, out of Git (PG1.2 D16). | The overlay JSON as the store: right for obs, hard to read for a person. One note per thread: replies and states would rewrite a note. Notes in Git: DEC-U55 says out. |
| R8 | `item` comes from the comment's target chapter: the page gives a map from note slug to item ID. A comment on an item's note in any PG1.4 mode gets that item's ID. A target outside every item note gets no `item`; it is a comment on the document. | PG1.4's seam (V17): a comment lands on the item's own note. | Ask PG1.4 for a lookup call: the page already holds the map. |
| R9 | After each stored change, the hub is told: one `review/comment` message per new or changed entry, with `document`, `item`, `id`, `kind`, `author`, `path` of the note and the text. Whether an agent acts on it is the document's later behaviour; PG3.1 only tells. | The person: "if there is an agent connected to it, the agent can be informed". A hub message reaches any connected agent and no one else must poll. | Write to the person's private notes store (`notes/add`): its text is private and the agent sees only a count. Poll the folder from the agent: slow and per agent. |
| R10 | The next build of a served document gets the stored notes back as overlay files, one per author, through `Feed(doc) []frame.File` into the vault. obs then puts them in the island, so the served page and every reader see them. | A comment sent at once must not vanish at the next `rebuilt` event. obs already merges overlay files. | Keep comments only in the browser until Save: they would be lost on reload. |
| R11 | Served transport, page to SE: O8 in obs-html (below). In a page served with the `obs-answers` token, the Comments bar posts the reader's entries after each change to its own address. `obs-html serve` writes them to `comments.<principal>.json` beside the artifact. Pages watches that file through the files door, on ticks of the clock port, and passes it to the intake. | DEC-U55: "a comment goes to the server at once". PG1.2 serves vault pages with `obs-html serve --live`, so the post lands there. A file keeps obs-html free of SE. | An SE script in the page: against PG1.1 F1 (no SE script). A server of SE's own for vault pages: PG1.2 chose obs-html's. NATS from the browser: PG1.3 S2 rejected it. |
| R12 | Not sent is safe. If the post fails, the bar keeps the comment, marks the copy changed, and Save keeps it in a file (PG1.3's fallback). PG3.1 adds nothing in the page. | PG1.3: server first, save as the fallback. | |
| R13 | The snapshot rule of a document: `HoldsAll` of PG1.2 for the content. Comments: the option `Comments` is `None` by default, or `Open` (open comments only) or `All`. With `Open` or `All`, `Feed` puts the stored notes into the snapshot's vault. | Per-document behaviour is decided later; the safe default sends no internal comment out. | `All` by default: a copy for a supplier could carry internal remarks. |
| R14 | A snapshot keeps the Comments bar and Save on, and has no token (PG1.2 D15). So comments added to it are saved in the file, and the file goes back. Reading it back is PG3.3, through `Intake.Take`. | DEC-U55: "stored in it on save, sent back with the comments". The card split: PG3.3 is "comments brought back". | Read returned files here: PG3.3's card. |
| R15 | Phones: the real suite opens the Comments bar docked at the bottom at 412 px, in both views. No sideways scroll, text at least 14 px, the reading part keeps at least a third of the height, a comment can be added and sent. A failure is an obs-html finding. | DEC-U45 and DEC-U55. obs-html draws the bar; SE checks it. | A side dock on a phone: the text column would be too narrow. |

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Comment, served | the reader | the page's Comments bar (obs-html), HTTP `POST` to the page's own address with `obs-answers` (O8) | `{"comments": {version, files, names: [reader], comments, decisions, states}}`, obs's core format | `{written: "comments.<principal>.json"}`, or an error naming the field; the bar shows "Sent" or "Not sent" |
| Served file to SE | Pages, through the hub | files door: read of `comments.<principal>.json` beside the served artifact in the state folder, on clock ticks | the file's bytes when its size or time changed | passed to `Intake.Take` |
| Intake | Pages; PG3.3 for returned files | Go: `review.Intake.Take(doc Doc, model []byte) (Result, error)` | `Doc{Name string; Items map[string]string}` (slug to item ID); the model | `Result{Added, Changed, Same int; Notes []string}`; a Q5 refusal (`*io.Refused`) for a model the schema refuses or a change to another author's entry |
| Store | the intake | the hub's declared output, files door | one note per entry, `review/<document>/<id>.md` | written |
| Tell | the intake, through the hub | NATS `review/comment`, out-port `review` of `pages` (a contract change, see Open) | `ReviewComment{document, item?, id, kind, author, path, text?, state?}` | none (an event) |
| Feed | Pages, at each build of a document; PG1.2's snapshot with R13 | Go: `review.Feed(doc string, keep Comments) ([]frame.File, error)` | the document's name and what to keep | overlay files `<manifest stem>.comments.<principal>.json` for the vault |
| Document | a page package (PG1.4, later documents) | Go: `review.Document(p data.Page, o Options) data.Page`; `Options{Comments Comments}`, `Comments` is `None`, `Open` or `All` | a page | the page with `Document` true, layout `paged`, the comments feature on, and the snapshot rule |
| Make a review copy | the person, the agent | PG1.2's `se snapshot <document>` and `pages/snapshot` | as PG1.2 | as PG1.2: `review/<page>-<ID>.html` |
| Returned copy | PG3.3 | `obs-html --extract-comments`, then `Intake.Take` | the returned file | as Intake |

The Pages in-ports of the contract (`items/changed` and the others) are not called by PG3.1. I skip those rows.

## Tests

Normal suite, in memory (`se/internal/pages/review/review_test.go`; files, hub and clock fakes; fixtures in
`testdata/` in obs's core format):

- R-1 `TestDocumentOpensPaged`: `Document` sets `Document` true, the layout `paged`, the comments feature and the
  rule with `Comments` `None`.
- R-2 `TestCommentBecomesNote`: a model with one comment gives one note `review/<doc>/<id>.md` with its fields and
  its text as the body.
- R-3 `TestNoteRoundTrip`: comments, replies, decisions, states and a batch go to notes and back to equal entries.
- R-4 `TestRepostIsHarmless`: the same model twice stores nothing the second time and tells nothing.
- R-5 `TestOwnChangeStoredOtherRefused`: a resolve by the author is a change; another author's change to it is
  refused with cause, expectation and remedy, and nothing is written.
- R-6 `TestBadModelRefused`: a wrong version, no `names`, or no JSON is refused, nothing written.
- R-7 `TestCommentLandsOnItem` (PG1.4 seam): a target in an item note's chapter gets the item's ID; a target in the
  document's own text gets none.
- R-8 `TestHubIsToldOncePerChange`: one `review/comment` message per added or changed entry, with `path` and `item`.
- R-9 `TestFeedGivesOverlayFiles`: stored notes give one overlay file per author with obs's name pattern; the files
  pass obs's schema.
- R-10 `TestSnapshotHoldsNoCommentsByDefault`: with `None`, the snapshot vault has no overlay file; with `Open`,
  only open comments; with `All`, all.
- R-11 `TestServedFileWatchedOnTicks`: a changed `comments.<principal>.json` reaches the intake on the next fake
  tick; an unchanged file does not.

Real suite (`SE_REAL=1`, `se/internal/pages/review/real_test.go`, headless Chromium as PG1.1's T12, obs and obs-html
from their provisional branches):

- R-R1 `TestCopyOpensWithNetworkOff` (the card): a document snapshot opens from `review/` with every request outside
  the file refused, and its Comments bar opens.
- R-R2 `TestSnapshotCommentSaved`: at 412 px, a comment added to a snapshot and saved (an injected file handle, as
  SP5) is in the file when it is opened again; `--extract-comments` gives it, and `Intake.Take` stores it.
- R-R3 `TestServedCommentArrives` (needs O8): at 412 px in a served document, a comment added in the bar becomes a
  note and one `review/comment` message, with no Save.
- R-R4 `TestCommentInBothViews`: with "Show as pages" on and off, a comment can be added; both reach the intake.
- R-R5 `TestSidebarAt412`: the bar docked at the bottom, both views: no sideways scroll, text at least 14 px, the
  reading part keeps at least a third of the height.
- R-R6 `TestStoredCommentShownAfterRebuild`: after a vault change and `rebuilt`, the served page still shows the
  comment of R-R3.

The page test kit (PG1.5) is not accepted yet, so these tests do not use its code.

## Open

- **O8, an obs-html change (for the obs-html maintainers, not this session):** in a page served with the
  `obs-answers` token, the Comments bar posts the reader's entries after each change; `obs-html serve` writes them
  atomically to `comments.<principal>.json` beside the artifact and answers `{written}`; the bar says "Sent" or
  "Not sent". Without O8 the served path (R11, R-R3) cannot work end to end.
- **Contract change for `review/comment`:** chapter 6 has no such message. It needs in `contracts.cue` a type
  `#ReviewComment` (the fields of the Tell row) and a value or event `review/comment`; in `ports.yaml` an out-port
  `review` on `pages` and an in-port on `agent`; in `wiring.yaml` the wire. Until it merges, Tell is a Go interface
  with a fake in tests. The integrator decides, as for PG1.2's `pages/snapshot`.
- **Depends on PG1.2** (`data.Page`, `data.Snapshot`, `HoldsAll`, the `review/` path and `Exclude`). If PG1.2's
  shapes change at its bless, R2 and R13 follow them.
- **For PG3.2 and PG3.3:** PG3.2 ("comments in the file") is mostly R14 and R-R2 now; it may shrink to obs-html
  findings. PG3.3 calls `Intake.Take` with each returned file; places come from obs's block ids.
