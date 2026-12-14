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
- The copy reads on a phone about 412 px wide: no sideways scroll, text at least 14 px, wide tables scroll inside
  their own box (DEC-U45). On a phone the pages fill the width; they are not shrunk.
- obs-html's comment bar is on, so a colleague can comment in the file and save it (the comments themselves are
  PG3.2's work).
- The file goes to the project's `review/` folder. SE keeps that folder out of Git on this clone, so a review copy is
  never committed by mistake.
- The agent asks for a review copy through a new request, `review/export`, which Pages answers (a contract
  change of chapter 6, named below). Rejected: a side tool for it.
- Rejected: a PDF (no comments in a browser); the app layout (a reviewer reads a document).

## Hub decision

Changed by DEC-U46. Pages is a module process shared by the workspaces, with no handle to any workspace. It reads
the item and its linked items through the capability that the hub binds to the request. It gives the copy back as
a declared output; the hub writes it to `review/` and adds the exclude line (R1, R4). Pages itself no longer uses
the files door or the Git door. DEC-U45 adds the phone width (R8, test E-5).

## What the package does

It builds a review copy with PG1.1's frame: the document's note (and, on request, the items it links) in an obs
vault, rendered by obs-html as one self-contained file in the document layout, checked offline as PG1.1 checks.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | `review.Export(item, opts) (Copy, error)` in `se/internal/pages/review/export.go`, on PG1.1's `frame.Build`. `Copy` holds the file name and the HTML. The item and, with `opts.Linked`, its linked items are read through the request's capability (DEC-U46). The frame builds in a temporary folder of the module, never in the workspace. | The card's `where`; one way to make a page (PG1.1 F1). DEC-U46: a module holds no handle to a workspace. | Its own renderer. Write the file from Pages: a module with a handle to a workspace. |
| R2 | The frame gets one option, `Layout`: `app` (PG1.1's default) or `paged` (obs-html's document layout). The review copy uses `paged`. | A review copy is a document; PG1.1 F2 chose `app` for UI pages only. | A second frame. |
| R3 | Content: the item is one chapter; with `opts.Linked`, each linked item is a following chapter. The front matter shows as properties. | "Export the architecture": a design is often one item with its parts. | Always the whole linked tree: a copy could grow without bound. |
| R4 | The file: `review/<item id>-<short hash of the content>.html` at the project top. It is the declared output of `review/export`: the hub writes it through the files door. The hub also adds `review/` to `.git/info/exclude` once, through the Git door's `Exclude(pattern)`, which changes no tracked file. | Story 15: "the project's review folder". F44.c: a derived file is never committed. | `.gitignore`: a tracked change the person did not ask for. The state folder: the person would not find it. |
| R5 | PG1.1's offline check runs on the copy; a load from outside fails the export. | F59.a: opens with the network off. | |
| R6 | obs-html's comment bar stays on (its default); its save path is PG1.3's. | PG3.2 builds on it. | |
| R7 | The call path is a new request `review/export`, answered by Pages, called by the agent and the shell. It needs a contract change of chapter 6: in `contracts.cue` a `#requests: "review/export"` (asks `request` with `args: close({item: #Text, linked?: bool})`, answers `answer` with `text` the path of the copy; one example from story 15's line "export the architecture as a review copy"; one error case "an item that does not exist"); in `ports.yaml` a port `review: answer request answer` on `pages` and `review: call request answer` on `agent` and `shell`; in `wiring.yaml` the three wires; and the Pages manifest command `review export`. Until that change merges, the export is a Go function and the request is not served. | Decided by the integrator: technical, not the person's. A request keeps one way for the agent and the shell (DEC-U21). | A side tool `se tool review`: not a hub request, so the agent's tools and the cockpit would not reach it. |
| R8 | The copy passes PG1.5's page kit at 412 px wide: no sideways scroll of the page, text at least 14 px, wide tables and code scroll inside their own box. The paged layout fills the screen width on a phone instead of a shrunk page. If obs-html's document layout fails this, PG3.1 writes a finding for obs-html and does not patch the copy. | DEC-U45: the person reads from a phone. | A shrunk A4 page: unreadable at 412 px. A style patch in SE: a second style beside obs-html's. |

## Ports and message types

Answers `review/export` (`request` → `answer`) as the instance `pages`, once the contract change of R7 merges.
Uses PG1.1's frame (programs module for obs and obs-html, the clock) and the request's capability to read items.
The copy is a declared output. The hub writes it with the files door and calls the Git door's new small op
`Exclude(pattern)` for `.git/info/exclude` (DEC-U46).

## Tests

`se/internal/pages/review/export_test.go` (programs fake, as PG1.1's tests):

- E-1 `TestVaultIsPagedWithTheItem`; `TestLinkedItemsFollow`.
- E-2 `TestCopyGoesToReviewFolderAndIsExcluded`: the answer's declared output names `review/<id>-<hash>.html`; with
  the fake hub, the file is written there and the exclude line is added once.
- E-6 `TestNoWorkspaceHandle` (DEC-U46): Export reads only through the capability and writes nothing outside its
  temporary folder; the same ask after a restart gives an equal copy.
- E-3 `TestOutsideLoadFailsExport`.
- Real suite (`SE_REAL=1`): E-4 `TestCopyOpensWithNetworkOff` (the card), through PG1.5's kit with all requests
  outside the file refused.
- Real suite: E-5 `TestCopyReadsAt412` (DEC-U45), through PG1.5's kit at 412 px and on a desktop width.

