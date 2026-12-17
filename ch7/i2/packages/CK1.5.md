---
id: CK1.5
title: Findings in the process model
group: CK1
kind: port
serves: [DEC-U57, Q5.a]
in: [HUB1.5, CK1.1]
do: "Keep findings as process model values that the language server and the status band watch; port, then delete the in-memory store."
out: findings in the process model
where: [se/internal/checks/]
test: "a finding outlives its writer; a watcher sees it once"
estimate_min: 70
---
# CK1.5 Findings in the process model

Outcome: the language server, the status band or an agent can watch the open findings and hear of each new,
changed or closed finding once, and every part of SE reads the same open findings from the hub.

## For the person

1. Findings have one home: the four contract values `findings/checks`, `findings/items`, `findings/process` and
   `findings/install`, which are in HUB1.5's process model already. The old file `.se/findings.json` and its
   code are ported to them and deleted (DEC-U52).
2. A watcher gets one call per finding that is new, changed or closed, not the whole list at each write.
3. Main choice: one key per value (a set keyed by id), as the contracts say. Rejected: a new process model value per
   finding. It would be a second home beside the contract values, and `contracts.cue` does not change here.
4. **Risk you accept:** findings live in memory, like every hub value (DEC-U73). After a hub stop the findings read
   "?" (the contract default) until the checks run again. Today `.se/findings.json` keeps them across a reboot.
5. **Note on the card:** "the in-memory store" was HUB1.2's held map; HUB1.5 deleted it. The store left to delete
   is the file.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| F1 | `Apply`, `Open`, `ReportFinding`, `Resolve`, `Blocking`, `Critical`, `se findings` and the MCP calls `E6.*` read and write `findings/checks` through the port, not `.se/findings.json`. | One home (For the person 1). The port is how every element reaches the hub. | Keep the file beside the value: two homes drift. |
| F2 | A write is read, merge by id, `Publish`. A closed finding is removed from the set. | `findings/checks` is a set keyed by id (contract). `Publish` already checks the shape (CK1.1). | A key per finding (For the person 3). |
| F3 | Writes of the set go through one writer: the checks instance. Other callers (`testsel`, `land`, `app`) call the checks' `Apply`, which writes through the checks port. | The wiring allows one writer per value (HUB1.2). | Let each caller write: the bus refuses a second writer. |
| F4 | `checks.Watch(port, name, fn func(Change))` watches one findings value and gives `Change{ID, Finding, Closed}` for each id whose entry differs from the last seen set. The first set it sees counts as the start, with no calls. | The card: a watcher sees it once. The value watch of HUB1.5 gives the whole set on each write; the diff lives in one place. | Each watcher diffs on its own: four copies of one rule. |
| F5 | The read of an `Unknown` value (no writer since the hub start) gives `Open` an empty list with `Known` false. `se findings` shows "?", the status band "?". | The contract: "shown as ?, never as no findings". | An empty list as "no findings": a lie after a hub stop. |
| F6 | `.se/findings.json`, `findingsFile`, `open`, `parse`, `change`, `keep` and the format string are deleted. No reader of the old file (DEC-U66). | DEC-U52, DEC-U66. | A one-time import of the old file. |

## Interfaces

- **Checks, tests, land, app → checks (signatures kept, port added).** Who: the checks element and the code that
  reports findings. Through: Go calls in `se/internal/checks`; each now takes the checks port.
  - `Apply(port, findings)`, `Resolve(port, rule, path)`, `Open(port) (Open{Findings, Known}, error)`,
    `Blocking(port, files, changed) (Report, error)`.
- **Agent → checks (unchanged).** Who: an agent. Through: MCP tools `E6.report_finding`, `E6.resolve_finding`,
  `E6.open_findings` and the command `se findings`. Request and answer shapes stay; `open_findings` adds
  `known: false` when the value is unknown.
- **Checks → hub.** Who: the checks instance. Through: `HubPort.Write("findings/checks", …)`, the value's key in
  `values_<workspace>` (HUB1.5). Message type `finding`: `id, rule, severity, path, line, cause, expectation, remedy,
  link`.
- **Language server, status band, agent → checks (new).** Through: `checks.Watch(port, name, fn)`;
  `Change{ID string, Finding msg.Finding, Closed bool}`.
- **Removed.** The file `.se/findings.json` in the project.

## Tests

On the fake hub; with `SE_REAL=1` on the real hub. In memory, fake clock.

- F-T1 `a finding outlives its writer` (card): the checks instance applies a finding and closes its bus; a new bus
  reads it in `Open`.
- F-T2 `a watcher sees it once` (card): a watch; one new finding gives one `Change`; writing the same set again gives
  none; a resolve gives one `Closed`.
- F-T3 `an unknown value reads as ?`: before any write, `Open` gives `Known` false and `se findings` prints "?".
- F-T4 `Blocking reads the value`: a critical finding on another file blocks a push, as before.
- F-T5 `no findings file is written`: the fake files stay without `.se/findings.json`.
- Changed: the tests of `findings_test.go` run on the fake hub port instead of the fake files.

