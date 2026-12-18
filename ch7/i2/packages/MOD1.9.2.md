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
