---
id: MOD1.5
title: Owned paths and outside things from the modules
group: MOD1
kind: port
serves: [DEC-U88, MOD1 D14, MOD1 P8, MOD1 P9, MOD1 P10, MOD1 P15]
in: [MOD1.2, MOD1.3]
where: ["<each module folder>/module.yaml", "<each door folder>/module.yaml", se/internal/io/files/, se/internal/items/, se/internal/checks/, se/internal/checks/boundary/, se/cmd/se/]
estimate_min: 240
---
# MOD1.5 Owned paths and outside things from the modules

Outcome: each stored path keeps its owner, format and local flag, and each door keeps its outside things, declared
in the module's own `module.yaml`.

Bottom line: a new field `owns:` in `module.yaml` holds each path a module writes: its format, whether it is
machine-local, and whether other modules may write it through `items/put`. Each door folder of `se/internal/io/`
gets a `module.yaml` with the outside things it leads to. The seven Go tables go; `se` main builds the tables from
the modules and hands them on. Three points need you: P1 to P3. Each has a recommendation.

## For the person

1. **P1 Owner names.** Today the files door checks owners by old element labels ("E2 Session and state", "E6
   Checks"). Items checks callers by module name ("process", "learn"). **Recommended:** every owner becomes the
   module's name now. Each of the 9 places that writes with an old label changes to its module's name. The mapping is in
   "The owners" below. Rejected: keep the labels until MOD1.8; two names for one owner a while longer.
2. **P2 Doors.** A door folder is no module of the wiring: it has no ports. **Recommended:** each door folder gets
   a `module.yaml` with `door:` (the outside things it leads to, and the files that may run git with the reason).
   An outside thing with no door names its reason in `outside.<thing>.nodoor` of the module that touches it.
   Rejected: one door table in the boundary check, which is today's shared list.
3. **P3 How the tables reach the code.** **Recommended:** `se` main (and `runme`) build `files.Rules` (owners and
   local paths) from the modules and hand it to the files door. The version control door gets the local paths in
   its config. Checks and state read the owner through a new method `Owner` of `sio.Files`. Rejected: each package reads the
   modules itself; the doors would depend on the resolver.

## The owners

| Old label | Module | Paths |
|---|---|---|
| E2 Session and state | work | `process/`, `se.yaml`, `.se/sessions/` (local), `docs/changes/` (change/1), `docs/handover.md` (handover/1), `.gitignore` |
| E3 Guidance | process | `AGENTS.md`, `docs/decisions/` (madr/4), `.se/corrections.yaml` (corrections/1), `.se/load-ledger` (local, ledger/1) |
| E4 Registry and CLI | shell | `registry/` (component/1) |
| E6 Checks | checks | `.se/findings`, `modules.yaml` (modules/1) |
| ST1 Settings | settings | `se.lock` |
| E7 Test selection | checks | `.se/results/` (local, results/1), `.se/io-suites.yaml` (io-suites/1) |
| E8 Land and release | checks | `cliff.toml`, `.se/releases/` (release/1) |
| E9 Learning | learn | `.se/op.log` (local, op-log/1), `.se/bench/` (local, bench/1), `docs/raid.md` (raid/1), `docs/retros/` (retro/1) |
| Agent binding | agent | `.se/status.json` (local) |
| E1 Installer | install | the installation (stays a rule of the files door: it is no project path) |
| items/put | process, learn, benchmark | `docs/` (process), `docs/findings/` and `docs/retro/` (learn), `tools/benchmark/history/` (benchmark) |

`se.local.yaml` is local and has no owner today; it goes to settings.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| O1 | `owns: [{path, format, local, items}]` in `manifest/1`. `items: true` lets `items/put` write the path for the module. | MOD1 D14; one entry per path. | Separate fields per table: four lists again. |
| O2 | `resolve.Owns(modules)` merges every `owns:` and refuses a path owned twice. | One owner per path. | |
| O3 | `files.Default`, `files.Local`, `files.IsLocal`, `checks/formats.json`, `items.Owners`, `items.remedy`, `boundary.DoorOutside`, `boundary.NoDoor` and `boundary.GitDoors` go. Their callers take the merged table. | MOD1 P8 to P10, P15. | |
| O4 | `door: {leads: [<thing>], git: {<file>: <reason>}}` in a door folder's `module.yaml`. | P2. | |
| O5 | The remedy of a refused `items/put` names the caller's own `items` paths, from the table. | No table of remedies. | |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Owned paths | `se` main, `runme` | Go: `resolve.Owns(modules)` | the modules | owners, formats, local paths, items paths |
| Owner of a path | checks, state | Go: `sio.Files.Owner(p)`, new | a path | the module, or "" |
| Local path | the files and version control doors | `files.Rules.Local`, the version control config | a path | yes or no |
| Door map | the boundary check | each door folder's `module.yaml`, `door:` | - | outside things, files that run git |

## Tests

- T1 `TestOwnsKeepsTodaysTable` (card): the merged table gives each path of `files.Default`, `files.Local`,
  `formats.json` and `items.Owners` before the move its owner (by the mapping above), format and local flag. A
  golden file holds the old tables.
- T2 `TestEachDoorKeepsItsThings` (card): the door map from the doors' `module.yaml` equals `DoorOutside`,
  `NoDoor` and `GitDoors` before the move.
- T3 `TestPathOwnedTwice`: two modules that own one path give a refusal that names both.
- T4 `TestItemsPutRefusesOutside`: `learn` writing `docs/plan.md` is refused; the remedy names `docs/findings/`
  and `docs/retro/`.
- The existing tests of the files door, items, the boundary check and the Git check pass.
- Live: `se status` in this repository writes `.se/status.json`, and `git status` does not list it.

## Open

- P1 to P3 above.