## Open

1. **Findings after a hub stop (For the person 4).** If the person wants findings to survive a reboot, a marked
   value (DEC-U74) is the later way.
2. **`ch7/i2/packages/DEP1.md` does not exist.** I used `ch5/i2/dependency-use.md`, point 3.

## Red

Each test failed on the old file store before the build:

- F-T1: `findings_kv_test.go:52: after the writer closed: {Findings:[] Known:true} <nil>` (another project tree reads no finding: the file held it, not the hub).
- F-T2: `findings_kv_test.go:67: not built` (`Watch` was a stub).
- F-T3: `findings_kv_test.go:101: before a write: {Findings:[] Known:true} <nil>; want unknown` (the file has no "unknown").
- F-T4: green before and after. It keeps the old behaviour: a critical finding on another file blocks a push.
- F-T5: `findings_kv_test.go:128: .se/findings.json is written`.

## Design output

Outcome reached: the language server, the status band or an agent can watch the open findings. Each hears of each
new, changed or closed finding once. Every part of SE reads the same open findings from the hub.

### For the person

1. **Done as blessed.** The open findings live only in the hub value `findings/checks`. The file `.se/findings.json`
   and its code are deleted. A watcher gets one call per new, changed or closed finding.
2. **Risk you accept (as blessed):** after a hub stop, `se findings --open` shows `? open` until a check runs again.
3. **New risk:** every command that writes the op log now opens the hub, also `se hook pre`. The op log reads the
   open se-003 findings for its gap lines. HUB1.2's test kept hooks off the hub; I relaxed it for hooks only.
   DEC-U84 sends every hook to the daemon anyway.
4. **Small hub change:** the writer of a value may now read and watch its own value. The checks must read the set
   to merge into it. Before, only the readers in `wiring.yaml` could read.

### What was built

- `se/internal/checks/findings.go`: `Apply`, `Resolve`, `ReportFinding`, `Blocking`, `Critical`, `Gone`, the command
  `se findings` and the calls `E6.*` read and write `findings/checks` through the port of the instance `checks`.
  A write is a read, a merge by id and a `Publish` (F2). A closed finding leaves the set.
- `Open(x)` gives `OpenFindings{Findings, Known}` (F5). `Watch(port, name, fn)` gives `Change{ID, Finding, Closed}`
  (F4).
- `se/internal/hub/route.go`: a value's writer may read and watch its value (For the person 4).
- `se/internal/io/files/files.go`, `checks/formats.json`: `.se/findings.json` is gone from the owner table, the
  local paths and the format table. `.se/findings` stays in the owner table as the name of a lock only.
- Tests: `findings_kv_test.go` (F-T1 to F-T5). The old tests of checks, app, push and release, testsel, files,
  git and the case tables now read the hub, not the file.

### How it differs from the design input

- **Signatures keep `x sio.IO`** and open the port from `x.Hub`. The design input said each call takes the port. The
  callers already pass `x`, and the hub is in it. Fewer changes, same single writer.
- **Writes are serial through the lock of the files module** on the name `.se/findings`. The lock file is in the
  system temp folder, so no file is written in the project. It also serialises writers in other processes. A
  mutex at package level was refused by `TestNoGlobalState`.
- **A rule with no expectation is refused** by `ReportFinding` and `Apply` (the shape of CK1.1). The old test used
  `se-004`, which has no expectation now; it uses `se-008`.
- **`E6.open_findings` still answers a plain list.** Its callers (learn, state) read a list. With an unknown value
  it answers an empty list; `se findings` shows `?`.
- **`Watch` reads the set at the call as its start.** A write that comes during the start read gives no second call.
- **No hub, no findings.** A test world with no hub keeps nothing and reads `Known` false. The app, push and release,
  testsel and case-runner worlds now get a hub on the fake machine.
- **Case tables:** a files want `.se/findings.json` is now `{hub}/findings/checks`. The memory door shows the open
  findings there as JSON; the real door shows `se findings --open`. Seven cases that may change `.se` may now
  also change `{hub}`.

### Findings for later packages

1. **Compare-and-set for sets.** The hub keeps a revision of each value, but the port has no "write if unchanged". The lock of
   the files module works on one machine only. A shared hub needs a conditional write.
2. **The op log reads findings on each line** (learn, `unwritten`). That is why each logged command opens the hub.
   The op log rebuild should keep its own gap marker.
3. **The real door of the case runner** calls the elements in process with no hub. An `api` case that keeps a
   finding keeps nothing there. Not run here: those cases run only with the real door.
4. **`se-004` has no expectation** in `expectations()`, but older text names it. Remove the mentions or add the
   line.
5. The new errors have no ID yet (DEC-U81). The refusal shape has no ID field; that is a contract change.

### Time

- **Work:** 55 minutes: the port, the watch, the five tests and the move of the old tests.
- **Overhead:** 15 minutes: reading in, records, merging the base, the full check runs and this report.
- **Lost:** 15 minutes. The new `Open` signature broke many tests one by one. The package-level mutex was refused.
  The case tables failed late on "unchanged".
