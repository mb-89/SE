---
title: SP5 save in place from a self-contained page, spike note
---
# SP5 Save in place from a self-contained page (DEC-2a, DEC-2b, DEC-2d)

Package SP5 of iteration 2. Design input: [`prelim/design-input/SP5.md`](../../../../prelim/design-input/SP5.md).
Package file, with the changes at bless: [`ch7/i2/packages/SP5.md`](../../../../ch7/i2/packages/SP5.md). The code is
a Go module of its own (`pagespike`), outside `se/`. It can be thrown away.

- `island.go`: the island types and the Go reader. `page.go` and `page.html.tmpl`: the page.
- `cmd/spike`: `gen` writes the page, `serve` is SE's stand-in live server, `read` prints what a saved copy holds.
- `run.cjs`: the headless browser run (`node run.cjs <spike binary>`). Raw output: [`out/results.json`](out/results.json).
- `headed.cjs`: the headed picker probe (`xvfb-run -a node headed.cjs`). Raw output: [`out/results-headed.txt`](out/results-headed.txt).
- `testdata/browser/`: the two copies the browser saved. `go test ./...` reads them back.

## Claim

One HTML file, made by a Go template with its data inside, opens offline, shows live data when SE's server answers,
and saves the person's answers back into the same file in Chromium browsers, and as a download elsewhere.

## Verdict

**The claim held in Chromium, with two limits.** Every change of the person sits in the old obs-html island, and a
Go reader with no browser and no HTML parser reads all of them back.

1. **Live from a file page needs CORS headers.** A page opened from `file://` has the origin `null`. Its fetch to
   `127.0.0.1` passes only when SE answers with `Access-Control-Allow-Origin`. The refutation did not happen, so
   the file stays the live page. SE's server must send the header.
2. **The real save dialog was not answered here.** The write path through a file handle is proven. The dialog
   itself needs a person and a device.

## The island (the change at bless)

The island is obs-html's comment island, unchanged in tag and shape:
`<script id="obs-comments" type="application/json" data-comment-island>`, version 1, with `files`, `names`,
`comments`, `decisions` and `states`. The spike adds one key, `edits`, for field edits. The differences and their
reasons are in the package file, B1 to B4.

- The Go reader (`Read`) walks only the page's script elements by text. It jumps from each `<script` tag to the
  next `</script`, so no code in a script is taken for a tag. It refuses a page without exactly one island, as the
  old `importFiles` does. It checks the island as the old `fromCore` does.
- The page writes the island with the old `escapeJson`. A field value `</script> stays text` saved and read back
  unchanged.
- A browser saves a boolean attribute as `data-comment-island=""`. The reader accepts both forms.
- The same reader read the island of the old page `book-out/se-book.html` (631 KB) in 3.1 ms.

## Predictions

Browser: Chromium 158.0.8127.88 (the container's, through the pre-installed Playwright), headless, and headed
under Xvfb for the picker. Times are from one run on the container. They are not a benchmark.

| # | Prediction | Result | Numbers |
|---|---|---|---|
| 1 | Offline: the file opens with no network and shows its data. | **Held.** Status "standalone", 20 fields shown. | Open 37 ms. |
| 2 | Live: with SE's server on `127.0.0.1` the page shows fresh data. | **Held, with headers.** File page with CORS headers: live. File page without them: blocked by CORS, the page stays standalone and says why in `data-error`. Served page (`http://127.0.0.1`): live with and without headers. No private network preflight (`Access-Control-Request-Private-Network`) reached the server. | The server saw `Origin: null` from the file page. |
| 3 | Save in place: a file handle writes the file with the answers inside. | **Held for the write; the dialog not run: needs a device.** `showSaveFilePicker` and `showOpenFilePicker` exist. A handle from the origin private file system wrote the page and read it back. From a `file://` page that file system is refused (`SecurityError`), so this case ran on the served page. Headless Chromium cancels the picker at once (`AbortError`). Headed, the picker opens a real dialog and waits; a second call gets "File picker already active". | Write 2.9 ms, read in the page 1.0 ms, 11 502 bytes. Go read 0.12 ms. |
| 4 | Fallback: without the API the same button downloads the file with the answers inside; SE reads it back. | **Held in Chromium with the API removed.** Firefox and Safari: **not run here** (the container has only Chromium). MDN lists `showSaveFilePicker` as Chromium only: [MDN](https://developer.mozilla.org/en-US/docs/Web/API/Window/showSaveFilePicker). The page takes the download path when the function is missing, which is the case those browsers present. | Download 56 ms, 11 554 bytes. Go read 0.26 ms. |
| 5 | Size: a 20-field page with its data stays under 200 KB. | **Held.** The PG1.4 style does not exist yet; the size with it is not measured. | 8.4 KB new, 11.5 KB with the changes. |

Both saved copies, reopened offline, showed the edited fields and both comments from their island.

The cloud case (D9): SP9's note does not exist yet, so the artifact frame was not tried.

## Answers for later packages

- **PG1.2 and PG1.3.** Take the island as it is here: obs-html's tag and keys, plus `edits`. Port `Read` and its
  checks. Keep the save order: file handle first, download second.
- **PG1.3.** The page writes one edit per `change` event. The run wrote 7 edits for 4 fills, because a fill and the
  next blur both fire `change`. The latest edit still wins, but the page should skip an edit equal to the current
  value, as obs-html's property editor does.
- **PG1.3.** A file page cannot use the origin private file system. The in-place save of a file page goes only
  through the picker's handle. Its test needs a device, or a page served by SE.
- **SE's server (live pages).** Send `Access-Control-Allow-Origin` on the live answer, else every file page stays
  standalone. Answer `OPTIONS` with `Access-Control-Allow-Private-Network: true` for browsers that send the
  preflight. Chrome's Local Network Access prompt did not show in this run; on a device it may ask the person once.
  RAID: an open origin `*` lets any page read the live answer (see DEC-2b, O4). A token in the page's URL, as
  obs-html's `obs-live`, limits that.
- **PG1.5 (page test kit).** The headless run is enough for every case but the dialog. The dialog is a device test.
- **IT24.** The Go reader reads a returned copy in well under a millisecond for a small page.

## Open

- The real picker on Chrome and Edge, on Windows and Linux: needs a device.
- Firefox and Safari: not run here; the download path is what they would take.
- Whether Chrome's Local Network Access asks the person on the first live fetch from a file page: needs a device.
