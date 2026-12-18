---
id: MOD1.9.2
title: Module host
group: MOD1.9
kind: port
serves: [DEC-U88, MOD1 D2, MOD1 P12, HUB1.4]
in: [MOD1.9.1, MOD1.8]
where: [se/internal/module/, se/internal/hub/, se/cmd/se/, se/cmd/se-hub/]
estimate_min: 360
---
# MOD1.9.2 Module host

Outcome: the daemon's module parts run in their own process, the module host, which `se-hub` starts; the real
tests of the daemon (PS3.7, AB5.4, AB5.9, HUB1.11) pass with the parts there.

Bottom line: today a part gets `hub.Host` inside the daemon: a bus into each workspace through the daemon's own
connection, a call when a workspace opens (`Each`), the session hold, the touch and the machine findings. The
module SDK of HUB1.4 gives a module program much less: it answers requests in its own account and reaches no
workspace. A part needs to read, write and watch values and to call and answer requests in each workspace. So this
card first decides how a module process gets a port into each workspace. The rest follows: `module.Host` is
`hub.Host` moved into the SDK, `Run(h module.Host)` is each module's entry point (the comment on mb-89/SE#2784), the
host program `se modules <module>...` runs them, and `se-hub` starts it from the plan. The estimate grows from MOD1.9's
share to 360 minutes. Two points need you: P1 and P2.

## For the person

1. **P1 How a module process reaches a workspace.** **Recommended:** the hub forwards. The module host stays in its
   own account. The hub serves, in that account, the subjects `host.<op>.<workspace>` for read, write, watch,
   call and answer, and a stream `host.workspaces` that names each workspace it opens. The hub does each operation
   on the workspace's bus as the module's instance, with the same checks as today. HUB1.4's rule "a module
   reaches no workspace account" holds. Rejected: give the module host each workspace's token; a module could then
   act as any instance of that workspace.
2. **P2 One host for the built-in modules.** As MOD1.9 P2 decided: one process `se modules`, started by `se-hub`
   with the plan's modules that have a part. A module with no part (most of them) starts nothing. Rejected: one
   process per module now.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| H1 | `module.Host` has the fields of today's `hub.Host`: `Workspace`, `Touch`, `Finding`, `Clear`, `Session`, `Each`. In the daemon it is built from the daemon itself; in the module host, from the forwarded subjects of P1. | One part runs in either place; a test runs it in memory. | Two kinds of host. |
| H2 | Each module with a part gives `Run(h module.Host) (stop func(), err error)` in its main package. This card moves background (Checks), queue (Work) and documents (sedoc); MOD1.12 moves the door, the band's beat and the sentinel. | The comment on mb-89/SE#2784. | |
| H3 | `se-hub` starts `se modules <names>` through `Procs` (HUB1.4 S17) when the plan has a module with a part, and stops it with the daemon. | MOD1 D2. | |
| H4 | `se hub` (the old daemon with parts) stays until MOD1.12 has moved the last three parts; then `se` starts `se-hub`. | No session loses its sentinel between the cards. | |

## Tests

- T1 `TestForwardedPortActsAsTheInstance`: through the forwarded subjects, a module writes its value, reads,
  watches and calls in a workspace, and is refused a name its ports do not bind, as on the daemon's bus.
- T2 `TestHostRunsPartsOutside`: in memory, background, queue and documents run through `module.Host` from the
  forwarded subjects and do what they do in the daemon today (their existing tests, run both ways).
- T3 (card): the real tests of the daemon pass with the three parts in the module host.

## Open

- P1, P2 above.

## Red

- T1: with the forwarded watch turned off (no event published), the watch got no write.
- The test of the integrator: with the module host's token granted to the workspace's account, the test failed.
  The part got no workspace, because the hub serves the host subjects only in the host's own account.
- T2: each of the three part tests failed in the module host while the forwarder answered no operation.
- T3: the first real run failed. `se modules` never started: the hub gave it the version `1`, and the module
  SDK's micro service needs a semantic version. With `1.0.0` it starts.

