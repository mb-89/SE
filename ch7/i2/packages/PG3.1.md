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

Outcome: the person or a colleague marks a spot on any SE page or its snapshot, on a phone or a desktop, writes a
comment, and the comment reaches SE: at once when SE serves the page, or inside the snapshot file that goes back.

## For the person

Open the sketch at phone width: https://claude.ai/artifact/XQkhahc7SfbD6KyDz3gaDp (the same file is
[`PG3.1/review.html`](PG3.1/review.html)). It shows an app page, not a document. It is drawn by hand; obs-html
draws the real pages, menu and Comments bar.

1. **Answer to your note:** I had fixed on documents; that is gone. PG3.1 is now the review mechanism for any page.
   A review copy is a snapshot of whatever you review, and it looks as the page looked when you sent it: an app page
   stays an app page. The document view is only a view setting in the menu, for any page. Nothing makes a review
   copy look like a document. And comments need no review copy: any page takes comments, served or as a snapshot.
   A review copy is only a snapshot that carries comments. Colleagues who use a page every day comment on it
   directly.
2. **One menu on every page:** view setting, comments, snapshot. The view setting and the comments are obs-html's
   menu and Comments bar, on every page SE's page system makes. The Snapshot entry is a small obs-html change that
   PG1.2 already names; until it exists, a snapshot is made with `se snapshot <page>` or by the agent. The cockpit
   gets the same menu once it moves onto the page system (CP1, later).
3. **Comment on any spot:** the reader selects text, or picks a row, table cell or figure, and writes. On a served
   page the comment goes to SE at once, is stored as one note per comment, and the hub tells a connected agent. If
   SE is gone, the page says "Not sent" and Save keeps the comments (PG1.3).
4. **On a snapshot:** a colleague with only a browser marks a spot, writes, saves, and sends the file back. Example:
   a cockpit snapshot where a button does not work. Reading a returned file into the same notes is PG3.3; it uses
   the intake PG3.1 builds.
5. **A choice I made for you:** a snapshot does not carry the comments stored so far, unless that page says so. So
   internal comments do not leave with a copy by mistake. Rejected: comments in by default.
6. **Risk taken:** obs-html's Comments bar cannot send a comment to a server today; it only saves and loads files.
   The served path needs a small obs-html change (O8, below). I build and test SE's side against obs's own comment
   format. If O8 is not in obs-html when I build, the one real test of the served path stays red and I report it.

## Bottom line

PG3.1 is SE's review mechanism, the same for every page. It makes sure every page has the comments on and keeps its
own layout. It takes comments from a served page, stores each as a note in `review/<page>/`, and tells the hub. It
feeds the stored comments into the next build, so the served page still shows them. A review copy is PG1.2's
snapshot of the page, in the view the reader had. PG3.1 writes no page script, no style and no second snapshot
mechanism.

## Changes after send-back

First send-back (DEC-U54, DEC-U55): the own export and its `review/export` request went; a review copy became a
snapshot through PG1.2; the served path, the notes and the phone checks came in.

Second send-back (DEC-U56):

- **Removed:** `review.Document` and every rule that sets the paged layout (old R2). A page keeps its own layout;
  the snapshot keeps the view the reader had.
- **Widened:** comments, the intake, the notes and the tell work for any page, not only documents. Notes go to
  `review/<page>/`.
- **Comments need no review copy** (the last line of DEC-U56): the served path is the main way; a snapshot is one
  more place to comment, not a precondition.
- **New:** R2 (comments on every page of the page system), R3 (the snapshot keeps the reader's view), the cockpit
  as a later user, an app page in the sketch and in the real tests.

## What obs-html already has

Read on obs-html's provisional branch (`claude/se-ui-provisional`) and obs's spec.

- **Comments bar** (`bars/comments.py`, `bars/comments.js`): a dock bar on every artifact, in every layout. Reviewer
  name, Save (download the HTML), Load (merge returned copies by id), Copy comments. Comments on selected text, on a
  table row or its subject column, on a figure, with replies, resolve, accept and reject. Opening it turns on the
  review gutter.
- **The island** `script#obs-comments`: the comments and decisions in obs's core format (version, files, names,
  comments, decisions, states). Save writes it into the file.
- **Extract**: `obs-html --extract-comments COPY` gives one file per author in the core format.
- **Overlay files** (obs input model, "Comments and reviews"): a principal's comments live in
  `<manifest stem>.comments.<principal>.json` next to the manifest. obs puts their union, by id, into the island.
