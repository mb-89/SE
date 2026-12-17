---
id: AB5.6
title: Writers for the band's counts Q, N and S
group: AB5
serves: [MS1, IF4.a, DEC-U17]
in: [WQ1.2, WQ1.6, AB5]
where: [se/internal/app/work.go, se/internal/learn/notes/, se/internal/checks/trace/]
estimate_min: 120
---
# AB5.6 Writers for the band's counts Q, N and S

Outcome: in a real session the status band shows real numbers for Q, N and S, not "?".

Bottom line: each count has a planned owner, but none runs in a live session. N and S have built code that only
needs a host; Q has no code. I propose to host N and S in `se mcp` now, as WQ1.2 hosts the step definitions, and to
leave Q to its own card. Three choices below need your word before I build.

## For the person

1. **Q waits for WQ5.1 (your call).** `work/packages` belongs to WQ5.1 "The person's queue" (mb-89/SE#2592), not built.
   Proposal: Q stays `?` until WQ5.1 is built. Rejected: a temporary count of the forge issues with a waiting label
   in `se mcp`. It needs a token and the network at every refresh, and WQ5.1 replaces it soon.
2. **N from the notes store (your call).** The notes module (LN1.1, `learn/notes.Learn`) writes `notes/open`, but
   nothing starts it. Proposal: `se mcp` starts it, with the open notes of the store as its start state. Then N is a
   real number, 0 when there are none. Rejected: N = 0 with no store read, which would hide open notes.
3. **S from the working tree (your call).** The design trace (CK2.1, `trace.Refresh`) writes `trace/current` from
   `items/changed`, which the file watcher (IT1.2) writes; the watcher does not run live. Proposal: `se mcp` derives
   the trace once at its start and after each commit (the Work module's minute check), from the files of the tree.
   Rejected: start the file watcher in `se mcp`, which is IT1.2's live path and a bigger change.
- Risk: each host is temporary code in `se/internal/app/work.go`, like `writeSteps` and `writeSettings`. It goes
  when the hub starts the modules (MOD1, mb-89/SE#2678).

## Owners found

| Count | Value | Owner in the plan | Code | Runs live |
|---|---|---|---|---|
| Q | `work/packages` | WQ5.1 The person's queue (mb-89/SE#2592) | none | no |
| N | `notes/open` | LN1.1 notes module (`se/internal/learn/notes/add.go`, `Learn.write`) | built | no: no program starts `Learn` |
| S | `trace/current` | CK2.1 design trace (`se/internal/checks/trace/design.go`, `Refresh`, `Publish`) | built | no: no caller; its input `items/changed` (IT1.2) is not live |
| I W E C | `findings/*` | CK3.3 background runs (mb-89/SE#2530) | partly | no (not this card) |

The Work module (WQ1.2) already watches all of these values and writes `work/state` again on each change, so a live
writer is all each count needs.

## Interfaces (proposed)

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Notes host | `se mcp`, at start | Go: `notes.New(port of learn, saved)`; hub `Answer("notes/add")` | the open notes of the store | `notes/open` (set of `#Note`, no text) |
| Trace host | `se mcp`, at start and after each new commit | Go: `trace.Derive(trace.FromItems(items of the tree))`, `trace.Publish` on the port of `checks` | the tree's items | `trace/current` (`#Trace`) |
| Band | the Work module | `Watch` of `notes/open`, `trace/current` (already) | - | `work/state` N and S |

## Tests (proposed)

- T1 (app): with one open note in the store, after `se mcp` starts, `work/state` has N 1.
- T2 (app): with a tree that has one orphan requirement, `work/state` has S 1.
- T3 (app): with no notes and a clean trace, N 0 and S 0, not `?`.
- Live: a real session in this repository; `se status` shows numbers for N and S.

## Open

- The three choices above. → mb-89/SE#2734

## Evidence after a closer look (not built)

I started the build on the proposals and stopped before any code. The two hosts are not small:

- **N.** `Learn` takes the saved `notes/open` at its start, but no saved value exists across processes (the values
  are in memory, DEC-U73). The open notes live as files in the state folder behind the Log element's `notes/local`
  (LOG1.3), which has no list operation, and some notes move to the notes artifact (AB7). A host in `se mcp` would
  have to run the Log store, add a list operation and read the artifact: three elements, not a host.
- **S.** `trace.Refresh` needs the items of the tree. They come from the items index (`items.Start`, IT1.1) with
  its cache folder, `vc/read` and `log/append`, and stay fresh through the watcher (IT1.2). A host would start the
  whole index in `se mcp`.
- Both are the live start of modules, which MOD1 (mb-89/SE#2678) plans. Temporary hosts would be removed again then.

Proposal now: Q, N and S stay `?` until their modules run live. AB5.6 becomes a check card after WQ5.1
(mb-89/SE#2592), the notes module's live start and the items index's live start. → mb-89/SE#2734, mb-89/SE#2678
