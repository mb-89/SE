---
id: CK1.3
title: Monitors in the daemon
group: CK1
serves: [F10.a, DEC-8d]
in: [CK1.1, IT1.1]
where: [se/internal/checks/monitor.go]
estimate_min: 300
---
# CK1.3 Monitors in the daemon

Bottom line: the Checks rules run as monitors on each change of an item and on each new commit, and publish one
open set `findings/checks`. Every rule of the old check path moves into the monitors' one rule list. The old path
(the check after a tool call, and the old rule runner) is removed.

For the person:

- SE's checks run by themselves in the background while you work, with no agent turn: each change on disk, by the
  agent, a shell command, your editor or anything else, is checked within seconds (DEC-8d: a watcher in the daemon).
- The open findings are kept current as one list. The agent, the status bar and the pages read that list; a
  finding reaches the agent within a minute (F10.a), with its severity, cause, expectation, remedy and why.
- No grandfathering (your note at bless): the nine rules of the old check path move into the monitors' rule list,
  and the old path is removed. `se check` and the release check run the same rule list; there is no second one.
- The check after each tool call is removed. Until the hub hosts the Checks module (HUB1.4), checks run through
  `se check`, the release, and the monitor in tests only. This is the risk taken.
- Rules that read code, contracts or the trace run when a new commit appears, not on every save.
- If a rule itself fails, that is a critical finding ("SE's checks are not in force for this rule"), never silence.
- Rejected: a check after each tool call only (DEC-8d: it misses changes made outside the agent).

## Changes at bless

The person blessed with changes: "we dont grandfather in. once the system works, port over and remove the old".

- B1. The design input left out "porting the 17 old checks". Now the monitors take every rule that the old check
  path ran: `des-004`, `se-002`, `doc-001`, `doc-003`, `tpl-001`, `mod-001`, `tst-002`, `tst-003`, `trc-001`. Each
  is ported to the one shape (`msg.Finding`, CK1.1) and reads the tree through a read-only view, not `sio.IO`.
- B2. Removed once the monitor tests pass: `checks.After` (the check after a tool call), the old runner
  (`fileRules`, `checkFile`, `paths`, `prose`), the old rule functions on `sio.IO`, the settings `rule.<id>.on` and
  `rule.<id>.level` of the nine rules (now `finding.<rule>` of CK1.1 K5), and `E7.io_stale` (the old call of
  `tst-003`).
- B3. `se check` and the release check call the monitors' rule list over the working tree (one code path, M8).
  They keep using `.se/findings.json` as their store: that file is also written by the rules that are not checks
  (`se-003`, `se-006`, `tst-001` and others). CK1 D2 removes it with the verdict (CK1.2).
- B4. The 17 old rules are not all checks. The eight that are raised outside the check path (`se-001`, `se-003`,
  `se-005`, `se-006`, `se-007`, `se-008`, `se-009`, `tst-001`) are not monitors; they stay with their raisers.

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Monitor run | the hub (module host, HUB1.4), on a change of a declared input | Go call `checks.Run(in Inputs, side Sidecar) (Outputs, Sidecar)` | `Inputs`: `Changed []msg.Item` (`items/changed`), `Settings []msg.Settings` (`settings/effective`), `Open []msg.Finding` (`findings/checks`), `Results []msg.Result` and `ResultsKnown` (`results/tests`), `Tick bool`, `Port sio.HubPort` (the capability of the ask) | `Outputs`: `Findings []msg.Finding`, `Write bool`; `Sidecar`: `Head string` |
| Head and tree | the monitor | NATS request `vc/read` | `msg.Request{kind: vc/read, args: {op: log, ref: HEAD}}`, `{op: files, ref: <head>}`, `{op: show, ref: <head>, path}` | `msg.Item`: `fields.log[0].id`, `fields.files`, `body` |
| Open set | the hub writes it for the monitor | value `findings/checks` (CK1.1 `Publish`) | | `msg.Finding`: `id`, `rule`, `severity`, `path`, `line`, `cause`, `expectation`, `remedy`, `link` |
| On demand | the person or the agent | CLI `se check <path>...`, `--changed`, `--all`, `--release` | paths | the count and one line per finding |
| Release | `se push release` | Go call `checks.Paths(x, chat, paths)` | paths of the release tree | findings, kept in `.se/findings.json` |

## Hub decision

Changed by DEC-U46. Checks is a module process, shared by the workspaces on its version, with no state (M1). The hub
asks the monitor once per workspace when a declared input changes, and pushes the inputs with the ask. The open set
is the value of `findings/checks` in the process model; the last head seen is in the sidecar (M2, M3). The tick is a
declared input, not a timer in the module (M3, M6). A rule fault is caught per rule, because a crash now stops
Checks for every workspace (M5). Tests O-8 and O-9 are new.

## What the package does

