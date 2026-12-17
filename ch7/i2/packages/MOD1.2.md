---
id: MOD1.2
title: Resolver replaces the wiring
group: MOD1
kind: feature
serves: [DEC-U88, MOD1 D4, MOD1 D5, MOD1 D6, MOD1 D7, MOD1 D9, MOD1 D10, MOD1 D11, MOD1 D15]
in: [MOD1.3, MOD1.4]
where: [se/internal/resolve/, se/internal/hub/, "<each module folder>/module.yaml", se/modules.go]
estimate_min: 300
---
# MOD1.2 Resolver replaces the wiring

Outcome: SE starts a project only when its whole wiring is right. Two writers of one name, an unknown link or a
missing needed name stop the start. Every error is shown, and nothing loads.

Bottom line: each module's `module.yaml` declares its ports, outside things and proofs. `resolve.Check` builds the
wiring from the modules of the project's components, the catalog and `se.yaml`, or gives every error. The hub
takes the wiring from the plan, not from a file. `wiring.yaml` and `ports.yaml` go. Four points need you: P1 to
P4. Each has a recommendation.

## For the person

1. **P1 Which modules are candidates.** Today `components` lists repositories, and the component `se` is in every
   project. It holds all 16 modules. **Recommended:** the candidates are the modules of the listed components;
   the component `se` brings its built-in modules (`se.Modules()`). An outside component's modules come with
   MOD1.11, the installer outside. Rejected: one line per module in `components` now; every project would list 16.
2. **P2 Where `connect:` goes.** One component holds many modules, so a port needs the module's name too.
   **Recommended:** `components: {se: {connect: {<module>.<port>: <name or link>}}}`. MOD1.13 moves `config:` the
   same way. Rejected: a top-level `connect:` section, which is a wiring file inside `se.yaml`.
3. **P3 The file format.** **Recommended:** `manifest/1` gets the optional fields `ports`, `io`, `proof` and
   `outside`, and seven modules get their first `module.yaml` (agent, items, vc, log, install, clock, programs).
   The rename to `module/1` waits for the last of MOD1.5 to MOD1.7. Rejected: rename now, then change it three
   times.
4. **P4 Reload.** `system/reload` is a new catalog name: a contract change (DEC-U75). **Recommended:** build the
   resolver's side now (T7 runs `Reload` in memory); the request name, `se reload` and the MCP tool come with
   MOD1.9. Rejected: add the name now, with no command to send it.

## The moves

| From | To |
|---|---|
| each instance's ports, `element`, `io`, `note`, `proof` in `ports.yaml` | its `module.yaml`: `ports:`, `io:`, `note:`, `proof:` |
| each wire of `wiring.yaml` | the port's `name:` in its `module.yaml` (a list for a reader of more than one name) |
| the `outside` table of `ports.yaml` | the `outside:` of the module of the door that leads to the thing (`boundary.DoorOutside`). A thing with no door goes to the module that touches it (`io:`). |
| the order of `instances` in `wiring.yaml` | the order of the module names: no meaning |

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | `resolve.Check(project, catalog, modules)` is pure. `project` is `se.yaml`; `modules` are the parsed `module.yaml` files. It gives a `Plan` (a `*msg.Wiring` and the modules) or every error. | MOD1 D10. Tests run it in memory. | Check while the hub opens: half a start on an error. |
| R2 | The errors are `*msg.Refusal` with the IDs `resolve.writer.two`, `resolve.link.unknown`, `resolve.name.missing`, `resolve.type.mismatch` and `resolve.name.unknown`. `resolve.link.direct` is an info finding of the plan, not an error. | MOD1 D6, D9; ER1. | |
| R3 | A needed name is the name of a reader or caller port that is not `optional: true`. With no writer or responder among the candidates, the error names the installed modules that declare one. | MOD1 D5. | |
| R4 | `msg.LoadWiring` goes. `msg.Wiring` stays, and `Check` builds it, with the same methods. The hub, `fakehub`, the contract generator and the benchmark take the wiring from `resolve.Builtin()` through `Check`. | One wiring type; the readers keep their code. | A second wiring type. |
| R5 | `hub.Contracts` loses `Ports` and `Wiring` and gets `Plan`. `hub.Embedded()` runs `Check` on the built-in modules with an empty `se.yaml`. A project's `se.yaml` is read at the daemon's open of a workspace. | The bus of a test needs no project. | |
| R6 | `Reload(old, project)` runs `Check` again. On success it gives the new plan; on errors the old plan stays and the errors come back. | MOD1 D11. | |
| R7 | No lookup per name: `Answer` only subscribes. T8 keeps it so. | MOD1 D15. | |
| R8 | `wiring.yaml`, `ports.yaml` and the hub's copies go. `ch6/i2/contracts/` keeps the record of chapter 6. | MOD1 P1, P2; MOD1.4 P1. | |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| The declarations | the resolver | file `module.yaml`, the new fields `ports`, `io`, `note`, `proof`, `outside` | - | parsed modules |
| The check | `hub.Embedded`, the daemon, the tests | Go: `resolve.Check(project, names, modules)` | `se.yaml`, catalog names, modules | `Plan`, or `[]*msg.Refusal` |
| A port change | the person or an agent | `se.yaml`: `components.se.connect.<module>.<port>` | a standard name or `<module>.<port>` | - |
| Reload | the resolver's owner | Go: `resolve.Reload(old, project)` | `se.yaml` | the new plan, or the old one and the errors |

