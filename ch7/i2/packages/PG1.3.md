---
id: PG1.3
title: Save in place
group: PG1
serves: [DEC-2b, IF5.b]
in: [PG1.1, SP5]
where: [se/internal/pages/save/]
---
# PG1.3 Save in place

For the person:

- When you press Save on an SE page, Chrome and Edge open the save dialog with the page's name already filled in.
  You choose the page file itself to save over it. Firefox and Safari download a copy instead. This is obs-html's
  save as it is; SE adds no page code (PG1.1).
- A browser cannot write back to a page file without asking you: the dialog shows each time. True "save without
  asking" is not possible for a page opened as a file.
- SE reads everything you changed (field values, comments, replies, accepts) from the saved file alone, also from a
  downloaded copy. Colleagues without SE use the same file.
- **You do once, on a device:** save a page in Chrome or Edge over its own file, and once in Firefox or Safari as a
  download. Without this, the dialog path stays "held in a headless browser, not on a device" (SP5).
- Left out: how a returned file reaches SE's items and its check against the template (PG2.2).

## What the package does

It ports SP5's island reader into SE: a saved page's data island (obs-html's comment island plus the edits) becomes
the person's answers as Go values. It tests obs-html's save path with the page test kit: file handle first, download
second.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| S1 | The page side is obs-html's `saveReviewedCopy` (on `claude/se-ui-provisional`): the save picker first, a download where the picker is missing or fails, Claude's file offers inside the artifact viewer. SE writes no script. | PG1.1 F1: SE has no HTML or script of its own. SP5: keep the order handle first, download second. | An SE save script injected into the page: a second save path to keep. |
| S2 | `save.Read(html) (Answers, error)` in `se/internal/pages/save/read.go`: port of `pagespike/island.go` (`Read` and its checks): exactly one island, the old `fromCore` checks, the latest edit wins, comments with replies, resolved state, accepts. A page with no island or two is refused with Q5. | SP5's answer for PG1.3; it also read the old `book-out/se-book.html`. | Parse the whole HTML: the island is the one place of the data. |
| S3 | An edit equal to the current value is dropped by the reader too. | SP5: a fill and the next blur both fire `change`; obs-html's property editor already skips equal edits, the reader makes it hold for any page. | Trust the page alone. |
| S4 | The returned file's way into SE (which item, the template check) is PG2.2's. PG1.3 gives the reader only. | The cards split them. | A command here: no contract names it. |
| S5 | Tests: the reader on SP5's recorded copies (moved into `testdata`); the page test kit (PG1.5) in headless Chromium with the picker removed (download) and with an injected handle on a served page (SP5: a file page has no private file system). The real picker is a device test, the person's (above). | SP5: headless cancels every picker call; the dialog waits for a person. | Mark the dialog held without a device. |

## Ports and message types

None of the hub. The reader is a Go function; the browser checks use PG1.5's kit and browser door.

## Tests

`se/internal/pages/save/read_test.go`:

- S-1 `TestReadsEveryChange`: field values (latest wins), a comment and its reply, resolved state, an accept.
- S-2 `TestEqualEditDropped`.
- S-3 `TestNoOrTwoIslandsRefused`.
- S-4 `TestScriptTextStaysText` (`</script>` in a value).

Real suite (`SE_REAL=1`, page test kit):

- S-5 `TestDownloadedWhereNoPicker` (the card, "downloaded elsewhere"): the copy reads back with the change.
- S-6 `TestSavedThroughHandle` (the card, "saved in place"): on a served page with a handle; the file reads back.
- Device: the person's run (above).
