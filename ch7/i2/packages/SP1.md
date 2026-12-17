---
id: SP1
title: Embedded NATS hub spike
kind: spike
---
# SP1 Embedded NATS hub spike

## Design input (7.1)

The package measures an embedded NATS hub, one per machine, with one account per workspace. It is a spike: its
output is the note `ch5/i2/spikes/nats/README.md`. The code (`ch5/i2/spikes/nats/probe/`) can be thrown away.

Decisions:

- Measure quackitect's bus code, as the design input says. The probe ports `bus.go`, the standing file and the
  start claim, and adds accounts. Rejected: a new probe from nothing.
- Keep the probe in a Go module of its own, outside `se/`. Reason: the `se` module gets no NATS dependency before
  HUB1 takes the decision. Rejected: a package under `se/internal/`.
- Put each workspace in an account through `CustomClientAuthentication`. Reason: workspaces come and go while the
  hub runs. Rejected: a static account list, which needs a reload.

Ports and message types: none. The spike uses the subjects `echo` and `hub.register` only.

Checks (the card's test: each question answered with a number or held or failed): predictions 1 to 7 and the four
questions for HUB1, each in the note.

## Red

Not applicable: a spike has no contract tests. The first run found two faults in the probe, not in the hub. The
workspace check counted workspace B's own request (1 of 100), and the start number was the 25 ms poll of
`ReadyForConnections`. Both are fixed and named in the note.

## Design output (7.3)

See `ch5/i2/spikes/nats/README.md`. The claim held on this managed Linux machine. The hub must be a daemon, and
the size limit holds only for a stripped binary. The reference machine and Windows numbers are open.

## Open

- Reference machine and Windows 11 numbers: not measured. Question for the person: who measures them, and when?
- The design input says quackitect stamps typed messages and chunks large values. Its code does neither; only its
  spec does. HUB1.2 must write them new.
