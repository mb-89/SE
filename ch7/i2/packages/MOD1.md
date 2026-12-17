---
id: MOD1
title: Modules bring everything
group: MOD1
kind: audit
serves: [DEC-U88]
in: []
where: [ch7/i2/packages/MOD1.md, se/internal/module/testdata/echo/]
estimate_min: 90
---
# MOD1 Modules bring everything

Outcome: an agent adds a new module to SE by writing one folder and one line under `components` in `se.yaml`.
SE then takes the module in, with no change to the core or to any shared file.

Bottom line: the core is four parts: the hub, the configuration, the catalog and the resolver. Everything else is
an optional module. The search finds 17 places that break DEC-U88; 14 move cards fix them (MOD1.1 to MOD1.14).
Each module declares its ports in its own `module.yaml`. Each port has a local name and a default standard name
from the catalog. The resolver checks the whole wiring before it starts anything. A `reload` action applies a
changed `se.yaml` only when the new wiring passes the check. The `echo` test module (MOD1.15) is the acceptance
test of the group.

## For the person

1. **Answer to your note:** all 12 points are in this rework (section "Changes at send-back"). One point needed my
   reading. "The resolver takes in the one installed module that writes a needed name" (point 6) and "components
   is the only list" (point 5) together mean this: the candidates are only the modules under `components`. A
   needed name with no writer among them is an error that names the modules that could write it. The resolver
   never adds a module that the list does not name.
2. **Answer to AB1.5's open point** (→ mb-89/SE#2670): no, `se/cmd/se/door.go` is not allowed. The hook door and
   the agent binding are optional modules now, so a core program must not name them. The hook door becomes its own
   module program, which the resolver starts from `components` (MOD1.12). Cost: about one more hop of 0.1 ms per
   hook call. Rejected: an import list in `se` main, which is a shared file that lists modules.
3. **Ports have two names.** A port has a local name in its module and a default standard name. The local name is
   needed because `se.yaml` must say which port an override or a direct link changes.
4. **`se.yaml` per module.** Each entry under `components` holds the version, the config values (`config:`) and the
   port changes (`connect:`). Today's top-level settings keys move under their module. Rejected: flat keys, because
   they do not say which module a key belongs to.
5. **Fast.** The resolver works from the declarations, before any module starts: one map lookup per name and no
   network lookup. HUB1.6's gather of up to 50 ms per name goes (→ mb-89/SE#2651).
6. **Risk.** MOD1.9 (the command line becomes a module program, 240 min) and MOD1.11 (installer outside, 180 min)
   are the largest moves. They touch every story command and the install.

## Changes at send-back

