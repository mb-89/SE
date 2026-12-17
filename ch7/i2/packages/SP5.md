---
id: SP5
title: Save-in-place spike
kind: spike
element: Pages
serves: [DEC-2b]
in: []
where: ch5/i2/spikes/pages/
---
# SP5 Save-in-place spike

## Changes at bless

The person blessed the design input with a change: learn from the old pages, and keep every change of the person
in their one data island.

- **Source.** The old pages are obs-html pages, for example `book-out/se-book.html`. Their island is one block:
  `<script id="obs-comments" type="application/json" data-comment-island>`. Its format is the obs core's comment
  model, version 1: `{"version":1,"files":[],"names":[],"comments":[],"decisions":[],"states":[]}`. The page's
  `comment-model-script` (`fromCore`, `toCore`) and the save code beside it are the reference.
- **D7 becomes the old island.** The answers block of D7 is this island, with the same tag, id, attribute, keys and
  validation. The page writes it with the old `escapeJson` (`&`, `<`, `>` as `\u0026`, `\u003c`, `\u003e`), so no
  `</script>` can occur inside it.
- **The Go reader ports the old reader.** The old reader takes the island from a returned copy with
  `DOMParser` and `#obs-comments[data-comment-island]`, and refuses a copy without exactly one island. The Go reader
  finds the same tag by text, cuts to the next `</script>`, parses the JSON, and checks it as `fromCore` does.
- **The test.** A Go reader, with no browser and no HTML parser, reads all changes of a saved file from the island
  alone: comments, replies, state changes, decisions and field edits.

| # | Difference from the old island | Reason |
|---|---|---|
| B1 | New key `edits`: a list of `{id, note, field, value, author, created}`. Each entry is one field edit of the person. The latest entry for a note and field wins. | In obs-html, a property edit rewrites the note in the compressed `artifact-data` block, not in the island. An agent would need gzip and the page model. The person asked for every change in the one island. `note`, `field` and `value` are the shape of obs's answers file (`edits: [{note, field, value}]`, `ch7/i2/night1/obs-run.md` O3). `id`, `author` and `created` follow the island's other entries, so copies merge by id. |
| B2 | The field data of the page (the 20 fields and their first values) sits in a second block, `<script id="se-data" type="application/json">`, that the page never writes. | Same split as obs-html: the island holds only the person's changes, and the content is a separate block. SE rewrites the content and keeps the island (row 2, O25). |
| B3 | No `abstract` and `home` mapping of targets, and no text anchors (`quote`, `start`, `end`) in the spike. A target is `{note}` or `{note, field}`. | The spike page has fields, not chapters of text. The reader keeps any other target keys as they are, so obs targets still pass. |
| B4 | Save in place writes the file through a File System Access handle first, then falls back to a download. obs-html did the same (`showSaveFilePicker`, then `obsFileOffers.save`); the spike keeps that order. | No difference in behaviour; named because D3 and D4 test exactly this path. |

For the person:

- A short trial: can one page file open offline, show live data when SE runs, and save your answers back into the same file?
- It runs in the container's Chromium only. Firefox and Safari are marked "not run here", with what their documentation says.
- The save dialog itself cannot be clicked in a headless browser. The trial proves the write without the dialog and marks the dialog "needs a device".
- It records whether a page opened as a file may talk to SE on your machine; if not, SE must serve live pages itself.
- Rejected: installing more browsers in the container (its rules forbid it).

## What it does

It tests the claim of the preliminary design input (`prelim/design-input/SP5.md`): one HTML file, made by a Go
template with its data inside, opens offline, shows live data when SE's local server answers, and saves the person's
answers into the same file (File System Access), or as a download where that API is missing. The note
`ch5/i2/spikes/pages/README.md` marks each prediction held or failed, with browser versions and numbers. PG1.2 builds
on it.

## Decisions

