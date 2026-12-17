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
- MOD1.4's family `findings/*` replaces the reader lists of F6. → MOD1.4 (from MOD1-cards.md)
