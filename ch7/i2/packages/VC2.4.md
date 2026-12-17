---
id: VC2.4
title: Decision and change request records
group: VC2
serves: [F8.d, F37.a, F37.g]
in: [VC1.1, IT1.3]
where: [se/internal/vc/records.go]
estimate_min: 60
---
# VC2.4 Decision and change request records

Outcome: Every decision and late idea is in the project at once, with its reason, and survives a crash.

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

## Changes at bless

None: the person blessed the design input as is. The Outcome line of the review copy is added at the top.

## Interfaces

- **Process (a later package) calls Version control in the same program.** `vc.Decide(w, d)`, `vc.Request(w, cr)`,
  `vc.Close(w, id, reason)` and `vc.ReadDecision(w, id)` in `se/internal/vc/records.go`. No CLI command, no NATS
  subject, no MCP tool: the command that asks for a record is a later package.
- **The request `Workspace`:** `Project` (the claim scope), `Files` (`sio.Files`), `Git` (`sio.VersionControl`),
  `Claims` (the hub's claims), `By` (the owner the files are written as).
- **The request `Decision`:** `Title`, `Options` (each `Name`, `WhyNot`), `Choice`, `Reason`, `By`, `Replaces`,
  `Body`. **The request `ChangeRequest`:** `Title`, `Chapter`, `Body`.
- **The answer `Recorded`:** `ID` (`D-<n>` or `CR-<n>`), `Path`, `Commit` (empty off a work branch), `Note` (why
  there is no commit). A refusal is a `*msg.Refusal` with cause, expectation and remedy (Q5).
- **Version control calls the hub's claims** through the `Claims` port: `Claim("record:<project>:<id>")` gives
  true or false, `Release` gives it back. The hub adapter is a later package; tests use a fake.
- **Files:** `docs/decisions/D-<n>.md` and `docs/changes/CR-<n>.md`, Markdown with YAML front matter. A person or
  any tool reads them without SE.
- **Git:** one commit per record, message `decision D-<n>: <title>`, `change request CR-<n>: <title>` or
  `close CR-<n>: <title>`, trailer `SE-Record: <id>`.

## Red

Each test failed on the stub, which answered "not built" for every call:

```
--- FAIL: TestDecisionKeepsOptionsAndReason (0.00s)
    records_test.go:83: Decide: not built
--- FAIL: TestDroppedRequestClosedNotDeleted (0.00s)
    records_test.go:114: Request: {ID: Path: Commit: Note:}, not built; want CR-1
--- FAIL: TestOtherChangesUntouched (0.00s)
    records_test.go:145: Request: not built
--- FAIL: TestNextNumber (0.00s)
    records_test.go:167: Decide: {ID: Path: Commit: Note:}, not built; want D-4
--- FAIL: TestOnDefaultBranchWrittenNotCommitted (0.00s)
    records_test.go:184: Decide: not built
--- FAIL: TestBadRecordsRefused (0.00s)
    records_test.go:211: got not built; want a refusal with cause, expectation and remedy (Q5)
--- FAIL: TestDecisionCannotBeClosed (0.00s)
    records_test.go:240: not built
--- FAIL: TestReplacesNamesTheOld (0.00s)
    records_test.go:256: not built
--- FAIL: TestClaimedNumberSkipped (0.00s)
    records_test.go:285: Decide: {ID: Path: Commit: Note:}, not built; want D-5
```

## Design output

Outcome: Every decision and late idea is in the project at once, with its reason, and survives a crash.
**Partly reached.** For the functions it holds: a decision or a change request is one file, committed alone at once on a work
branch. It is not reached for the person yet: no command calls the functions. The process package that owns the
step's end must call them.

For the person:

- SE writes a decision as `docs/decisions/D-<n>.md` with the options, the choice and the reason, and commits it
  alone at once. A late idea is `docs/changes/CR-<n>.md`, state open.
- A dropped idea is closed with its reason; the file stays. A decision is never closed: a new one names it in
  `replaces`.
- I also refuse a choice that no option names. The design input did not say this; a record with such a choice
  would not keep its own options.
- Removed: the old `se decide` command. It wrote a decision with options but with no choice and no reason.

### What was built

- `se/internal/vc/records.go`: `Decide`, `Request`, `Close`, `ReadDecision`, the `Claims` port and the
  `Workspace`. Front matter through `gopkg.in/yaml.v3`, which the module has already.
- `se/internal/vc/records_test.go`: V-1 to V-8 as planned, on the Git, files and claims fakes.
- Storage stays behind the ports: the records reach files only through `sio.Files` and Git only through
  `sio.VersionControl`. A move of the stores (the dependency review) changes the adapters, not this code.

### Different from the design input

- R1: the owner the files are written as comes with each call (`Workspace.By`). The owner table still gives
  `docs/decisions/` to E3 Guidance and `docs/changes/` to E2; the caller passes its owner.
- R8: a choice that no option names is refused, and a `replaces` that names no existing decision is refused.
- R5: with no hub (`Claims` nil) the number is not claimed. The adapter to the hub's claims is not built here:
  the hub has no resource claims yet (only the start claim of HUB1.2).

### Removed (DEC-U52)

- `se decide`: `se/internal/guidance/decide.go` and its test, its entries in `app.go` and `old.go`, and its
  foreign writer test row. Also its line in the agent guide `agents/se.md`. The old-tools register says where it went.
- The cases `S2.r3` and `S8.r1` in `se/tests/cases/`, which ran `se decide`. V-1 now checks their claims: a
  decision is in the repository with its options, as plain Markdown with front matter.
- Not removed: `se change add|drop|suspects|gates` (`se/internal/state/change.go`). Its suspects and gates read
  the old change format and are not ported here. CK2.6 routes change requests and removes `se change`, with CK2.5
  (suspects) and PS5.4 (delta reviews) as the new homes of suspects and gates.

### Findings for later packages

- The process package that calls these functions must own `docs/decisions/` and `docs/changes/` in
  `files.Default()`, or pass the owner the table names.
- The hub needs resource claims (DEC-U46) with an adapter to `vc.Claims`; until then two worktrees on one
  machine can take the same number.
- `state.Checkpoint` still names `docs/decisions/` as a guidance element file that any checkpoint takes.

