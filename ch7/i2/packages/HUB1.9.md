---
id: HUB1.9
title: Machine-wide findings of the hub daemon
group: HUB1
kind: feature
serves: [DEC-U81, ER1]
in: [AB1.5, PS3.7]
where: [se/internal/hub/, ch6/i2/contracts/contracts.cue, se/internal/work/, se/internal/agent/doors/]
estimate_min: 120
---
# HUB1.9 Machine-wide findings of the hub daemon

Outcome: when the hub daemon has a problem that belongs to the machine, such as a taken port, the person sees it as
a critical finding with its remedy where findings already show: the status band's C count and `se status C`.

Bottom line: the daemon keeps its machine findings in memory and writes them as a new value, `findings/hub`, into
every workspace it opens. The readers of findings read it like the other four. `refusals.json` goes. One fix of
PS3.7's `Host.Each` comes with it: a workspace also opens when a client registers it, not only at a hook event.

## For the person

1. **What you see:** start SE while another program holds its port: the band shows a red C count, and `se status C`
   says `hub.port.taken` with the remedy `RUNME setup install --new-port`.
2. **Main choice: one value per workspace, written by the daemon.** Rejected: a value in a "machine account" that
   every reader would have to open besides its workspace; and the file `refusals.json`, which nothing shows.
3. **Contract change (decision P1):** `findings/hub` is a new name in the catalog (MOD1 D1). It joins the family
   `findings/*` that MOD1.4 makes; until then, the three readers list it as a fifth name.
4. **Who writes it:** the hub itself, which is core (MOD1 D2). DEC-U88 holds: the hub names no module.

## What the package does

Today a taken port at the daemon's start goes to `refusals.json` in the runtime folder (AB1.5 H7). The person never
opens that file. Worse, with the port taken no hook reaches the daemon, so no workspace opens through a hook.

