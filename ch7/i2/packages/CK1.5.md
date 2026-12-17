---
id: CK1.5
title: Findings in KV
group: CK1
kind: port
serves: [DEC-U57, Q5.a]
in: [HUB1.5, CK1.1]
do: "Keep findings in a KV bucket that the language server and the status band watch; port, then delete the in-memory store."
out: findings in KV
where: [se/internal/checks/]
test: "a finding outlives its writer; a watcher sees it once"
estimate_min: 70
---
# CK1.5 Findings in KV

Outcome: the language server, the status band or an agent can watch the open findings and hear of each new,
changed or closed finding once, and every part of SE reads the same open findings from the hub.

## For the person

1. Findings have one home: the four contract values `findings/checks`, `findings/items`, `findings/process` and
   `findings/install`, which live in HUB1.5's key-value bucket already. The old file `.se/findings.json` and its
   code are ported to them and deleted (DEC-U52).
2. A watcher gets one call per finding that is new, changed or closed, not the whole list at each write.
3. Main choice: one key per value (a set keyed by id), as the contracts say. Rejected: a new bucket with one key per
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
