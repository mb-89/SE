---
id: MOD1.9.1
title: Core program
group: MOD1.9
kind: port
serves: [DEC-U88, MOD1 D2, MOD1 P12]
in: [MOD1.2, MOD1.8]
where: [se/cmd/se-hub/]
estimate_min: 60
---
# MOD1.9.1 Core program

Outcome: the core program `se-hub` names no module package.

Bottom line: the design input is MOD1.9 (blessed), card MOD1.9a. `se/cmd/se-hub` is the core daemon: the hub, the
resolver, the catalog, the configuration and the doors it needs, with no module part. The six parts of the daemon
cannot leave `se hub` before MOD1.9.2's module host exists, so the machine still starts `se hub` with its parts;
MOD1.9.2 switches the start to `se-hub` and the module host. No point needs you.

## Tests

- T1 `TestCoreNamesNoModule` (card): `go list -deps` of `se-hub` names no package in a module's `code:`; the doors
  of `se/internal/io/` and the hub itself are the core's.

## Red

- T1 pointed at `se/cmd/se` instead of `se-hub`: 25 errors, one for each module package `se` depends on.

## Design output

### For the person

- Outcome reached. `se-hub` depends on the hub, the resolver, the catalog (`msg`, `msg/contract`), the modules'
  files (`se`), the module SDK and the doors, and on no module package (T1).
- On the live path, `se-hub` ran as the machine's daemon in a folder of its own, and `se status` in a new project
  joined it and answered; no `se hub` was started.
- Nothing changes for a session yet: the machine starts `se hub` with its parts until MOD1.9.2.

### What I built

- `se/cmd/se-hub/main.go`: the daemon with no part; a new install hands over to the new build, as `se hub` does.
- `se/cmd/se-hub/main_test.go`: T1.

### How it differs from the design input

- The hub has a `module.yaml` of its own since HUB1.9 (its machine findings), so T1 counts the hub as the core.

### Findings

- None.

### Time

- **Work:** 25 minutes: the program, the test, the live run, this file.
- **Overhead:** 10 minutes: the report.
- **Lost:** none.