## Tests

- T1 `TestCheckTwoWriters`: two modules write one name; `resolve.writer.two` names both and the name; no plan.
- T2 `TestCheckMissingWriter`: a needed name has no writer among the candidates; `resolve.name.missing` names
  the installed modules that write it.
- T3 `TestCheckOptionalPort`: an optional reader with no writer gives a plan.
- T4 `TestConnectOverride`: `connect: {checks.findings: findings/other}` moves the port; the plan's lead of
  `findings/other` is `checks.findings`.
- T5 `TestDirectLink`: a link `<module>.<port>` binds to that port's name and gives `resolve.link.direct`; an
  unknown module gives `resolve.link.unknown`.
- T6 `TestTypeMismatch`: a `connect:` to a name of another type gives `resolve.type.mismatch`.
- T7 `TestReloadKeepsOld`: a reload with a broken `se.yaml` keeps the old plan and gives the errors.
- T8 `TestNoLookup`: `Answer` on the fake hub sends no `$SRV.INFO` request.
- T9 `TestBuiltinPlanEqualsWiring`: the plan of the built-in modules with an empty `se.yaml` has the same
  instances, ports, leads and readers as `wiring.yaml` before the move (a golden file taken before).
- T10 `TestNoWiringFiles`: `wiring.yaml` and `ports.yaml` are gone from `se/`.
- Live: the real daemon starts with this repository's `se.yaml`. With a second writer of `work/state` in
  `connect:`, `se status` shows `resolve.writer.two` and the daemon serves nothing for the workspace.

## Open

- None. P1 to P4 were blessed as recommended.

## Red

- T1 with the check of two writers switched off: `plan_test.go:143: plan &{...}, errors []; want one
  resolve.writer.two and no plan`.
- T10 with `ports.yaml` put back: `route_test.go:462: internal/hub/contracts/ports.yaml still exists`.
- T9 before the plan existed: the golden file was written from `wiring.yaml`; the test did not build.
- The live start before the CLI change showed one line: `se: refused: the project's wiring is refused with 2
  errors; nothing loads:; expected: the command runs`. The errors themselves were cut.

## Design output

### For the person

- Outcome reached. In a new project whose `se.yaml` connects `checks.release` to `work/state`, `se status`
  refused the start with every error, one line each: `resolve.writer.two` for `work/state`, and
  `resolve.name.missing` for `release/status`. No daemon started. Without the `connect:`, the same project starts.
- `wiring.yaml` and `ports.yaml` are gone. Each module's `module.yaml` declares its ports, outside things and
  proofs. The plan of the 17 built-in modules equals the old wiring: same modules, ports, writers and readers (T9).
- Limit: the daemon's own parts (sentinel, band, door) still use the built-in plan; only the commands read
  `se.yaml`. They become modules with MOD1.12.

### What I built

- `se/internal/resolve/plan.go`: `ReadProject`, `Check`, `Reload`, `BuiltinPlan`, `Refused` and the IDs
  `resolve.writer.two`, `.link.unknown`, `.link.direct` (info), `.name.missing`, `.type.mismatch`, `.name.unknown`,
  `.port.bad`.
- `se/internal/resolve/manifest.go`: the fields `title`, `note`, `io`, `proof`, `outside` and `ports` of
  `manifest/1`; a port's spec and name are checked at parse.
- 17 `module.yaml` files with their ports; 8 of them new (agent, items, vc, log, install, clock, programs, and
  hub from HUB1.9).
  `se/modules.go` also embeds `internal/io/*/module.yaml`.
- `se/internal/msg/wiring.go`: `BuildWiring` from declarations, `ParsePort`, `Wiring.Ports`; an optional reader
  or caller needs no writer. `LoadWiring` lives on only as a helper of the wiring tests.
- `se/internal/hub`: `Contracts` holds the plan's wiring; `ForProject` checks again for a project's `se.yaml`.
  The embedded wiring files are gone. `se/cmd/se` checks the project's `se.yaml` before it opens the hub.
- `se/internal/cli`: a refused start prints every error, one refusal line each.
- `se/tests/contracts`: the generator takes the wiring from the plan; the table holds the same 571 cases, in the
  order of the modules.
- The boundary check reads the outside things from the modules.
- Tests: T1 to T7 and T9 (`resolve`), T8 `TestNoLookup` and T10 `TestNoWiringFiles` (`hub`),
  `TestRefusedStartShowsEveryError` (`cli`).

### How it differs from the design input

- T2: the error names the needed name and the ports that need it, not the installed modules that write it.
  Every installed module is a candidate until MOD1.11.
- A-1 compares the instance blocks in one sorted order: the order of `wiring.yaml` is gone.
- The test without a live daemon replaces the planned `se status` live test; the live check above ran by hand.

### Findings

- Each outside thing went to the first module whose `io:` lists it. `forge` went to Work, though Version
  control also touches it. → mb-89/SE#2753
- The daemon's parts do not read the project's `se.yaml`. → mb-89/SE#2760
- `resolve.Reload` has no request yet; `system/reload` and `se reload` come with the command line module.
  → mb-89/SE#2757

### Time

- **Work:** 170 minutes: the move script, the parser fields, the resolver, the wiring builder, the hub and the
  generator, the CLI lines, the tests and this file.
- **Overhead:** 45 minutes: four full suite runs, the red runs, the live check, the report.
- **Lost:** 20 minutes: two full runs raced with my edits; the CLI cut the errors to one line.
