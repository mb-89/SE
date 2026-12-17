---
id: PG1.3
title: Save in place
group: PG1
serves: [DEC-2b, IF5.b]
in: [PG1.1, SP5]
where: [se/internal/pages/save/]
---
# PG1.3 Save in place

**Bottom line.** A page sends its answers to SE when SE served it. Save in place, or a download, is the
fallback when the page has no server. This package builds the decision and the fallback. The server path is
PG1.2's; reading returned files back into SE is a later step.

For the person:

- **Connected:** SE served the page, so its address carries a token. Send gives your answers to SE at once. No file
  is saved.
- **Not connected:** you opened the page as a file, or SE found no page server within 1 second. Send then says
  "Not sent" and shows your answers as text. Save keeps them in the file.
- **Save:** Chrome and Edge open the save dialog; you pick the page's own file to save over it. Firefox and Safari
  download a copy. The dialog shows each time; a browser cannot write a file page without asking.
- **Risk taken:** the dialog suggests the name "<title>-reviewed.html", not the page's own name. To save in place,
  you must pick the original file yourself. A fix is an obs-html change (Open).
- **You do once, on a device:** save a page in Chrome or Edge over its own file. Without this, the dialog path is
  proven only through an injected file handle in a headless browser (SP5).
- **Later, not here:** SE reads a saved or downloaded file back into its items (PG2.2 and a later step).

## Changes at bless

The person blessed the design input with this change: "save in place as a fallback when we are connected to no
server. the processing of the returned files is ok if we do it later."

- **Server first.** The page sends its answers to SE when it has a server. Save in place and the download are
  only the fallback. New: "How the page decides it is connected" and "What the person sees".
- **Server path not built here.** It belongs to PG1.2 ("Server first, own data second", `pages/open`). PG1.3 builds
  the decision point and the fallback, and keeps a hook (`save.Server`) for PG1.2.
- **Returned files later.** The port of SP5's island reader (old S2, S3, tests S-1 to S-4) is out. Reading a
  returned file into SE is a later step (PG2.2 for forms). The browser tests reopen the saved copy in the browser
  instead.
- **Corrected after a run of obs-html:** the dialog suggests "<title>-reviewed.html", not the page's own name. A
  saved copy keeps its data gzip-compressed, so the edit is not plain text in the file.

## How the page decides it is connected

Two places decide, with one rule. The page asks nothing over the network to decide.

1. **SE, when it gives the link** (this package, `save.Open`). SE asks the page server hook, `Server.Serve`, for
   the page's served address. It waits at most 1 second (`save.Wait`), the same as the hub's connect timeout. No
   hook, an error, the timeout, or an address the page would not send from: SE gives the file link. This is the
   fallback.
2. **The page, when it opens** (obs-html, no SE script, PG1.1 F1). Its answers canary reads its own address. The
   address is `http:` or `https:` and has a non-empty `obs-answers` parameter: Send posts the answers to that
   same address. Otherwise Send shows them as text, and Save is the way to keep them.

`save.Decide(link)` is the page's rule in Go. A real-browser test checks that Go and obs-html agree on the same
addresses.

The page sets no timeout of its own on the post. On `127.0.0.1` with SE stopped, the post fails at once. Then the
page says "not sent" and keeps the answers, and Save is the fallback.

The menu's live status comes from a second token, `obs-live`. It reads "Live" while the event stream of PG1.2's
server is open, "Reconnecting" while the browser retries, and "Standalone" with no server.

## What the person sees

Connected (SE served the page):

- Send posts `{"edits": [{"note", "field", "value"}]}` (and bless verdicts) to SE. The notice says "1 edit sent".
- If SE stopped since: "Not sent … Your edits are kept in the page; send again." Save still works.

Not connected (a file page, or no server in 1 second):

- The menu reads "Standalone".
- Send: "Not sent: Sending is not available here, so 1 edit was not sent. Your edits are kept in the page; send
  again." A second notice shows the answers as text with "Copy answers".
