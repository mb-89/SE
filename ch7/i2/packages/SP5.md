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
