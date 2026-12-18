---
id: MOD1.6
title: Guard rules from the modules
group: MOD1
kind: port
serves: [DEC-U88, MOD1 P6, MOD1 P7, MOD1 D14]
in: [MOD1.5]
where: [se/internal/io/files/module.yaml, se/internal/io/vcs/module.yaml, se/internal/io/programs/module.yaml, se/internal/io/harness/module.yaml, se/internal/checks/, se/internal/install/release/]
estimate_min: 120
---
# MOD1.6 Guard rules from the modules

Outcome: each command and path that is blocked today is still blocked, and each door brings its own block list in
its `module.yaml`.

Bottom line: the four shell block lists in `se/internal/install/release/checks/` (files, git, programs, harness)
move into the `module.yaml` of their doors as `blocklist:`. The guard reads them from the modules built into SE,
not from the installation. `shellModules()` and the installed folder `checks/` go. MOD1 P6 is already done: the
folder `se/process/guards/` is gone. Two points need you: P1 and P2. Each has a recommendation.

## For the person

1. **P1 Where the git list goes.** The git list says `module: git`, but its door is `se/internal/io/vcs`.
   **Recommended:** it goes into the `module.yaml` of the version control door; an entry keeps its name `git`
   in the guard's findings. Rejected: a door folder `git`; the door is named by its role (DEC-U67).
2. **P2 Built in, not installed.** Today the guard reads the lists from the installation, and a missing list
   gives the critical finding se-008. **Recommended:** the guard reads them from the modules built into `se`, so a
   list cannot go missing; the installation stops copying `checks/`. se-008 stays for its other uses (the lockfile
   check). Rejected: install the lists from the modules; a second copy to keep equal.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| G1 | `blocklist: {module, entry: [{match, do, cause, remedy}]}` in `manifest/1`, the form of `blocklist/1`. | One form; the guard's matcher stays. | A new form. |
| G2 | `resolve.Table` gets `Paths` and `Commands`: the entries of every module's `blocklist:`, the files door's as paths, the others' as commands. | The guard reads one table (MOD1.5). | |
| G3 | `shellModules()`, `lists()` and `se/internal/install/release/checks/` go. | MOD1 P7. | |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Block lists | the guard (`checks/guard.go`) | Go: `resolve.BuiltinTable()` | - | path and command entries, each with its module |
| A door's list | the person or an agent | the door's `module.yaml`, `blocklist:` | - | - |

## Tests

- T1 `TestEachBlockedCommandStillBlocked` (card): every `match` of the four lists before the move, run through
  the guard, gives the same verdict, cause and remedy as before. A golden file holds the verdicts, taken before.
- T2 `TestBlocklistsFromModules`: the merged table holds the same entries as the four files before the move.
- T3 `TestNoInstalledChecks`: the release has no folder `checks/`; `se/internal/install/release/checks/` is gone.
- Live: in a real Claude Code session's hook, `git push --no-verify` is still refused (the PS3.7 live test).

## Open

- None. P1 and P2 were blessed as recommended; the rewrite of F10.vd and F10.vg was allowed (option a).

## Red

- T1's golden verdicts (`fb71a7e`) and T2's golden entries (`a599e9f`) were each committed on their own, before
  the move.
- After the move, the story cases F10.vd and F10.vg failed: they broke and removed `{install}/checks/git.yaml`,
  which the installation no longer holds.

## Design output

### For the person

- Outcome reached. Each of the 26 entries of the four block lists gives the same verdict, cause and remedy as before
  (T1); the lists now live in the `module.yaml` of the doors files, vcs, programs and harness (T2). The installation
  holds no `checks/` folder (T3).
- On the live path, a real Claude Code session: `git push -f` and `git push --no-verify` were refused by the
  sentinel through the door (PS3.7's real test).
- The story cases F10.vd and F10.vg now break another installed file, `{install}/README.md`, which the session
  start's lockfile check reads. They still want the critical line first, the file's name, the repair hint and
  se-008. Their claims changed by the fewest words:

| Case | Old claim | New claim |
|---|---|---|
| F10.vd | F10: a module's block list that cannot be read is a critical finding at the session start, said first | F10: an installed file that cannot be read is a critical finding at the session start, said first |
| F10.vg | F10: a module's block list that is missing is a critical finding at the session start, said first | F10: an installed file that is missing is a critical finding at the session start, said first |

### What I built

- `manifest/1`: `blocklist: {module, entry: [{match, do, cause, remedy}]}`; `resolve.Table.Blocklists`.
- The four lists in the doors' `module.yaml`; `se/internal/install/release/checks/` is gone.
- `checks`: `lists()` reads the built-in table; `shellModules()` is gone. The door test now checks that the doors'
  lists apply and give no se-008.
- Tests: T1 `TestEachBlockedCommandStillBlocked`, T2 `TestBlocklistsFromModules`, T3 `TestNoInstalledChecks`.

### How it differs from the design input

- The door test "applies the installed lists", which edited and broke installed lists, became "applies the doors'
  lists": a list built in cannot be edited or broken in the installation.

### Findings

- None.

### Time

- **Work:** 60 minutes: the golden files, the move, the reader, the tests, the two story cases, this file.
- **Overhead:** 25 minutes: two full suite runs, the report, the wait for the story decision.
- **Lost:** 10 minutes: the story cases came up only in the full run.
