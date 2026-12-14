---
id: CK1.3
title: Monitors in the daemon
group: CK1
serves: [F10.a, DEC-8d]
in: [CK1.1, IT1.1]
where: [se/internal/checks/monitor.go]
---
# CK1.3 Monitors in the daemon

For the person:

- SE's checks run by themselves in the background while you work, with no agent turn: each change on disk, by the
  agent, a shell command, your editor or anything else, is checked within seconds (DEC-8d: a watcher in the daemon).
- The open findings are kept current as one list. The agent, the status bar and the pages read that list; a
  finding reaches the agent within a minute (F10.a), with its severity, cause, expectation, remedy and why.
- A check that reads the committed tree (the Git boundary check) runs when a commit lands, not on every save.
- If a monitor itself fails, that is a critical finding ("SE's own machinery is not in force"), never silence.
- Left out: how the agent shows a finding (the agent binding and the status bar), and porting the 17 old checks
  (each moves over later).
- Rejected: a check after each tool call only (DEC-8d: it misses changes made outside the agent).

## What the package does

It runs the item rules of Checks (CK1.2's list) as monitors in the hub process. Each new `items/changed` value
triggers the rules for the changed items; the open findings are published as `findings/checks` through CK1.1's
`Publish`. Rules that read the committed tree run when the head commit moves.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| M1 | `checks.Monitor` in `se/internal/checks/monitor.go`: started with the Checks element in the hub (DEC-U41: elements run in the hub, started on first use). It reads `items/changed` and `settings/effective` and writes `findings/checks`. | DEC-8d; the ports of Checks. The watcher is IT1.1/IT1.2's; Checks only reads its value. | A watcher of its own: a second watcher of the same files. |
| M2 | On each `items/changed`, the item rules run over the changed items against the items Checks holds (the same list as CK1.2's verdict, one code path). Findings of an item that changed again replace its old ones; findings of a deleted item go. | One rule list for the verdict and the monitors; the verdict and the list never disagree. | Rerun every rule over every item: cost grows with the project. |
| M3 | Tree rules (the Git boundary check of VC1.3): run when the head commit moves, read through `vc/read`. The monitor learns the head from `vc/read` (`op: log`) on each `items/changed` and on a clock tick of 30 s (the clock port). | The boundary check reads committed files, not the working tree. A commit changes no watched file of the items. | Run the tree rules on every save: 50 ms of reading each time for nothing. |
| M4 | Publish: after each run, `checks.Publish` writes the whole open set (CK1.1). A run that changes nothing writes nothing. | CK1.1's finding. Readers get one value, never a stream to merge. | One message per finding. |
| M5 | A rule that panics or errors becomes one critical finding `checks.monitor@<rule>` (cause the error, remedy "report it; SE's checks are not in force for this rule"); the other rules still run. | F10.b: when SE's machinery is not in force, it is a critical; never silent. | Stop the monitor: every check would go silent. |
| M6 | "Within a minute": the monitor publishes within one clock tick of a change (30 s at most; normally at once). The test drives a fake clock and the fake hub; no wall clock. | F10.a's budget, with room for the agent's next read. | A sleep in the test. |
| M7 | `vc/write` is not called: monitors never change the repository. Its three contract rows are skipped and named in the report. | Brief: no port the package does not call. | |

## Ports and message types

- Reads `items/changed` (`item`) and `settings/effective` (`settings`); writes `findings/checks` (`finding`).
- Calls `vc/read` (`request` → `item`). The clock port for the tick.
- Types: `msg.Item`, `msg.Settings`, `msg.Finding`, `msg.Request`.

## Tests

Contract (`se/internal/checks/monitor_contract_test.go`, instance `checks`): C-1, C-2 `vc/read` within assume and
its example's answer taken. `vc/write`: skipped (M7).

Element (`se/internal/checks/monitor_test.go`, fake hub, fake clock):

- O-1 `TestSeededBreachReportedWithoutATurn` (the card): an `items/changed` with the plan linking F99 gives a
  `findings/checks` value with `links.missing@docs/plan.md:14` before the next tick; no agent call is made.
- O-2 `TestFixRemovesFinding`: the next `items/changed` with the link fixed removes it.
- O-3 `TestDeletedItemDropsItsFindings`.
- O-4 `TestTreeRuleOnNewHead`: a new head from `vc/read` runs the boundary rule once; the same head does not.
- O-5 `TestRuleFailureIsCritical`: a failing rule gives one critical; the link rule still reports.
- O-6 `TestNoChangeNoWrite`.
- O-7 `TestLevelFromSettings`: a lowered level shows in the published finding.
