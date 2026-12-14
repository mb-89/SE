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

Outcome: a breach of a Checks rule, made by anyone and in any file, shows in the one list of open findings without an
agent turn, and every Checks rule takes part in that list.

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

The person blessed with changes: "we dont grandfather in. once the system works, port over and remove the old"
(recorded as DEC-U52).

- B1. The design input left out "porting the 17 old checks". Now the monitors take every rule that the old check
  path ran: `des-004`, `se-002`, `doc-001`, `doc-003`, `tpl-001`, `mod-001`, `tst-002`, `tst-003`, `trc-001`. Each
  is ported to the one shape (`msg.Finding`, CK1.1) and reads the tree through a read-only view, not `sio.IO`.
- B2. Removed once the monitor tests pass: `checks.After` (the check after a tool call), the old runner
  (`fileRules`, `checkFile`, `paths`, `prose`), the old rule functions on `sio.IO`, and the settings `rule.<id>.on`
  and `rule.<id>.level` of the nine rules (now `finding.<rule>` of CK1.1 K5).
- B3. `se check` and the release check call the monitors' rule list over the working tree (one code path, M8).
  They keep using `.se/findings.json` as their store: that file is also written by the rules that are not checks
  (`se-003`, `se-006`, `tst-001` and others). CK1 D2 removes it with the verdict (CK1.2). Under DEC-U52 this is a
  finding for CK1.2, not an exception.
- B4. The 17 old rules are not all checks. The eight that are raised outside the check path (`se-001`, `se-003`,
  `se-005`, `se-006`, `se-007`, `se-008`, `se-009`, `tst-001`) are not monitors; they stay with their raisers.

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Monitor run | the hub (module host, HUB1.4), on a change of a declared input or the tick | Go call `checks.Run(in Inputs, side Sidecar) (Outputs, Sidecar)` | `Inputs`: `Changed []msg.Item` (`items/changed`), `Settings []msg.Settings` (`settings/effective`), `Open []msg.Finding` (`findings/checks`), `Results []msg.Result` and `ResultsKnown` (`results/tests`), `Port sio.HubPort` (the capability of the ask), `Session` | `Outputs`: `Findings []msg.Finding`, `Write bool`; `Sidecar`: `Head string` |
| Settings | the person or the agent | CLI `se config set finding.<rule> <level or off>`, `/se-config` | key, value | the value in force and its source |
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
| M10 | `tst-003` asks a `Stale` function. In the monitor it reads `results/tests` (a declared input of Checks): stale when the value is known and no passing result of the module's suite is in it; not known: the rule gives nothing. In `se check` it asks `E7.io_stale`, where the results are today. | The new hub gives results as a value; until CK3.4 writes it, the results are in the test selection's store. | Read the old store from the monitor: the module has no files. |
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

## Red

Run on a stub: `Run` gave no output, `Rules()` was empty, `Level` gave the reported severity.

- C-1 `TestContractVcReadSendsWithinAssume`: `no vc/read ask`.
- C-2 `TestContractVcReadTakesTheRemotes`: `fakehub: the scripted call 1, vc/read, did not happen`.
- O-1: `no doc-001@docs/plan.md:14 in [] (write false)`.
- O-2: `after the fix: write false, []`.
- O-3: `after the delete: write false, []`.
- O-4: `first head: runs 0, [], sidecar {Head:}`.
- O-5: `no critical of the failing rule: []`.
- O-6: `the first ask wrote nothing`.
- O-7: `error: {... ID: Rule: Severity: ...}` (no finding).
- O-8: `tree runs 0 and 0; want 1 each`.
- O-9: `workspace a: []; want [des-004@a/contracts.json:1 doc-001@docs/a.md:14]`, and the same for b.
- O-10: `no finding of des-004 in []` and `des-004 is not in Rules()`, for each of the nine rules.
- O-11 `TestOldPathIsGone`: passed on the stub, for the wrong reason: an empty rule list has no keys to miss. It
  failed after the build for `finding.design-input` (a key per reported rule id, fixed by `reports()`). The app half
  (`TestNoCheckAfterAToolCall`) is the old `TestFindingsToTheAgent` turned round: on the old code the same event
  answered `1 finding ... des-004`.
- O-12: `the monitor: []`.

## Output

Outcome reached in the module, not yet in a running SE: `checks.Run` gives the open set on each change with every
Checks rule in it, but no host asks it until HUB1.4.

Bottom line: done. The monitors run the one rule list of Checks over each changed item and over the committed tree at
each new head, and give the open set `findings/checks`. The old check path is removed. `gofmt`, `go vet` and
`go test ./...` in `se/` pass.

For the person:

- What SE does now: the hub can ask `checks.Run` on each change; the nine old rules, the design input and design
  output checks and the Git boundary check run in it. A rule that fails is a critical finding.
- What was removed (your note): the check after a tool call (`checks.After`; the hook now only adds the affected
  tests), the old rule runner, the old rule functions, and the settings `rule.<id>.on` and `rule.<id>.level` of the
  nine rules. Their settings are now `finding.<rule>` (a level, or `off`).
