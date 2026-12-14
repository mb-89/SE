---
id: PG3.1
title: Review copy
group: PG3
serves: [F59.a, IF5.a]
in: [PG1.1]
where: [se/internal/pages/review/export.go]
---
# PG3.1 Review copy

For the person:

- SE exports a document (an item, or an item with the items it links) as one HTML file that opens offline in any
  browser. Colleagues need nothing but a browser.
- The copy looks like a document, with pages, not like SE's app pages: it uses obs-html's document layout and the
  same style.
- obs-html's comment bar is on, so a colleague can comment in the file and save it (the comments themselves are
  PG3.2's work).
- The file goes to the project's `review/` folder. SE keeps that folder out of Git on this clone, so a review copy is
  never committed by mistake.
- Open: there is no contract name yet for "export as a review copy", so the agent cannot call it until one is added
  (see Open). The export itself is built now.
- Rejected: a PDF (no comments in a browser); the app layout (a reviewer reads a document).

## What the package does

It builds a review copy with PG1.1's frame: the document's note (and, on request, the items it links) in an obs
vault, rendered by obs-html as one self-contained file in the document layout, checked offline as PG1.1 checks.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | `review.Export(item, opts) (path, error)` in `se/internal/pages/review/export.go`, on PG1.1's `frame.Build`. | The card's `where`; one way to make a page (PG1.1 F1). | Its own renderer. |
| R2 | The frame gets one option, `Layout`: `app` (PG1.1's default) or `paged` (obs-html's document layout). The review copy uses `paged`. | A review copy is a document; PG1.1 F2 chose `app` for UI pages only. | A second frame. |
| R3 | Content: the item is one chapter; with `opts.Linked`, each linked item is a following chapter. The front matter shows as properties. | "Export the architecture": a design is often one item with its parts. | Always the whole linked tree: a copy could grow without bound. |
| R4 | The file: `review/<item id>-<short hash of the content>.html` at the project top. SE adds `review/` to `.git/info/exclude` once, which changes no tracked file. | Story 15: "the project's review folder". F44.c: a derived file is never committed. | `.gitignore`: a tracked change the person did not ask for. The state folder: the person would not find it. |
| R5 | PG1.1's offline check runs on the copy; a load from outside fails the export. | F59.a: opens with the network off. | |
| R6 | obs-html's comment bar stays on (its default); its save path is PG1.3's. | PG3.2 builds on it. | |

## Ports and message types

None of the hub. Uses PG1.1's frame (programs module for obs and obs-html, the clock), the files door for `review/`,
and the Git door for `.git/info/exclude` (a new small op `Exclude(pattern)` in the Git port).

## Tests

`se/internal/pages/review/export_test.go` (programs fake, as PG1.1's tests):

- E-1 `TestVaultIsPagedWithTheItem`; `TestLinkedItemsFollow`.
- E-2 `TestCopyGoesToReviewFolderAndIsExcluded`.
- E-3 `TestOutsideLoadFailsExport`.
- Real suite (`SE_REAL=1`): E-4 `TestCopyOpensWithNetworkOff` (the card), through PG1.5's kit with all requests
  outside the file refused.

## Open

1. **The call path.** `contracts.cue` has no request for "export a review copy", and story 15's lines reach PG3.3
   by `story_extra`, not by a name. Provisional: the export is a Go function only. Question for the person: add a
   request `review/export` (a chapter 6 contract change), or make it a side tool (`se tool review`)?