It runs the rules of Checks as monitors in the Checks module process (DEC-U46). Each new `items/changed` value
triggers the item rules for the changed items; the open findings are published as `findings/checks`. Tree rules
(code, contracts, trace, the Git boundary) run when the head commit moves.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| M1 | `checks.Run(in Inputs, side Sidecar) (Outputs, Sidecar)` in `se/internal/checks/monitor.go`: a pure function of one ask. The hub pushes the declared inputs and writes the `findings/checks` it gets back. Further files are read through the ask's port (`vc/read`). | DEC-8d; DEC-U46: no state in a module, no handle to a workspace. | A watcher of its own; the open set or the items in module memory. |
| M2 | On each `items/changed`, the item rules run over the changed items. Findings of a changed item replace its old ones from the same rules. An item with `fields.gone: true` is deleted: its findings go. | One rule list; cost grows with the change, not the project. | Rerun every rule over every item. |
| M3 | Tree rules run when the head moves. The monitor learns the head from `vc/read` (`op: log`) on each ask, and reads the committed tree through `vc/read` `files` and `show`. The last head seen is in the sidecar. | Code and contracts are not items; the boundary check reads committed files. | Run the tree rules on every save. |
| M4 | After each run the whole open set is the output; a run that changes nothing writes nothing (`Write` false). | CK1.1. Readers get one value. | One message per finding. |
| M5 | A rule that panics becomes one critical finding `checks.monitor@<rule>`; the other rules still run. | F10.b; one process serves many workspaces. | Stop the monitor; let a panic end the process. |
| M6 | "Within a minute": the monitor publishes in the ask that carries the change; a commit is seen at the next tick (30 s) at the latest. The test drives the inputs; no wall clock. | F10.a. | A sleep in the test. |
| M7 | `vc/write` is not called. Its contract rows are skipped. | Brief: no port the package does not call. | |
| M8 | One rule list, `Rules()`. Each rule has an id, a severity, an expectation, what it reads, and whether it is a tree rule. It reads files through `View` (read a path, list the paths). The monitor's view is `vc/read` at the head with the changed items on top; the view of `se check` is the working tree. | B1, B3: no second path. | Keep the old rules on `sio.IO` for the CLI: two copies of every rule. |
| M9 | The level of a rule is `finding.<rule>` of `settings/effective` (CK1.1 K5, `checks.Level`). The CLI reads the same keys from its settings layers. | CK1.1 K5; B2. | Keep `rule.<id>.level`. |
| M10 | `tst-003` reads `results/tests` (a declared input of Checks): a code file of an I/O module is stale when the value is known and no passing result of the module's suite is in it. Not known: the rule gives nothing. | The old rule called `E7.io_stale`; the new hub gives results as a value. | Keep the call: an old path. |
| M11 | The Git boundary rule (VC1.3) runs only in a tree that holds SE's Git port (`se/internal/io/git/`). | Its doors name SE's own files. | Run it in every project: every door would be a false finding. |
| M12 | Line numbers of item rules count from the item's body: an item of the hub has no front matter. | The hub's item has no front matter (DI1.1 does the same). | Read the working tree: the module has no files. |

## Ports and message types

- Gets `items/changed` (`item`), `settings/effective` (`settings`), `results/tests` (`result`), the current
  `findings/checks` and the tick as declared inputs; gives `findings/checks` (`finding`), which the hub writes.
- Calls `vc/read` (`request` → `item`). The sidecar holds the last head per workspace.
- Types: `msg.Item`, `msg.Settings`, `msg.Result`, `msg.Finding`, `msg.Request`.

## Tests

Contract (`se/internal/checks/monitor_contract_test.go`, instance `checks`): C-1 `vc/read` sends within assume;
C-2 the answer of example "the remotes" does not fail the run. `vc/write`: skipped (M7).

Element (`se/internal/checks/monitor_test.go`, a fake host with the sidecar and the tick):

- O-1 `TestSeededBreachReportedWithoutATurn` (the card): an `items/changed` with the plan linking a missing file
  gives `doc-001@docs/plan.md:14` in the output of the same ask; no other call than `vc/read` is made.
- O-2 `TestFixRemovesFinding`: the next `items/changed` with the link fixed removes it.
- O-3 `TestDeletedItemDropsItsFindings`.
- O-4 `TestTreeRuleOnNewHead`: a new head runs the tree rules once; the same head does not.
- O-5 `TestRuleFailureIsCritical`: a failing rule gives one critical; the link rule still reports.
- O-6 `TestNoChangeNoWrite`.
- O-7 `TestLevelFromSettings`: a lowered level shows in the output; `off` drops the rule.
- O-8 `TestSameFindingsAfterRestart`: the same changes, with the host restarted between them, give equal outputs;
  the tree rule does not run twice for the same head.
- O-9 `TestTwoWorkspacesDoNotMix`.
- O-10 `TestEveryPortedRuleReports` (B1): each of the nine ported rules reports on a planted sample, in the shape.
- O-11 `TestOldPathIsGone` (B2): the post-tool hook gives no check finding; the old settings keys are gone.
- O-12 `TestCheckCommandUsesTheRuleList` (B3): `se check` on a planted file gives the finding of `Rules()`.