- **View setting**: "Show as pages" in Settings + exports, on every layout. On an app page it shows the document view
  of the same content; off, the app comes back. A saved copy opens with its declared layout; the session toggle is
  not saved.
- **Served answers** (`obs-html serve`, `sendAnswers`): a served page posts bless verdicts and field edits to its own
  address with the `obs-answers` token. Review comments are not in that payload. O8 closes this gap.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | Package `se/internal/pages/review`. Four parts: `Reviewable` (comments on a page, its snapshot view), `Intake` (take a comment model), `Store` (comments as notes), `Feed` (notes back into the next build). | The card's `where` folder. Each part is small; only the store writes, through the hub. | A per-kind review package (documents, app pages): DEC-U56, one system. |
| R2 | Every page in PG1.2's page list gets `review.Reviewable(p)`: the comments feature on, the menu as obs-html has it, the slug-to-item map for R8, and the snapshot comment option of R13. It does not change the page's layout. A page package cannot turn comments off. | DEC-U56: every page has the same menu. One place sets it. | An opt-in per page: some pages would lack comments. Forcing the paged layout (the last version): against DEC-U56. |
| R3 | A review copy is PG1.2's `pages/snapshot` of the page. It opens in the view the reader had: the page's own layout, or the document view when the reader had "Show as pages" on. The view comes in as the snapshot choice `view` (`page` or `document`, default `page`). | DEC-U56: the copy looks as the page looked when sent. obs-html does not save the session toggle, so the snapshot must set it. | Always the document view (the last version). Always the page's layout: a reader in the document view would get another look. |
| R4 | The view setting is obs-html's "Show as pages". PG3.1 adds nothing to it. The real suite comments once in each view. | DEC-U56: the document view is only a setting. obs-html has it on every layout. | An SE view switch: a second one. |
| R5 | One intake for every source: `Intake.Take(page, model)`. `model` is obs's core comment format, as in the island and in an overlay file. The served page, a returned snapshot (PG3.3) and a Load all end here. | Only the mechanism is generic: one format, one path. obs owns the format. | A format of SE's own: a mapping to keep in step. An intake per source: three merges. |
| R6 | The intake checks the model against obs's schema (`comments.schema.json`, from the obs install). A model the schema refuses is refused with cause, expectation and remedy; nothing is written. | Q5. A page is untrusted input. | Trust the page. |
| R7 | Merge by id, as obs does. A new id is stored; a known id with the same payload is nothing; a known id with another payload is a change only by the same author (a state entry or an edit of the author's own comment), else it is refused. | obs's own union rule. A repost of the whole model is then harmless. | Append only: a resolve would be lost. Last write wins: one reader could overwrite another. |
| R8 | One note per entry, `review/<page>/<entry id>.md`. Front matter: `id`, `kind` (comment, decision, state), `page`, `item`, `author`, `created`, and the entry's other core fields as they are (`target`, `inReplyTo`, `state`, `batch`). The body is the comment's text. A round trip note to entry gives the same entry. | The person: "stored as notes". A note is what agents and the person read. The review folder is DEC-U55's place, out of Git (PG1.2 D16). | The overlay JSON as the store: hard to read for a person. One note per thread: replies would rewrite a note. Notes in Git: DEC-U55 says out. |
| R9 | `item` comes from the comment's target: the page gives a map from note slug to item ID. A comment on an item's note in any PG1.4 mode, or on a table row of an item, gets that item's ID. Any other spot gets no `item`; it is a comment on the page. | PG1.4's seam (V17): a comment lands on the item's own note. A cockpit row is an item too. | A lookup call to PG1.4: the page already holds the map. |
| R10 | After each stored change, the hub is told: one `review/comment` message per new or changed entry, with `page`, `item`, `id`, `kind`, `author`, `path` of the note and the text. Whether an agent acts on it is the page's later behaviour; PG3.1 only tells. | The person: "if there is an agent connected to it, the agent can be informed". | The private notes store (`notes/add`): its text is private and the agent sees only a count. The agent polls the folder: slow and per agent. |
| R11 | The next build of a served page gets the stored notes back as overlay files, one per author, through `Feed(page)` into the vault. obs then puts them in the island. | A comment sent at once must not vanish at the next `rebuilt` event. obs already merges overlay files. | Keep comments only in the browser until Save: lost on reload. |
| R12 | Served transport: O8 in obs-html (below). On a page served with the `obs-answers` token, the Comments bar posts the reader's entries after each change to its own address; `obs-html serve` writes them to `comments.<principal>.json` beside the artifact. Pages reads that file through the files door on ticks of the clock port and passes it to the intake. | DEC-U55: "a comment goes to the server at once". PG1.2 serves vault pages with `obs-html serve --live`, so the post lands there. A file keeps obs-html free of SE. | An SE script in the page: against PG1.1 F1. An SE server for vault pages: PG1.2 chose obs-html's. NATS from the browser: PG1.3 S2 rejected it. |
| R13 | What a snapshot carries of the stored comments is a page option: `Comments` is `None` (default), `Open` (open comments only) or `All`. With `Open` or `All`, `Feed` puts the notes into the snapshot's vault. | DEC-U54: each page decides what its snapshot holds. The safe default sends no internal comment out. | `All` by default: a copy for a supplier could carry internal remarks. |
| R14 | A snapshot keeps the Comments bar and Save on, and has no token (PG1.2 D15). Comments added to it are saved in the file, and the file goes back. Reading it back is PG3.3, through `Intake.Take`. | DEC-U55 and DEC-U56: mark, write, save, send back. The card split: PG3.3 is "comments brought back". | Read returned files here: PG3.3's card. |
| R15 | Phones: the real suite opens the Comments bar docked at the bottom at 412 px, on an app page and on a document, each in both views. No sideways scroll, text at least 14 px, the page keeps at least a third of the height, a comment can be added on a row and on text. A failure is an obs-html finding. | DEC-U45 and DEC-U55. obs-html draws the bar; SE checks it. | A side dock on a phone: the page would be too narrow. |
| R16 | The cockpit is not on the page system yet (CP1 is one finished file, PG1.2 D8). PG3.1 does not change it. Once the cockpit is built on the page system, R2 gives it the same menu and comments with no work in PG3.1, so colleagues who use it every day comment on it directly. | DEC-U56: "the cockpit too, once it is built on that system". | Add a comment bar to CP1's file now: a second comment system. |

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Comment, served | the reader | the page's Comments bar (obs-html), HTTP `POST` to the page's own address with `obs-answers` (O8) | `{"comments": {version, files, names: [reader], comments, decisions, states}}`, obs's core format | `{written: "comments.<principal>.json"}`, or an error naming the field; the bar shows "Sent" or "Not sent" |
| Served file to SE | Pages, through the hub | files door: read of `comments.<principal>.json` beside the served artifact in the state folder, on clock ticks | the file's bytes when its size or time changed | passed to `Intake.Take` |
| Intake | Pages; PG3.3 for returned files | Go: `review.Intake.Take(p Page, model []byte) (Result, error)` | `Page{Name string; Items map[string]string}` (slug to item ID); the model | `Result{Added, Changed, Same int; Notes []string}`; a Q5 refusal (`*io.Refused`) for a model the schema refuses or a change to another author's entry |
| Store | the intake | the hub's declared output, files door | one note per entry, `review/<page>/<id>.md` | written |
| Tell | the intake, through the hub | NATS `review/comment`, out-port `review` of `pages` (a contract change, see Open) | `ReviewComment{page, item?, id, kind, author, path, text?, state?}` | none (an event) |
| Feed | Pages at each build of a page; PG1.2's snapshot with R13 | Go: `review.Feed(page string, keep Comments) ([]frame.File, error)` | the page's name and what to keep | overlay files `<manifest stem>.comments.<principal>.json` for the vault |
| Reviewable | PG1.2's page list, for every registered page | Go: `review.Reviewable(p data.Page, o Options) data.Page`; `Options{Comments Comments; Items map[string]string}` | a page | the page with the comments feature on, its layout unchanged, the `view` choice and the comment option in its snapshot rule |
| Make a review copy | the person, the agent; later the menu's Snapshot entry | PG1.2's `se snapshot <page> [--choice view=document]` and `pages/snapshot` | as PG1.2, with the choice `view` | as PG1.2: `review/<page>-<ID>.html` |
| Returned copy | PG3.3 | `obs-html --extract-comments`, then `Intake.Take` | the returned file | as Intake |

The Pages in-ports of the contract (`items/changed` and the others) are not called by PG3.1. I skip those rows.

## Tests

Normal suite, in memory (`se/internal/pages/review/review_test.go`; files, hub and clock fakes; fixtures in
`testdata/` in obs's core format):

- R-1 `TestEveryPageIsReviewable`: an app page and a document page both get the comments feature; neither's layout
  changes; the snapshot rule carries `view` and `Comments` `None`.
- R-2 `TestSnapshotKeepsReadersView`: `view=page` keeps the page's layout; `view=document` sets the paged layout;
  an unknown value is refused with cause, expectation and remedy.
- R-3 `TestCommentBecomesNote`: a model with one comment gives one note `review/<page>/<id>.md` with its fields
  and its text as the body.
- R-4 `TestNoteRoundTrip`: comments, replies, decisions, states, a row comment and a batch go to notes and back to
  equal entries.
- R-5 `TestRepostIsHarmless`: the same model twice stores nothing the second time and tells nothing.
- R-6 `TestOwnChangeStoredOtherRefused`: a resolve by the author is a change; another author's change to it is
  refused, and nothing is written.
- R-7 `TestBadModelRefused`: a wrong version, no `names`, or no JSON is refused, nothing written.
- R-8 `TestCommentLandsOnItem` (PG1.4 seam): a target in an item note, or on an item's table row, gets the item's
  ID; a target elsewhere gets none.
- R-9 `TestHubIsToldOncePerChange`: one `review/comment` message per added or changed entry, with `path` and `item`.
- R-10 `TestFeedGivesOverlayFiles`: stored notes give one overlay file per author with obs's name pattern; the files
  pass obs's schema.
- R-11 `TestSnapshotCarriesNoCommentsByDefault`: with `None`, the snapshot vault has no overlay file; with `Open`,
  only open comments; with `All`, all.
- R-12 `TestServedFileReadOnTicks`: a changed `comments.<principal>.json` reaches the intake on the next fake tick;
  an unchanged file does not.

Real suite (`SE_REAL=1`, `se/internal/pages/review/real_test.go`, headless Chromium as PG1.1's T12, obs and obs-html
from their provisional branches; one app page with a table and one document page as fixtures):

- R-R1 `TestCopyOpensWithNetworkOff` (the card): the snapshot of each page opens from `review/` with every request
  outside the file refused, and its Comments bar opens.
- R-R2 `TestSnapshotLooksLikeThePage`: the app page's snapshot opens with its tabs (app layout); with `view=document`
  it opens paged.
- R-R3 `TestSnapshotCommentSaved`: at 412 px, a comment on a row of the app page's snapshot, saved (an injected file
  handle, as SP5), is in the file when it is opened again; `--extract-comments` gives it, and `Intake.Take` stores
  it with the row's item.
- R-R4 `TestServedCommentArrives` (needs O8): at 412 px on the served app page, a comment becomes a note and one
  `review/comment` message, with no Save.
- R-R5 `TestCommentInBothViews`: on each page, with "Show as pages" on and off, a comment can be added; all reach
  the intake.
- R-R6 `TestCommentsBarAt412`: the bar docked at the bottom, each page, both views: no sideways scroll, text at least
  14 px, the page keeps at least a third of the height.
- R-R7 `TestStoredCommentShownAfterRebuild`: after a vault change and `rebuilt`, the served page still shows the
  comment of R-R4.

The page test kit (PG1.5) is not accepted yet, so these tests do not use its code.

## Open

- **O8, an obs-html change (for the obs-html maintainers, not this session):** on a page served with the
  `obs-answers` token, the Comments bar posts the reader's entries after each change; `obs-html serve` writes them
  atomically to `comments.<principal>.json` beside the artifact and answers `{written}`; the bar says "Sent" or
  "Not sent". Without O8 the served path (R12, R-R4) cannot work end to end.
- **The menu's Snapshot entry** is PG1.2's finding (D17) for obs-html. It should pass the reader's view as `view`
  (R3).
- **Contract change for `review/comment`:** chapter 6 has no such message. It needs in `contracts.cue` a type
  `#ReviewComment` (the fields of the Tell row) and a value or event `review/comment`; in `ports.yaml` an out-port
  `review` on `pages` and an in-port on `agent`; in `wiring.yaml` the wire. Until it merges, Tell is a Go interface
  with a fake in tests. The integrator decides, as for PG1.2's `pages/snapshot`.
- **For PG1.2:** its page list calls `review.Reviewable` for every page, and its snapshot takes the choice `view`.
  If PG1.2's shapes change at its bless, R2, R3 and R13 follow them.
- **For PG3.2, PG3.3 and CP1:** PG3.2 ("comments in the file") is mostly R14 and R-R3 now; it may shrink to obs-html
  findings. PG3.3 calls `Intake.Take` with each returned file. CP1, once on the page system, gets the menu through
  R2.