- Risk: no check runs by itself until the hub hosts the Checks module (HUB1.4); until then `se check` and the
  release run the rules. The case S2.r3b (a breach reaches the agent in the tool call's answer) is marked to do; the
  package that brings `findings/checks` to the agent ports it.
- Risk: on this repository the old trace and contract rules (`trc-001`, `tst-002`, `des-004`) give 827 findings at
  the head, as `se check --all` does today. Once the monitor runs, the person sees them.

**Built.**

- `se/internal/checks/monitor.go`: `Inputs`, `Sidecar`, `Outputs`, `Run`, `MonitorRule`, the view of the committed
  tree through `vc/read` (`hubView`) and the view with the changed items on top (`overView`).
- `se/internal/checks/rulelist.go`: `View`, `Doc`, `Ctx`, `Hit`, `Rule`, `Rules()`, `Level` (back; cleanup1 had
  removed it for want of a caller), the per-rule recover, the id rule for two breaks at one place, the adapters of
  DI1.1, DI1.2 and VC1.3.
- Ported in place, to `func(Ctx, Doc) []Hit` on a `View`: `noUsers` (des-004), `noFormat` (se-002), `brokenLinks`
  (doc-001), `Prose` (doc-003), `templateGap` (tpl-001), `blockUse` (mod-001), `untested` (tst-002), `staleSuite`
  (tst-003), `untraced` (trc-001).
- `checks.Paths` (`se check`, the release) runs `Rules()` over the working tree and keeps the findings in
  `.se/findings.json` as before. `app.afterTool` replaces `checks.After` for the affected tests.
- Tests: `monitor_test.go` (O-1 to O-12), `monitor_contract_test.go` (C-1, C-2); the old tests of the rules run
  through `Paths`; `app_test.go` `TestNoCheckAfterAToolCall`.
- The settings rename in the old tests and cases (`tests/cases/*.json`), in `learn/retro.go` (a rule is off when its
  switch key is `false` or `off`) and in the prose review agent's text.

**Removed.** `checks.After`, `fileRules`, the type `rule`, `checkFile`, `paths`, `prose` (and with it the closing of
Vale's old `se-001` findings), `toolRule`, `isDir`, the `sio.IO` forms of the nine rule functions, the nine rules'
entries in `levels()` and `expectations()` (their expectations are in `Rules()`), and the tests of the removed
code: `TestAfterSkipsTreeRules`, `TestAfterRunsProse`, `TestProseClosesToolFinding`, `TestAfterAbsolutePath`, and the
two post-tool events of the guard's op log test.

**How it differs from the design input.**

- No `Tick` field: the tick only makes the hub ask; every ask reads the head.
- `E7.io_stale` stays: `se check` asks it for `tst-003` until `results/tests` has a writer (M10).
- The rules that read the whole tree at once (the Git boundary) run in the monitor only, not in `se check`.
- After an ask with a new setting, open findings of the simple rules take the new level at once; the findings of
  the whole checks (DI1.1, DI1.2, VC1.3) take it at their next run.
- One smoke run on this repository through the real `vc` element: 837 `vc/read` calls, 0.7 s, no rule failed, no
  boundary finding.

**Findings for later packages.**

- IT1.2 (items/changed): a deleted item is not written today. The monitor reads an item with `fields.gone: true` as
  deleted (M2). Items without a template are not written either, so plain Markdown files reach no item rule.
- HUB1.4 (module host): call `checks.Run` per workspace with the declared inputs, keep `Sidecar` per workspace and
  module, write `Outputs.Findings` to `findings/checks` when `Write` is true, and ask at each 30 s tick.
- CK1.2 (push verdict): use `Rules()` and the same `Rule.run`; its whole-tree load at start can be a `View`.
- CK2.1 (trace): plug in as a tree rule (`Reads: nil`, `Full`) so its findings merge into the open set; `trc-001` is
  the old trace rule and should go when CK2.1 lands.
- CK4.1 (Vale): replace the `doc-003` rule's `Find` with `vale.Check.Run`; the monitor runs rules one at a time.
- CK3.4: when `results/tests` has a writer, the CLI's `E7.io_stale` can go.
- Item rules count lines from the item's body (M12): the hub's item has no front matter. A line count of the front
  matter in the item would give file lines.
- Each tree run reads every file the tree rules read through `vc/read show`, one call per file. A `vc/read` op that
  gives many files at once would cut the calls.

## Open

1. **The deletion signal (M2).** Provisional: `fields.gone: true` on an item of `items/changed`. Question: is that
   the contract, or should `items/changed` name deleted paths another way?
2. **The 827 findings on this repository.** The old trace and contract rules read conventions (`traces:` and
   `serves:` comment lines, `contracts.json` users) that the new code does not follow. Question: switch them off in
   this project (`finding.trc-001 off`), or wait for CK2 to replace them?
