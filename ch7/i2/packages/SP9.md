---
id: SP9
title: Cloud pages spike
kind: spike
element: Pages
serves: [IF4.f]
in: []
where: ch5/i2/spikes/cloud-pages/
---
# SP9 Cloud pages spike

For the person:

- The spike publishes a few test pages as private artifacts in your claude.ai account. You will see them in your
  artifact list. They stay until you delete them.
- To close the spike, you open one test page in the Claude app (phone or desktop) and press its one button. Without
  this, the main route stays "held in the emulator, not on a device".
- A test page can know who views it. The spike reads that only to prove a person pressed the button. The note keeps
  only "a person", never your name.

## What it does

RAID A26: can a person open and answer an SE page while the agent runs in a cloud session? Bless, backlog, the gate
verdict and the release confirmation exist only on pages (DEC-U3, DEC-U22). The spike tries each route from this
cloud container and marks it held or failed, with the numbers. The note is `ch5/i2/spikes/cloud-pages/README.md`.
PG1.2 and PG4 build on it.

## Decisions

| # | Decision | Because | Rejected |
|---|---|---|---|
| D1 | Five routes. A: the page as a private artifact with shared state; the button writes the answer, the session reads it back. B: the page as a file sent to the person's side panel. C: a server in the container (DEC-2b's server case). D: a document with comments (the docs connector). E: SP7's typed command, as the fallback A26 names. | They are every way this session has to put a page before a person. E is held already (SP7); it is listed, not run again. | Only route A: the note must say why the others fail. |
| D2 | Route A is the main route. The answer arrives as data the session reads, and the page knows who pressed the button. That is the proof "page button" of DEC-U22. | Precedent: notes go into an artifact where the harness allows it (DEC-U9, DEC-U20). | Answers through a download: the file cannot reach the container. |
| D3 | The test page is a real SE page: one obs-html page of a work item with a Bless button, the base page of PG1.1 where it is merged, else a stub of the same size. | A26's tripwire is about SE's pages, not a toy. The size limits and the script rules of an artifact apply to it. | A hand-made page: it would hide obs-html's scripts and size. |
| D4 | Each route is checked by the agent first, in the artifact emulator (screenshot, console, the data read back). The one step a device needs is the person's, listed above. | No human tests (brief); the device step is the tripwire of A26 and only a person can do it. | Mark A held from the emulator alone. |
| D5 | Save in place (DEC-2b, File System Access) is checked inside route A's page too. | The page code of DEC-2b runs in that frame; if the frame blocks it, PG1.2 needs a second save path. | Leave it to SP5: SP5 tests a local browser, not an artifact frame. |
| D6 | Harness-neutral: route A uses a Claude feature. The note names the adapter it needs in the Agent binding and the fallback where a harness has no artifacts (route E). | The standing rule "harness-neutral". | Build pages only for Claude. |
| D7 | Throw-away code lives beside the note. No code in `se/`. No test pages are deleted by the spike. | A spike's code may be thrown away (brief). Deleting an artifact needs the person's word. | |

## Questions the note answers

1. Route A: does the obs-html page publish as is (size, scripts, links)? Does the button's answer reach the session,
   and how long does it take? Does the page show who pressed it? Does save in place work in the frame?
2. Route B: does the panel show the page, and can an answer come back? (Expected: shown, no way back.)
3. Route C: can a person reach a port of the cloud container? (Expected: no.)
4. Route D: can a comment carry a bless with proof of a person?
5. Which route does PG1.2 take, and what is the fallback (route E)?

## Ports and messages

None in SE. The spike informs PG1.2 (pages from a cloud session), PG4 (confirm on a page) and the Agent binding
adapter of D6.

## Checks

Per route: held or failed, the time from publish to the answer read back, the page size, the console errors, and the
proof the answer carries.