- "This HTML has changed … Download changed HTML" reminds you to save.
- Save in Chrome and Edge: the save dialog. After the write: "HTML saved."
- Save in Firefox and Safari: a download. "Download started. The browser cannot confirm it was saved; unsaved
  changes remain."
- Field edits and comments are in the saved file. Bless verdicts are not; they go only by Send or the copied text
  (obs-html keeps their drafts in the browser session).

All of it fits a 412 px screen (DEC-U45); the real suite checks the width.

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Save | person | page button (obs-html `saveReviewedCopy`) | none | the file: page with its island |
| Send, connected | page | HTTP `POST` to the page's own address with `obs-answers` (PG1.2's server) | obs answers JSON: `verdicts`, `edits [{note, field, value}]` | `{written}` |
| Send, not connected | page | none: text in a notice | the same JSON | none |
| Live status | page | `GET /obs-events?obs-live=T`, server-sent events (PG1.2) | none | events `rows`, `rebuilt` |
| Open a page | SE module (PG1.2's `pages/open` responder) | Go call `save.Open(ctx, file, server)` | absolute file path, the hook | `Decision{Path, Link, Reason}` |
| Server hook | `save.Open` | Go interface `save.Server`, built by PG1.2 | `Serve(ctx, file)` | the served address, or an error |
| Page rule | any Go code | Go call `save.Decide(link)` | a link | `Send` or `Fallback` |
| Returned file | person or agent | the file | the saved page | later step (PG2.2), not built |

`Decision`: `Path` is `send` or `save`; `Link` is the address to open (served, or a `file://` URL); `Reason` says
why the fallback was taken, empty for `send`.

Per DEC-U44 and DEC-U46, NATS is the hub's door for pages. PG1.2's page server receives the page's HTTP post and
turns it into a hub request. The browser never talks NATS.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| S1 | The page side is obs-html as it is: Send, the answers canary, `saveReviewedCopy` (picker first, then download). SE writes no script. | PG1.1 F1; SP5 keeps handle first, download second. | An SE save script: a second save path. |
| S2 | Connected means a served address with an `obs-answers` token. SE decides when it gives the link; the page decides from its address. | No probe and no wait in the page. A file page that probes `127.0.0.1` may trigger Chrome's Local Network Access prompt (SP5). | A probe with a timeout in the page: page script (F1). NATS over WebSocket from the page: a second protocol. |
| S3 | `save.Open` asks the hook with a 1 s limit; any failure gives the file link and a reason. | The hub's connect timeout is 1 s; a local server answers in milliseconds. | No limit: a hung server would block `pages/open`. |
| S4 | `save.Open` checks the hook's address with `save.Decide`. An address the page would not send from falls back. | SE must not claim "connected" for a page that would only show text. | Trust the hook. |
| S5 | The server path is PG1.2's. PG1.3 gives the hook only. | The cards: PG1.2 is "server first" and names `pages/open`. | Build the server here: PG1.2's card. |
| S6 | Reading a returned file is a later step. | The person, at the bless. | Port SP5's reader now. |
| S7 | Real suite: Chromium through the container's Playwright, driven from Go. The page test kit (PG1.5) is not in this base. | The card's test needs a browser. | Wait for PG1.5. |

## Tests

`se/internal/pages/save/open_test.go` (in memory):

- S-1 `TestNoServerFallsBackToSave`: no hook gives `save` and the file link.
- S-2 `TestServedPageSends`: the hook's served address gives `send` and that address.
- S-3 `TestServerErrorFallsBack`: an error from the hook gives `save` with the error as reason.
- S-4 `TestServerAskHasALimit`: the hook gets a context with a deadline; a deadline error falls back.
- S-5 `TestAddressWithoutTokenFallsBack`: the hook gives an address with no `obs-answers`.
- S-6 `TestDecideIsThePagesRule`: file, http, https, empty token, `obs-live` only, other schemes.
- S-7 `TestRelativeFileIsRefused`: `Open` needs an absolute path.

`se/internal/pages/save/real_test.go` (`SE_REAL=1`, obs-html and Chromium):

- S-8 `TestRealRuleMatchesThePage`: on a page SE built, obs-html's choice equals `Decide` for five addresses.
- S-9 `TestRealDownloadedWhereNoPicker` (the card, "downloaded elsewhere"): a file page with no picker; Send
  says not sent; Save downloads; the reopened copy shows the edit; no sideways scroll at 412 px.
- S-10 `TestRealSavedThroughHandle` (the card, "saved in place"): a served page with an injected handle; the
  written file, reopened, shows the edit.
- S-11 `TestRealSendReachesTheServer`: a served page posts the edit to its own address.
- S-12 `TestRealSendFailsOverToSave`: the server drops the post; the page says "Not sent", and Save keeps the
  edit. Added during the build.
- Device: the person's run (above).

## Red

Against a stub of `Open` and `Decide` ("not built"):

- S-1 to S-5: `open_test.go:39: Open: not built` (the same line at 52, 63, 75 and 86).
- S-6: `open_test.go:113: Decide("http://127.0.0.1:4711/WP-12.html?obs-answers=t") = ""; want "send"`, and one
  line for each of the ten links.
- S-7 passed against the stub, because the stub refuses every path. It is not red for its own reason; S-1 guards
  it, because an `Open` that refuses all fails there.
- S-8 to S-11 (`SE_REAL=1`): `real_test.go:127: not built` (the same at 148, 170 and 187).
- S-12 was written after the build and was not seen red.

## Output

**Bottom line.** Built as designed. `save.Open` gives a page's link and its path: send to SE's page server, or
save in the file. All 12 tests are green, with the real suite in Chromium on a page the frame built.

For the person:

- With a page server, Send reaches it: the server got `{"edits": [{"note": "item.md", "field": "answer", ...}]}`
  and the page said "1 edit sent."
- With no server, Send said "Sending is not available here … kept in the page", and Save downloaded a copy. The
  copy, reopened, showed the edit.
- With a served page and a file handle, Save wrote the file in place ("HTML saved."); the file, reopened, showed
  the edit.
- When the server dropped the post, the page said "Not sent", and Save still kept the edit.
- The page was 412 px wide at 412 px in every case: no sideways scroll.

### What was built, and where

- `se/internal/pages/save/open.go`: `Path` (`send`, `save`), `Decision`, `Server` (PG1.2's hook), `Wait` (1 s),
  `Decide(link)` and `Open(ctx, file, server)`.
- `se/internal/pages/save/open_test.go`: S-1 to S-7, in memory, with a fake hook.
- `se/internal/pages/save/real_test.go` and `testdata/drive.cjs`: S-8 to S-12. The Go test builds the page with
  the real frame, serves it with a stand-in for PG1.2's server, and drives Chromium through Playwright.

### Differences from the design input

- S-12 is new: it proves the "server stopped" case that the design input only stated.
- The real suite uses its own small Playwright script, because PG1.5's page test kit is not in this base.

### Findings for later packages

- **PG1.2.** Implement `save.Server`. Serve the page with `obs-answers` and `obs-live` in its address. Take the
  `POST` on the page's own address (path and query as served) and answer `{"written": ...}`. Turn it into a hub
  request through NATS. Call `save.Open` in the `pages/open` responder.
- **PG2.2 and the later reader.** A saved copy keeps its data in `[data-artifact-data]` with
  `data-compression="gzip"`. Field edits are there, not in the comment island. SP5's reader read plain JSON, so
  the reader must decompress first.
- **obs-html.** (1) The save dialog suggests "<title>-reviewed.html"; save in place needs the page's own name.
  (2) Without a server, Send offers copied text; it should point to Save. (3) After a confirmed Send, "This HTML
  has changed … Download" stays. (4) The post has no timeout of its own. (5) Bless verdicts are not in a saved
  copy; with no server, only Send's text carries them.
- **PG1.5.** Replace `testdata/drive.cjs` by the kit when it is merged.

## Open

- The real picker on a device (Chrome and Edge, Windows and Linux), and Firefox and Safari: the person's device
  test.
- The obs-html findings (1) to (5) above are changes in obs-html, not in SE. Finding (1) decides whether the
  person must pick the original file each time.
