---
id: VC2.4
title: Decision and change request records
group: VC2
serves: [F8.d, F37.a, F37.g]
in: [VC1.1, IT1.3]
where: [se/internal/vc/records.go]
---
# VC2.4 Decision and change request records

For the person:

- When you make a decision, SE writes it at once as one file in the project: the options, the one you chose, and
  your reason. When you name a late idea, SE writes it as a change request in the same way, and the current work
  goes on.
- Each record is committed at once on its own, so it survives a crash. On the default branch it waits for the next
  checkpoint instead, because only a merge writes the default branch.
- A dropped idea's change request is closed with its reason, never deleted.
- Records get numbers in order (D-1, D-2; CR-1, CR-2). They are plain files you can read without SE.
- Two sessions on the same machine never take the same number: SE claims the number on the hub before it writes
  (DEC-U46 claims). Two machines can still take the same number; the merge then shows the clash.
- Left out: how you or the agent ask for a record (a later command), and marking later items as suspect.

## Hub decision

Changed by DEC-U46. The functions keep nothing between calls: the project folder and the branch come with each
call, so a shared module may call them for any workspace (R1). The next number is claimed on the hub before the
file is written, so two workspaces on one machine cannot take the same number (R5). Test V-8 is new.

## What the package does

It gives Version control three functions: record a decision, record a change request, and close a change request.
Each writes one Markdown file with front matter and commits it at once, alone. The process element calls them
when the person decides or names a late idea; that caller is a later package.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | `vc.Decide(d)`, `vc.Request(cr)`, `vc.Close(id, reason)` in `se/internal/vc/records.go`, on the files door and the version control port. No hub request: `contracts.json` has none for records. Each call gets the project folder and its ports; the package keeps no folder, number or repository between calls (DEC-U46: no state in a module). | The card's `where`. The caller (process, F8.d) comes later and owns `docs/` (items/put owners). | A new request: a change to `contracts.cue`. Write through `items/put`: Version control has no `put` port, and its owner rule gives `docs/` to process. |
| R2 | A decision: `docs/decisions/D-<n>.md`, front matter `id`, `template: decision`, `title`, `options` (each with `name` and `why not` for the rejected ones), `choice`, `reason`, `by`. The body may hold more text. | F8.d and story 2: options and reason. One file per record: one home. | One log file of all decisions: merges collide, and a record has no address. |
| R3 | A change request: `docs/changes/CR-<n>.md`, front matter `id`, `template: change-request`, `title`, `chapter` (the earliest it touches, when known), `state: open`. | F37.a: record at once, enter it in the earliest chapter. | |
| R4 | `Close(id, reason)` sets `state: closed` and `closed: <reason>`. A record is never deleted by SE. Closing a decision is refused: a decision is replaced by a new one that names it in `replaces`. | The card: a dropped idea's request is closed, not deleted. A decision's history stays readable. | Delete a dropped request. Edit a decision in place: the old reason is lost. |
| R5 | Numbers: the next number after the highest `D-<n>` or `CR-<n>` in the working tree and at `HEAD`. Before it writes, the caller claims `record:<project>:<id>` on the hub (DEC-U46 claims). A number that another claimer holds is skipped, and the next free one is taken. The claim is released after the commit, or dies with its claimer. Two machines that take the same number meet at the merge as a conflict on a new file, which the merge reports. | Short ids people can say. Several workspaces of one project on one machine are the common case (worktrees). | Hash ids: no one can say them. A counter file: state stored, not derived. No claim: two worktrees on one machine clash at every merge. |
| R6 | Commit at once: one commit with only the record's path, message `decision D-3: <title>` (or `change request CR-4: …`, `close CR-4: …`) and the trailer `SE-Record: <id>`. Other changes in the tree stay as they are. | "At once, without stopping the current work" (F37.a). A crash after the record keeps it. | Wait for the checkpoint: a crash loses the decision. |
| R7 | On the default branch, or with no branch, the file is written but not committed; the result says it joins the next checkpoint. | VC2.1 K5: only a merge writes the default branch. | Commit on main: against K5. Refuse: the person's decision would be lost. |
| R8 | A record with no title, a decision with fewer than two options or no reason, and a close with no reason are refused with Q5 before anything is written. | Story 2: a decision keeps its options and its reason. | |

## Ports and message types

`sio.Files` (write in the project) and `sio.VersionControl` (`Commit`, `Files`, `Branch`, `DefaultBranch`). The
hub's claims (claim and release), through a small `Claims` interface with a fake in tests. No hub message of the
contracts, no contract row.

## Tests

`se/internal/vc/records_test.go` (Git and files fakes):

- V-1 `TestDecisionKeepsOptionsAndReason` (the card): the file holds the options, the choice and the reason, and
  one commit holds only that file.
- V-2 `TestDroppedRequestClosedNotDeleted` (the card): after `Close`, the file exists with `state: closed` and the
  reason.
- V-3 `TestOtherChangesUntouched`: two changed files stay out of the record's commit.
- V-4 `TestNextNumber`: after D-1 and D-3, the next is D-4.
- V-5 `TestOnDefaultBranchWrittenNotCommitted`.
- V-6 `TestBadRecordsRefused` (R8) and `TestDecisionCannotBeClosed`.
- V-7 `TestReplacesNamesTheOld`.
- V-8 `TestClaimedNumberSkipped`: with D-4 claimed by another claimer, the next record is D-5, and its claim is
  released after the commit.