| # | Decision | Because | Rejected |
|---|---|---|---|
| D1 | Take the claim, the five predictions and the refutation of the preliminary input as they are. | They are clear and testable. | |
| D2 | The browser is the container's Chromium through the pre-installed Playwright, headless and headed (`xvfb` if present). The note records its version. | It is the browser that the page test kit (PG1.5) will use. | Install Firefox or WebKit: the container rules forbid a second Playwright install. |
| D3 | Prediction 3 (save in place): headless Chromium cannot answer the native picker. The spike proves the write path with a handle from the origin private file system, which has the same `createWritable` API. It also checks that `showSaveFilePicker` and `showOpenFilePicker` exist and need a user gesture. The real picker is marked "not run: needs a device". | It tests the page code that PG1.2 ships, short of the dialog. | Patch the picker in the page: it would test the patch. Mark the prediction held without a write. |
| D4 | Prediction 4 (fallback): the page detects the missing API and downloads. The spike removes the API in Chromium to force this path, and reads the downloaded file back with a Go reader. Firefox and Safari are marked "not run here", with the API status from their documentation and a link. | Same code path as in those browsers; the read-back is what SE needs. | Claim held for Firefox and Safari without a run. |
| D5 | Prediction 2 (live): a Go server on `127.0.0.1` beside the page. The page is opened from `file://` and from `http://127.0.0.1`. The spike records which fetches pass, with the CORS and private network access headers each needs. | The refutation case decides whether SE must serve live pages. | Only the served case: the file case is the one in doubt. |
| D6 | Prediction 5 (size): a 20-field template with its data. The note gives the size with and without the style of PG1.4 when it exists. | The limit is 200 KB. | |
| D7 | The answers go into the file as one `<script type="application/json">` block that the Go reader parses. | One place for data that a Go reader finds without an HTML parser. | Answers as form values in the markup: the reader needs a DOM. |
| D8 | Throw-away code beside the note, as its own Go module. No code in `se/`. | A spike's code may be thrown away (brief). | |
| D9 | The cloud case is SP9's. This spike notes only whether the page works inside an artifact frame when SP9's note exists. | SP9 owns RAID A26. | |

## Ports and messages

None in SE. The spike informs PG1.2 (save and read back), PG1.5 (the page test kit) and IT24.

## Checks

Per prediction: held, failed, or not run with the reason. Each with the browser and its version, the time of the
save and of the read back, and the file size.

## Red

The tests ran first against stubs (`Read` and `Render` return "not built"). Failure lines:

- `TestReadsTheOldIsland`: `island_test.go:35: old island: not built`
- `TestReadsAllChanges`: `island_test.go:45: saved copy: not built`
- `TestRefusesACopyWithoutOneIsland`: `island_test.go:68: no island: not built` (the stub gave an error, but not "Expected one comment island")
- `TestRenderedPageHasOneEmptyIsland`: `island_test.go:99: not built`
- `TestBrowserCopiesCarryAllChanges`: `island_test.go:119: saved-in-place.html: open testdata/browser/saved-in-place.html: no such file or directory` (no browser run yet)
- `TestRefusesWhatFromCoreRefuses` passed against the stub, because the stub refuses every page. It is not red for its own reason; `TestReadsAllChanges` guards it, because a reader that refuses all fails there.

## Design output

The note is `ch5/i2/spikes/pages/README.md`. The code is the Go module `pagespike` beside it, with no code in `se/`
(D8). `go test ./...` there gives six tests, all green. The last test reads the two copies the browser saved.

- **The test of the bless held.** The Go reader reads all changes of a saved file from the island alone:
  three field values (latest edit wins), a comment and its reply, the resolved state, and the accept. It also reads
  the island of the old page `book-out/se-book.html`.
- **Predictions.** 1 held. 2 held, with CORS headers from SE's server for a file page. 3 held for the write through a
  file handle; the dialog was not run (needs a device). 4 held in Chromium with the API removed; Firefox and Safari
  were not run here. 5 held: 8.4 KB, 11.5 KB with changes.

Differences from the design input:

- D3: the origin private file system is refused to a `file://` page, so the write ran on the served page. A headed
  run under Xvfb also ran: the picker opens a real dialog that waits for a person.
- D3: the gesture rule was not observed. Headless cancels every picker call; headed opened the dialog from a call
  that Playwright made, so its activation is not known.
- D5: no private network preflight reached the server; only CORS decided.
- D6: the PG1.4 style does not exist yet; the size is without it.

Findings for later packages: in the note, "Answers for later packages" (PG1.2, PG1.3, the live server, PG1.5,
IT24). The main ones: the page should skip an edit equal to the current value; the live answer needs
`Access-Control-Allow-Origin` and a token against any page reading it.

## Open

- The real picker on a device (Chrome and Edge, Windows and Linux), Firefox and Safari, and Chrome's Local Network
  Access prompt: all need a device. Not a question for the person now; PG1.3's device test takes them.
