---
id: MOD1.12
title: Hook door as a module
group: MOD1
kind: port
serves: [DEC-U88, MOD1 D2, MOD1 P16]
in: [MOD1.2, MOD1.8, MOD1.9]
where: [se/cmd/se/, se/internal/agent/, se/internal/process/, se/internal/module/]
estimate_min: 180
---
# MOD1.12 Hook door as a module

Outcome: the hook door, the sentinel and the status band's heartbeat run as module programs that the resolver
starts, and `se-hub` names none of them.

Bottom line: today `se/cmd/se` hands six parts to the daemon by name: `localDoor`, `sentinel`, `band`,
`background`, `queue` and `documents`. This card moves the first three into their modules: the door and the band's
beat into Agent, the sentinel into Process. Each module gets one entry point, `Run(host)`, that the module host of
MOD1.9b calls with a port into each workspace. The other three parts move the same way in MOD1.9b, because they
belong to Checks, Work and the documents module. One point needs you: P1.

## For the person

1. **P1 Order.** **Recommended:** build MOD1.12 right after MOD1.9b, with the module host already there. Its three
   parts are the first users of `Run(host)`; MOD1.9b moves the other three with the same entry point. Rejected:
   MOD1.12 before MOD1.9b; it would need a second, temporary way to start a part.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| Q1 | A module's main package gives `Run(h module.Host) (stop func(), err error)`. `module.Host` gives a port into each workspace (`Each`), a session hold (`Session`) and a refusal (`Refuse`): today's `hub.Host`. | The module SDK the card asks for. | One entry point per part. |
| Q2 | Agent's `Run` starts the local door and the band's beat; Process's `Run` starts the sentinel. | Each part to the module whose duty it is (MOD1.7 P1). | |
| Q3 | `door.go`, `sentinel.go` and `band.go` leave `se/cmd/se/`. | MOD1 P16. | |

## Tests

- T1 (card): a hook call passes the sentinel with no part named in `se-hub` (the PS3.7 real test, with the parts
  in the module host).
- T2 (card): the band's beat arrives every 5 s (the AB5.4 real test).
- T3: `go list -deps ./cmd/se-hub` names neither Agent's nor Process's packages.

## Open

- P1 above. The card waits for MOD1.9a and MOD1.9b.
