---
id: MOD1.11
title: Installer outside the system
group: MOD1
kind: port
serves: [DEC-U88, MOD1 D2, MOD1 D4, MOD1 P17]
in: [MOD1.2, MOD1.6, MOD1.7, MOD1.9]
where: [se/installer/, se/internal/install/, se/cmd/runme/, se/internal/runme/, se/internal/hub/, se/internal/resolve/]
estimate_min: 300
---
# MOD1.11 Installer outside the system

Outcome: a project starts from installed module folders, with no installer code in `se-hub`.

Bottom line: the installer (`se/internal/install`, `se/internal/runme`, `se/cmd/runme`) moves into its own Go
module, `se/installer/`, which SE's own module never imports. It writes each installed module as a folder with
its `module.yaml`. The resolver reads those folders beside the built-in modules; the hub stops reading the
installer's record `components.json`. Six packages call the installer today; each gets what it needs from a door
or a module. The card waits for MOD1.9a (`se-hub`) and for MOD1.6 and MOD1.7, which take the block lists and the
agent files out of the installer's folder. Three points need you: P1 to P3.

## For the person

1. **P1 What "outside" means.** **Recommended:** a second Go module, `se/installer/` with its own `go.mod`. It
   builds `RUNME` for Linux, macOS and Windows, as today. SE's module cannot import it, and a test says so.
   Rejected: a shell script; RUNME runs on Windows too, and the install logic is about 1000 lines of tested Go.
2. **P2 Where installed modules live.** **Recommended:** `~/.se/modules/<module>/` with its `module.yaml` and its
   program. The resolver reads them as candidates when `components` names them (MOD1 D4). Built-in modules stay in
   the `se` program. Rejected: keep `components.json` as the list; it is the installer's record, read by the core.
3. **P3 The six callers.** `app` (setup, verify, upgrades), `checks` (an installed file), `learn` (the bench
   agent), `state` (the tested platforms) and `runme` call the installer. **Recommended:** the commands `se setup`
   and `se verify` call `RUNME`, a program, through the programs door; the others read the installed file through
   the files door's installation area. Rejected: a request `install/*` answered by a running installer; the
   installer is no module of the wiring.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| I1 | `se/installer/` is its own Go module; `go.work` joins the two modules for development. | P1. | |
| I2 | `resolve.Installed(dir)` reads `~/.se/modules/*/module.yaml`; `Check` takes the built-in and the installed modules that `components` names. | MOD1 D4. | |
| I3 | `hub.ReadRecord`, `RecordFile` and the supervisor's record go; the module host (MOD1.9b) starts what the plan names. | MOD1 P17. | |
| I4 | The installer's release folder keeps only what the installer itself writes (the program, RUNME, the plugin it generates). | MOD1.6 and MOD1.7 move the rest. | |

## Tests

- T1 (card) `TestStartsFromInstalledFolders`: a project whose `components` names an installed module in a planted
  `~/.se/modules/echo/` starts it; `go list -deps ./cmd/se-hub` names no installer package.
- T2 `TestSEImportsNoInstaller`: no package of SE's module imports `se/installer`.
- T3: the installer's own tests pass in its module; the RUNME story cases pass.

## Open

- P1 to P3 above. The card waits for MOD1.9a, MOD1.6 and MOD1.7.