After this package, `Host.Refuse` (AB1.5) adds the refusal to the daemon's machine findings, as a finding with ID,
severity `critical`, cause, expectation and remedy (ER1). A hub part writes the list as `findings/hub` into each
workspace bus, through `Host.Each`, and writes it again when the list changes. `Host.Each` also runs its starters
for a workspace that a client registers (`se status`, `se mcp`), so the finding reaches the project even when no
hook gets through. The work module counts it in the C count of `work/state`, as it counts the other findings.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| F1 | A new value `findings/hub`, type `finding`, `many: set`, key `id`, default not known, writer the hub. Contract change. | The same shape as the other four; MOD1.4's family takes it in with no change. | A field in `work/state`: the work module would own a hub fact. |
| F2 | `Host.Refuse(*msg.Refusal)` becomes `Host.Finding(msg.Finding)`: the daemon keeps the list in memory, keyed by ID; the same ID replaces the old entry. `Host.Clear(id)` removes one. | Findings, not refusals: the daemon runs on. | Keep `Refuse` and convert: two words for one thing. |
| F3 | The daemon's own part writes `findings/hub` in each workspace bus at open and after each change. | Each workspace has its own account; the value must be in it. | A read through the hub at each reader: the readers would need a second port. |
| F4 | `Host.Each` starters also run for a workspace that a client registers. The daemon then opens its own bus for that workspace, once. | With the port taken no hook arrives (the card's test). PS3.7's design said so; the build covered hook-opened workspaces only. | A bus for every workspace in the book at start: most are not in use. |
| F5 | `refusals.json` and `RefusalsFile` go. | DEC-U52; nothing reads the file. | Keep it as a second record. |
| F6 | The readers `work/module.go`, `work/state/writer.go` and `agent/doors/compact.go` add `findings/hub` to their lists. MOD1.4 later replaces the lists with the family. | Smallest change before MOD1.4. | Wait for MOD1.4. |
| F7 | `hub.port.taken` keeps its ID from `localdoor` and its remedy `RUNME setup install --new-port`; severity `critical`. | DEC-U81, ER1. | |

## Interfaces

| Way | Who calls | Through what | Messages |
|---|---|---|---|
| A machine finding | a part of the daemon (the local door) | Go: `hub.Host.Finding(msg.Finding)`, `hub.Host.Clear(id)` | `finding`: id, rule, severity, cause, expectation, remedy |
| The value | the hub writes; the work module, the agent doors and the pages read | hub value `findings/hub`, in each workspace account | a set of `finding`, key `id` |
| The count | the person reads | the status band's C slot; `se status C` | the C count includes `findings/hub` |

## Tests

- T1 `TestPortTakenIsAFinding` (`hub`): a part reports `hub.port.taken`; a workspace opened before and one opened
  after both hold it in `findings/hub`.
- T2 `TestRegisterOpensTheWorkspace` (`hub`): a client's register runs the `Each` starters for its workspace once;
  a second register runs nothing.
- T3 `TestClearRemoves` (`hub`): `Clear` removes the finding from every open workspace.
- T4 `TestCCountHasHubFindings` (`work`): `work/state`'s C count counts a critical in `findings/hub`.
- Real R1 (`SE_REAL=1`, card): a test program holds the port of `hook.json`; the daemon starts; `se status C` in the
  project shows `hub.port.taken` with its remedy.

## Open

- P1: `findings/hub`, a contract change. → mb-89/SE#2728
- F4 also changes PS3.7's sentinel and AB5.4's band start: they now start for registered workspaces too, which is
  what PS3.7's design input said. → no issue: done here
- MOD1.4's family `findings/*` replaces the reader lists of F6. → mb-89/SE#2752 (MOD1.4)

## Red

- T1 to T3 do not compile on the old code: `Host.Finding`, `Host.Clear` and the register opening do not exist.
- With `opens()` and the write of `findings/hub` emptied, T1, T2 and T3 fail.
- R1 on the old daemon: the taken port goes to `refusals.json`, and `se status C` shows `C00`.

## Design output

### For the person

1. A taken port of the local door is now a critical finding, `hub.port.taken`, with the remedy
   `RUNME setup install --new-port`. The band's C count and `se status C` count it.
2. `se status C` shows the count, not the finding's text. It shows only counts for every kind today.
   → new card: se status lists the items of I, W, E and C.
3. A workspace now opens in the daemon when a client registers it, also when no hook gets through.
4. `refusals.json` is gone.

### What was built

- `se/internal/hub/parts.go`:
  - `Host.Finding(msg.Finding)` and `Host.Clear(id)` replace `Host.Refuse`.
  - `findings` keeps the machine findings by ID. Its starter writes them into each workspace that opens. A change
    writes them into every open workspace.
  - `opens()` opens the workspace of a client's register when the ask names its top folder.
  - `partHost.open` lets a test give the bus; the daemon dials its own.
- `se/internal/hub/start.go`, `route.go`: the register ask names the top folder (`top`) when `OpenSE` knows it.
- `se/internal/hub/daemon.go`: the part host starts before the register subscription; `RefusalsFile` is removed.
- `se/cmd/se/door.go`: `machineFinding()` turns the door's refusal into a critical finding.
- Contracts:
  - `ports.yaml`, `wiring.yaml` (both copies): the instance `hub`, element Hub, with `findings: out finding` and
    the outside thing `local-door`.
  - `se/internal/hub/examples.cue`: the example of the member `findings/hub`.
  - `ch6/i2/contracts/contracts.cue`: the value `findings/hub` in the chapter 6 record. The readers' lists there
    add it.
  - `contracts.md`, `cases.json` and `verification.md` are written again.
- Tests: T1 to T3 in `hub/parts_test.go`, T4 in `work/state/hubfindings_test.go`, R1 in
  `cmd/se/hubfindings_real_test.go`.

### Differences from the design input

- F6 needed no reader change. MOD1.4 already gave the readers the family `findings/*`, and `findings/hub` is a member.
- The catalog `se/internal/msg/contracts.cue` gets no new name, only the family's `holds` text. A member needs a
  writer in the wiring, so the instance `hub` is new.
- R1 runs `se next` before `se status C`: only the Work module writes `work/state`. It checks `C01`, not the ID.
- R1 uses its own `XDG_RUNTIME_DIR`, `XDG_CONFIG_HOME` and `HOME`. With `SE_HUB_DIR` the door takes a random port,
  so no port can be taken.

### Findings

- `se status C` (and every count) shows no items: "work/state holds only the counts". The card's "says
  hub.port.taken with the remedy" is not met. → new card: se status lists the items of I, W, E and C
- With no `se next` or `se mcp`, nothing writes `work/state`, so C stays "?". → mb-89/SE#2734 (AB5.6, writers for
  the band's counts)
- A taken port is found only at the daemon's start; nothing clears the finding when the port frees. The daemon must
  start again. → no issue: `Host.Clear` exists; a retry of the door is a new feature, not asked
- contracts63.py still shows the error "forge has 2 owning I/O modules". → mb-89/SE#2767 (MSG1.9)

### Decided without a person

- The writer is a new instance `hub` with the outside thing `local-door`. The door `localdoor` now leads to it too.
  `harness` stays with the agent, so no outside thing gets two owners.
- In the contract import check, the instance `hub` maps to no element package: the real-hub rule covers it.
- In `ch6/i2/packages.yaml`, AB1.5 now owns `findings/hub`. AB1.5 made the door and its refusals; verify65 needs an
  owner for each name.
- An empty `findings/hub` is written at each open: "the machine has no finding", not "not known".

### Time

estimate_min: 120 (my guess at design time). I did not measure the time.
