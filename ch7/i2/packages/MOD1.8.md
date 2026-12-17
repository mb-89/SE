---
id: MOD1.8
title: A module's own name
group: MOD1
kind: port
serves: [DEC-U88, MOD1 P13, MOD1 D14]
in: [MOD1.3, MOD1.5]
where: ["<each module folder>/module.yaml", se/internal/resolve/, se/internal/release/, se/internal/testsel/, se/internal/guard/, se/internal/mcp/]
estimate_min: 150
---
# MOD1.8 A module's own name

Outcome: each module opens its hub port by its own declared name, and no module's code names another module's
instance.

Bottom line: a new field `code:` in `module.yaml` lists the package folders of the module. A source scan checks
that each package opens only the port of its own module. Its own name comes from one constant per module, which a
test ties to `module.yaml`. The programs that host modules (`cmd/se`, `cmd/runme`, the benchmark's replay) and
the command line's `app` are on a list that only shrinks; MOD1.9 and MOD1.12 empty it. Two points need you: P1
and P2. Each has a recommendation.

## For the person

1. **P1 Where the release code belongs.** `se/internal/release` writes `release/status` and answers
   `release/start` as the module `checks`. **Recommended:** it stays part of Checks, and Checks' `module.yaml`
   lists it in `code:`. The card's words "release code stops using `checks`" then mean: it uses its module's own
   name, not a literal. Rejected: a new module `release` now; it moves a writer of `release/status` and changes
   the wiring and the contract table.
2. **P2 Hosts.** `cmd/se` opens the ports of `work`, `clock` and `checks` to run their parts. `app` opens `vc`,
   `process` and `settings` to do their work in the command line. **Recommended:** a list of hosts in the scan,
   each with the card that removes it (MOD1.9 for `app`, MOD1.12 for `cmd/se`'s parts). The benchmark's replay
   hosts the log module on purpose and stays. Rejected: move the parts now; that is MOD1.9's and MOD1.12's work.

## The modules' code

| Module | `code:` |
|---|---|
| agent | `internal/agent`, `internal/mcp` |
| checks | `internal/checks`, `internal/release`, `internal/testsel` |
| process | `internal/process`, `internal/guard` |
| shell | `internal/cli` |
| other modules | their own folder |

The table lists the packages that open a hub port. A package that opens none needs no entry now.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| N1 | `code: [<folder>]` in `manifest/1`: the package folders of the module, from `se/`. A folder belongs to one module. | The scan needs to know whose code a package is. | A naming rule by folder name: `guard` is no module. |
| N2 | Each module's main package holds one constant, `Name`, with its element. Its other packages use it. A test checks each `Name` against `module.yaml`. | One literal per module, checked. | A name read from `module.yaml` at run time: the port is opened before any file is read. |
| N3 | The scan finds each `Port("<literal>")` and each constant whose value is a module name, in non-test code. A literal of another module is an error; one of its own module is an error too (use `Name`). | MOD1 P13. | |
| N4 | Hosts are listed with their card: `cmd/se` (MOD1.12), `cmd/runme` (MOD1.11), `internal/app` (MOD1.9), `tools/benchmark/replay` (hosts log on purpose). | P2. | |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| A module's code | the scan, the tests | `module.yaml`: `code:` | - | the package folders |
| Own name | the module's packages | Go: `<module>.Name` | - | the element |

## Tests

- T1 `TestNoModuleNamesAnother` (card): the source scan of `se/` finds no `Port` literal and no instance constant
  of another module outside the hosts.
- T2 `TestNameIsDeclared`: each module's `Name` equals the `element` of its `module.yaml`.
- T3 `TestEachFolderOneModule`: no folder is in the `code:` of two modules; each module's own folder is in its
  `code:`.
- The scan's own test: a planted `Port("learn")` in Checks' code gives one error that names the file and line.

## Open

- P1, P2 above.