| # | The person's point | What changed here |
|---|---|---|
| 1 | One catalog of names and types in the core | `contracts.cue` becomes the catalog (D1). The rejected per-module contract fragments are gone. A new name or type is a core change. |
| 2 | Core: hub, configuration, catalog, resolver | D2. The command line, MCP, hook, page and language-server doors and the agent binding are optional modules. |
| 3 | Registry merges into the resolver | D3; card MOD1.3. The command line module reads the commands from the resolver's value. |
| 4 | Installer outside, a separate script | Card MOD1.11. |
| 5 | `components` is the only module list | D4. |
| 6 | Dependencies on names | D5. |
| 7 | Two writers: an error | D6, error `resolve.writer.two`. |
| 8 | Overrides in `se.yaml`, language-server completion | D7, D8; card MOD1.14 (→ mb-89/SE#2542). |
| 9 | Direct links by module name, with an info finding | D9. |
| 10 | Check first, then act | D10. |
| 11 | Reload is an action | D11, the action `reload`. |
| 12 | Units: not now | D12. |

## Decisions

| ID | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | The catalog is today's `contracts.cue`, in the core. Each name holds its meaning (`does`) and its message type. A module's examples (`given`, `when`, `writes`) and the story `commands` move to the module that answers or writes the name. | Point 1. The examples tell how one module behaves, so they are the module's part. | Keep the examples in the catalog: the catalog would change with each module. |
| D2 | The core is the hub, the configuration (`se.yaml`, module defaults, overrides), the catalog and the resolver. They are one program, `se-hub`. | Point 2. One program keeps the core's start fast. | The core as four programs: three more processes and no gain. |
| D3 | The resolver reads each module's `module.yaml`. It writes the merged result as the value `registry/manifests`. The registry package goes. | Point 3. | Keep the registry as its own part: two parts would read the same files. |
| D4 | Only the modules under `components` in `se.yaml` are candidates. An installed module that the list does not name is never started for the project. | Point 5. | Add an installed writer by itself: a second, hidden list. |
| D5 | A module declares the names it needs (its inputs and calls). It names no other module. Each needed name must have exactly one writer, or one responder, among the candidates. A port can be `optional: true`, and then no writer is fine. | Point 6. Optional ports keep "the core never relies on a module" for the doors (DEC-U88). | Dependencies on module names: the same coupling the rule removes. |
| D6 | Two candidates that write one name: the resolver stops with `resolve.writer.two` and loads nothing. The error names both modules and the name. Its remedy: remove one from `components`, or move one with `connect:`. | Point 7; error shape of ER1 (→ mb-89/SE#2719). | Let the project choose a winner: the person said no. |
| D7 | `se.yaml` shape: `components: {<module>: {version, optional, dev, config: {<key>: <value>}, connect: {<port>: <standard name or link>}}}`. `config` overrides the module's defaults. `connect` overrides the standard name of one port. | Point 8. The module entry is the one place for everything about that module in the project. | Flat settings keys (today): they do not name the module. A separate `wiring:` section: a wiring file inside `se.yaml`. |
| D8 | The language server completes `connect:` values with the catalog's names whose type matches the port's type, and with `<module>.<port>` links of that type. | Point 8. | Complete every name: most would fail the type check. |
| D9 | A direct link is `<module>.<port>` in `connect:`. The resolver finds the module by name among the candidates, or stops with `resolve.link.unknown`. Each direct link gives the info finding `resolve.link.direct`: "prefer a standard name". | Point 9. | Links to modules outside `components`: breaks D4. |
| D10 | The resolver has two steps. `check` is a pure function from `se.yaml`, the catalog and the declarations to a plan or a list of errors. `apply` starts the plan. At start, an error loads no module and shows every error. | Point 10. A pure check runs in memory in tests. | Start module by module and stop at the first error: a half-started system. |
| D11 | The action `reload` (catalog request `system/reload`, answered by the resolver) reads `se.yaml` again and runs `check`. On success it stops the old system and applies the new plan. On failure the running system stays, and the answer carries the errors. A change of `se.yaml` alone does nothing. | Point 11. The command line module offers `se reload`, the agent module offers the tool. | Watch `se.yaml`: a half-typed file would restart the system. |
| D12 | A connection is checked by the message type only. | Point 12. | Units: not now. |
| D13 | A family name: the catalog defines `findings/*` with type `finding`. Each writer writes `findings/<its module>`. A reader of the family gets every member that is present. | Today three readers list four writer names. The family keeps "one writer per name" and names no module in a reader. | One name with four writers: breaks D6. |
| D14 | A module's `module.yaml` (format `module/1`) holds its commands, parameters with defaults, guard rules, help, error IDs, owned paths with formats, hook duties, outside things, and its ports (`<local>: {dir, type, name, optional}`). | One file to read per module. `manifest/1` (MF1.1) is the start, so its loader and refusals stay. | One file per part: five places again. |
| D15 | Access: in a workspace account only the hub's user subscribes to request subjects. A second responder in another process cannot attach. | No lookup per name, and HUB1.6's card test still holds. | HUB1.6 M4, a `$SRV.INFO` lookup before each answer: up to 50 ms per name. |

## The wiring: how it works and its cost

**Check.** The resolver reads `se.yaml`, takes the `components` entries and reads each module's `module.yaml` from
its install folder. For each port it takes the standard name: the `connect:` value if one is set, else the default.
It builds two maps: name to writer or responder, and name to readers or callers. Then it checks every rule of D5,
D6 and D9, and that each port's type matches the catalog's type for its name. It collects every error and does not
stop at the first.

**Apply.** It starts the modules of the plan, sets the account access (D15) and writes `registry/manifests`.

**Cost.** About 25 modules with about 20 ports each give 500 entries. The maps and checks are a few thousand map
operations: well under 1 ms. The catalog is compiled once per hub start; I guess 20 to 50 ms. Each `Answer` does
one map lookup. This replaces up to 50 ms per name in HUB1.6.

**What changes in `se.yaml`.** Each module entry grows `config:` and `connect:`. Top-level settings keys move under
their module (MOD1.13). The core's own settings stay top level.

**Where it does not work.**

- Two modules that write one name cannot both be candidates unless one is moved with `connect:`.
- Two copies of one module, for example one version-control module per remote: `components` holds each module
  once. No case today.
- A module cannot bring a new name or message type. Both are core changes (point 1).
- A direct link skips the catalog's meaning: the type still has to match, but nothing says that the two ports mean
  the same thing. The info finding is the only guard.

## The places

Each row is one place found by the search, on the merged night branch. "Card" is the move card below.

| # | Place | What it holds | Generic mechanism | Card |
|---|---|---|---|---|
| P1 | `se/internal/hub/contracts/wiring.yaml`, its copy in `ch6/i2/contracts/`; read by `hub/route.go`, `hub/fakehub`, `tests/contracts/gen.go`, `tools/benchmark` | Every instance and every binding of a port to a name. | Ports in `module.yaml`, the resolver (D5 to D10). | MOD1.2 |
| P2 | `se/internal/hub/contracts/ports.yaml`, its copy in `ch6/i2/contracts/` | The ports, `io` and `proof` of every instance; the `outside` table with `readers: [process]`. | Ports, outside things and proofs in `module.yaml` (D14). | MOD1.2 |
| P3 | `se/internal/registry/` with `manifests/*.yaml` (9 files) embedded by `manifest.go` | Each module's commands, parameters, guards, help. | `module.yaml` in the module folder; the resolver reads it (D3). | MOD1.3 |
| P4 | `ch6/i2/contracts/contracts.cue` and `se/internal/msg/contracts.cue` | The catalog, plus each module's examples and story commands. | The catalog stays core; the examples move to their modules (D1). | MOD1.4 |
| P5 | `findings/checks`, `findings/items`, `findings/process`, `findings/install`, read as a list by `agent`, `pages`, `work` | Readers that list each writer module. | The family `findings/*` (D13). | MOD1.4 |
| P6 | `se/process/guards/programs.yaml` | Shared block lists. | Guard rules in `module.yaml`; the guard module reads them from `registry/manifests`. | MOD1.6 |
| P7 | `se/internal/install/release/checks/*.yaml` and `checks/blocklist.go` `shellModules()` | The door block lists in one installer folder and a Go list of their names. | Each door brings its rules. | MOD1.6 |
| P8 | `se/internal/checks/formats.json` | The format of every module's stored files. | `owns:` in `module.yaml`. | MOD1.5 |
| P9 | `se/internal/io/files/files.go` `Default()`, `Local()`, `Installer`; `settings.Owner` | Which element owns each path; which paths are machine-local. | The merged `owns:` entries. | MOD1.5 |
| P10 | `se/internal/items/item.go` `Owners()`, `remedy()`, `owner()` | Items names learn, benchmark, process and pages, their paths and remedies. | Items checks the caller against the merged `owns:`. | MOD1.5 |
| P11 | `se/internal/agent/plugin/plugin.go` `Hooks()` (table H); `install/release/agents/se-prose-review.md` | Which program answers each hook duty; the prose check's agent file. | Hook duties and agent files in the module that owns them. | MOD1.7 |
| P12 | `se/internal/app/` (`commands()`, `old.go`, `work.go`, `release.go`, `showcase.go`) and `se/cmd/se/main.go` | The command line calls module functions and compiles them in; `se hub` lives in the same program. | The command line is a module program that calls requests; the core program is `se-hub` (D2). | MOD1.9 |
| P13 | Instance names in code: `release.Instance = "checks"`, `app/work.go`, `learn/retro.go` `Port("learn")`, `hookclient`, `typed`, `mcp`, `cli/line.go` | Code that opens a wiring instance's port, once as another module. | A module opens its port by its own declared name. | MOD1.8 |
| P14 | `se/internal/hub/route.go` `stamp`: `NameOf(m) == "log"`, `!= "settings"` | Two module rules in the hub. | A field of the type in the catalog, for example `keeps: [source]`. | MOD1.10 |
| P15 | `se/internal/checks/boundary/imports.go` `DoorOutside()`, `NoDoor()`; `git.go` `GitDoors()` | The boundary check names every door and its outside things. | Each door declares its outside things in `module.yaml`; the check reads `registry/manifests`. | MOD1.5 |
| P16 | `se/cmd/se/door.go` (AB1.5, not yet merged) | The `se` program names the local door and the agent's hook route. | The hook door as its own module program (D2, answer 2). | MOD1.12 |
| P17 | `se/internal/install/`, `se/cmd/runme`, `hub/supervise.go` reading `components.json` | The installer is part of SE's code; the hub reads its record. | The installer is a script outside the system; the resolver reads only installed module folders. | MOD1.11 |

Also in the plan, `ch6/i2/packages.yaml`: the line `shared: [se/internal/registry/manifests/, se/process/guards/,
se.yaml]`; the `where` of MF1.2, SH1.1 and PS3.4; MSG1.6's "wire them"; HUB1.4's text "elements inside the hub
process". → new card: MOD1.1 (integrator).

Checked and fine: `settings/components.go` reads `components` from `se.yaml` (the list the rule allows). The cockpit
frame (`pages/frame`) lists no module.

## Move cards

| Card | Title | Do | Test | estimate_min | Issue |
|---|---|---|---|---|---|
| MOD1.1 | Plan points into module folders | Integrator: remove `shared:`; fix `where` of MF1.2, SH1.1, PS3.4, MSG1.6 and HUB1.4's text. | `verify65.py` passes; no card's `where` is a shared folder. | 30 | → new card: Plan points into module folders |
| MOD1.2 | Resolver replaces the wiring | Build `check` and `apply` (D5 to D10, D15); delete `wiring.yaml`, `ports.yaml` and their copies. | Two writers, an unknown link and a missing needed name each stop the start and load nothing; a direct link gives its info finding; no network lookup. | 240 | → new card: Resolver replaces the wiring; → mb-89/SE#2651 |
| MOD1.3 | Registry into the resolver | Move each manifest to its module folder as `module.yaml` (D14); the resolver writes `registry/manifests`; delete `se/internal/registry/`. | `se help` lists the same commands as before; `registry/manifests/` is gone. | 120 | → new card: Registry into the resolver; → mb-89/SE#2449 |
| MOD1.4 | Catalog only | Keep names and types in the catalog; move examples and story commands to their modules; add the family `findings/*`. A contract change (DEC-U75). | Every seeded bad message gives the same refusal as today; a reader of `findings/*` gets each writer present. | 150 | → new card: Catalog only; → mb-89/SE#2648 |
| MOD1.5 | Owned paths and outside things from the modules | Replace `formats.json`, `files.Default`, `files.Local`, `items.Owners`, `DoorOutside`, `NoDoor`, `GitDoors` with `module.yaml` entries. | Each path keeps its owner, format and local flag; each door keeps its outside things. | 150 | → new card: Owned paths from the modules |
| MOD1.6 | Guard rules from the modules | Move the block lists of `se/process/guards/` and `install/release/checks/` into their modules; delete `shellModules()`. | Each blocked command of today is still blocked. | 90 | → mb-89/SE#2437 (SH1.1); → new card: Guard rules from the modules |
| MOD1.7 | Hook duties from the modules | Build table H from `hooks:` entries; each module brings its agent files. | `hooks.json` holds today's rows; a new duty needs no change to `plugin.go`. | 90 | → mb-89/SE#2544 |
| MOD1.8 | A module's own name | Each module opens its port by its declared name; release code stops using `checks`. | No module code names another module's instance. | 60 | → new card: A module's own name |
| MOD1.9 | Command line as a module | Split `se-hub` (core) from `se` (command line module); each command calls its request; remove the module imports of `app`. | `go list -deps` of `se-hub` names no module package; every story command still answers. | 240 | → mb-89/SE#2466 |
| MOD1.10 | Type rules out of the hub | Move the `log` and `settings` stamp rules into a catalog field. | A read-back log line keeps its stamp; `route.go` names no type. | 30 | → new card: Type rules out of the hub |
| MOD1.11 | Installer outside the system | Move `se/internal/install/` and `cmd/runme` to a separate script; the core reads only installed module folders. | A project starts from installed folders with no installer code in `se-hub`. | 180 | → mb-89/SE#2624 |
| MOD1.12 | Hook door as a module | The hook door serves its loopback route in its own module program; delete `door.go`. | A hook call passes the guard with no part named in `se-hub`. | 90 | → mb-89/SE#2670 |
| MOD1.13 | Module entries in `se.yaml` | Read `config:` and `connect:` under each component; move top-level module keys under their module. | `cfg get` gives each value from its new place; a key of a module that is not a candidate gives an error. | 120 | → mb-89/SE#2495 |
| MOD1.14 | Completion of `connect:` | The language server offers catalog names and links whose type matches the port. | A `connect:` value of the wrong type is not offered. | 60 | → mb-89/SE#2542 |
| MOD1.15 | Test module | Add the `echo` module and the acceptance test. | See "Tests". | 90 | → no issue: part of MOD1 |

Order: MOD1.1 first; MOD1.3 and MOD1.4 before MOD1.2; MOD1.5, MOD1.6, MOD1.7, MOD1.8, MOD1.10 in any order;
MOD1.9 and MOD1.12 after MOD1.2; MOD1.13 after MOD1.2; MOD1.15 last. HUB1.6's send-back waits for MOD1.2.

## The test module

`echo` lives in `se/internal/module/testdata/echo/`, and nothing outside it names it. `module.yaml` holds:

- the command `echo` (places shell, session, tool), which calls the port `say`;
- the parameter `prefix` (text, default `>`);
- one guard rule: `echo --loud` is refused, with ID, cause, expectation and remedy;
- ports: `say` (answer, request type, default name `echo/say`), `last` (out, type `state`, default name
  `echo/last`), `settings` (in, default `settings/effective`), `log` (call, default `log/append`, optional);
- `owns: [{path: .se/echo/, format: echo/1, local: true}]`;
- one help topic and one error ID `echo.loud`.

The test catalog adds `echo/say` and `echo/last`, because a new name is a core change (D1).

## Interfaces

| Way | Who calls | Through | Messages |
|---|---|---|---|
| Declaration | the resolver | file `module.yaml` in the installed module folder | `module/1` (D14) |
| Project wiring | the person or an agent | `se.yaml`, `components.<module>.config` and `.connect` | `{version, optional, dev, config, connect}` |
| Check at start | `se-hub` | Go call `resolve.Check(se.yaml, catalog, declarations)` | a plan, or errors `{id, description, remedy}` (ER1) |
| Reload | the person (`se reload`), an agent (MCP tool), a page | catalog request `system/reload` | ask: `request` with no fields; answer: `answer` with the new plan's modules, or the errors |
| Merged declarations | modules that need them (command line, guard, files, items, help) | value `registry/manifests` | one `item` per module |
| Completion | the editor | language server, `connect:` values | catalog names and `<module>.<port>` links of the port's type |

## Tests

- T1 `TestCheckTwoWriters`: two candidates write `echo/last`; `resolve.writer.two`; nothing is loaded.
- T2 `TestCheckMissingWriter`: a needed name has no candidate writer; the error names the installed modules that
  write it.
- T3 `TestCheckOptionalPort`: no log module; `echo` loads, and its `log` call gets "no module answers".
- T4 `TestConnectOverride`: `connect: {last: echo/other}` moves the port; a reader of `echo/other` gets it.
- T5 `TestDirectLink`: `connect: {settings: cfg.effective}` links by module name and gives `resolve.link.direct`;
  an unknown module gives `resolve.link.unknown`.
- T6 `TestTypeMismatch`: a `connect:` to a name of another type is an error.
- T7 `TestReloadKeepsOld`: a reload with a broken `se.yaml` leaves the old system running and answers the errors.
- T8 `TestNoLookup`: `Answer` on the in-process hub sends no `$SRV.INFO` request.
- T9 `TestEchoFromItsFolder` (acceptance): `echo` is installed from its folder and named in `components`. The hub
  starts it. `se echo hi` answers, `se cfg get echo.prefix` gives `>`, `se echo --loud` is refused, and `se help
  echo` shows the topic.
- T10 `TestCoreNamesNoModule`: a source scan of the core packages finds no module name.

T1 to T8 belong to MOD1.2. MOD1 itself writes T9 and T10; they stay red until the move cards are merged.

## Open

- Q1 Point 5 and point 6 read together: my reading is in item 1 of "For the person". → mb-89/SE#2678
- Q2 Top-level settings keys under their module (D7) change every project's `se.yaml`. DEC-U66 says no migration
  code; an agent moves the keys when the person asks. → new card: Module entries in `se.yaml` (MOD1.13)
- Q3 The catalog is a chapter 6 file. The brief forbids changing it outside a contract change. MOD1.4 needs the
  integrator to start it as one (DEC-U75). → new card: Catalog only (MOD1.4)
- Q4 ER1 gives every error ID its shape. The resolver's IDs (`resolve.writer.two`, `resolve.link.unknown`,
  `resolve.link.direct`, `resolve.name.missing`, `resolve.type.mismatch`) follow it. → mb-89/SE#2719
