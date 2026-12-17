---
id: LN1.6
title: Open notes after an idle stop
group: LN1
kind: feature
serves: [DEC-U73, DEC-U41, IF4.a]
in: [LN1.1, LN1.2, LOG1.3, AB7]
where: [se/internal/learn/notes/, se/internal/log/notes.go, se/internal/agent/notes/, se/cmd/se/, ch6/i2/contracts/contracts.cue]
estimate_min: 120
---
# LN1.6 Open notes after an idle stop

Outcome: after the hub stopped and started again, the open notes are known again: N in the band equals the notes
that are kept, in the local store and in the notes artifact.

Bottom line: the hub keeps no value over an idle stop (DEC-U73), and nothing rebuilds `notes/open`. At its start,
the Learn element now lists the local store through a new `notes/local` op `list`, and asks the notes artifact's
binding to refresh its mirror; it merges both by note ID into `notes/open`. A `learn` part of the daemon starts
Learn per SE workspace, with the Log element's notes store, so this runs live. That also gives AB5.6 its N.

## For the person

1. **What you see:** N shows the number of open notes from the start of a session, and the same number after the hub
   was stopped and started again.
2. **Contract change (decision P1):** `notes/local` gets the op `list`, which answers each kept note's ID and
   session, never its text. Rejected: Learn reads the store's folder itself, which would put the Log element's file
   format into Learn.
3. **The artifact's notes come a little later:** SE cannot read the notes artifact itself (AB7, SP8); the agent's
   next tool call fills the mirror. Until then N counts the local notes only, and the band shows it as it is.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| O1 | `notes/local` op `list` (no id, no text) answers a list of `#Note` with `id` and `session`. The store door gets `List() ([]string, error)` over its folder. Contract change. | P1. | A file read in Learn. |
| O2 | At start, Learn calls `list`, then writes `notes/open` from it. | The card. | The saved value of DEC-U41: there is none after an idle stop. |
| O3 | Learn asks `notes/artifact` op `refresh`; the binding queues a query in the agent's next hint (its existing `Refresh`). Each mirror change is written to the value `notes/mirror` (ids and sessions), which Learn watches and merges. | The mirror is the only way to the artifact. | Wait for the artifact before writing: N would stay `?`. |
| O4 | `notes/open` is the union by ID of both sources. A note in both counts once. | A note moves from the local store to the artifact (LN1.2). | |
| O5 | A `learn` part and a `log` part of the daemon start Learn and the notes store per SE workspace through `Host.Each`. | Nothing starts them live today (AB5.6). | Start them in `se mcp`. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| List the local notes | Learn | hub request `notes/local` | `{op: "list"}` | list of `#Note` {id, session} |
| Refresh the mirror | Learn | hub request `notes/artifact` | `{op: "refresh"}` | `answer` |
| The mirror | the binding writes; Learn reads | hub value `notes/mirror` | - | set of `#Note` {id, session} |
| Open notes | Learn writes; the Work module reads | hub value `notes/open` | - | as today |

## Tests

- T1 `TestOpenNotesAfterIdleStop` (card): two notes kept locally; a new Learn on a fresh hub writes `notes/open`
  with both; N is 2.
- T2 `TestListGivesNoText`: `list` answers IDs and sessions only.
- T3 `TestMirrorMerges`: a note that appears in `notes/mirror` joins `notes/open`; one in both counts once.
- T4 `TestLearnPartStarts`: the daemon parts start Learn and the store in an SE workspace and not in a foreign one.

## Open

- P1: `notes/local` op `list`, `notes/artifact` op `refresh` and the value `notes/mirror`: a contract change. → mb-89/SE#2662
- AB5.6's N comes from this package. → mb-89/SE#2734