## Design output

### For the person

- Outcome reached. The real tests of the daemon pass with the three parts in the module host. They cover the
  sentinel (PS3.7), the band (AB5.9), the open session (HUB1.11), background checks (CK3.3) and documents.
- The parts of Checks (background), Work (queue) and sedoc (documents) now run in the module host, `se modules
  checks sedoc work`. Both `se hub` and `se-hub` start it through the supervisor of HUB1.4. Live: `se-hub` ran
  with the module host as its child, `se status` joined, and both ended together.
- `se hub` keeps the door, the band's beat, the sentinel, the steps and vc/read in its own process until MOD1.12.
- The module host connects to an account of its own. The hub forwards each operation on a workspace's bus, and
  the module host reaches no workspace account.

### What I built

- `se/internal/module/host.go`: `module.Host` (with `Env`), `module.Part`, the subjects `host.<op>.<workspace>`,
  `host.workspaces`, `host.list`, `host.open` and the machine subjects, `Remote(link, env)`, and `RunHost`.
- `se/internal/hub/forward.go`: the hub's side in the module host's account. `hub.Host` and `hub.Part` are now
  the SDK's types.
- `se/internal/hub/forwarded.go`: `hub.Forwarded`, a workspace's hub through the subjects in memory, for tests.
- `hub.Doors.ModuleHost` and `Doors.Env`; `Component.Args`; `Procs.Start` takes the program's arguments.
- `module.yaml` field `part: true` and `resolve.Table.Parts`. Checks, Work and sedoc have a part.
- `Run(h module.Host)` in `internal/testsel/part`, `internal/work` and `internal/sedoc`.
- `cmd/se/modules.go`: `se modules <module>...`. `cmd/se-hub` starts it with the parts of the module files.
- Tests: T1 `TestForwardedPortActsAsTheInstance`, `TestHostReachesNoWorkspace` (the integrator's test), T2
  (the clock, queue and sedoc tests run both ways), `TestHostPartsAreTheModulesParts`.

### How it differs from the design input

- `host.workspaces` is a request, not a stream. The module host answers after its starters ran, so a client's
  first ask finds their responders, as in the daemon (PS3.7).
- `module.Host` has a new field `Env`. A part in a module package gets the process environment there, and not
  from a closure of `cmd/se`.
- The Checks part is in `internal/testsel/part`, not in `internal/checks`. The checks package cannot import
  `testsel`, and the programs door's tests import `testsel`.
- The module host's version is `1.0.0`, one host per hub.
- The merge of night brought MS1.6 into the old queue part. Its token finding and its later token now live in
  `work.Run`, and the band's notes use `part.WorkspaceIO`.

### Findings

- The forwarded operations act as any instance the ask names. One module host runs the parts of several modules,
  so the hub cannot tell which module asks. → mb-89/SE#2785
- The Checks part writes `clock/minute` as the instance `clock`. The clock writer belongs to the clock door's own
  part. → new card: clock part of the clock door
- `TestRealBackgroundLive` set `tests.background` at the top of `se.yaml`. Since MOD1.13 that is a key of
  Checks, so the background stayed off; the pushed head fails it too. I moved its setup to the new place.
  → mb-89/SE#2761
- `testsel` reads `se.yaml` itself while no writer answers `settings/effective`, and it still reads the old place.
  That is a third reader of settings. → mb-89/SE#2496
- The in-memory fake dial skips the micro service, so the in-memory tests did not catch the version error. I
  added a test that the module host's version is a semantic version. → no issue: fixed in this card

### Time

- **Work:** 200 minutes: the SDK, the forwarder, the moves, the tests, the real runs.
- **Overhead:** 15 minutes: this file and the report.
- **Lost:** 35 minutes: the first real run with the version error, the import cycle of the programs tests, and
  the background test that MOD1.13 broke.
