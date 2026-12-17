# MOD1 move cards, ready to post

The designer may not create GitHub issues in this session. Each card below is the full issue body. The integrator posts it as `<id> <title>`, with the labels `se:package` and `se:iter-2` and no state label. Blocked-by follows MOD1's order; "Relates" names existing issues. MOD1.15 (the `echo` test module) stays part of MOD1 (#2678), as MOD1 says.

Source: MOD1 design input, blessed at d71b8d2 (branch `claude/happy-tesla-va0d5i-night-mod1`).

---

## MOD1.1 Plan points into module folders

```markdown
---
id: MOD1.1
title: Plan points into module folders
group: MOD1
kind: audit
where: [ch6/i2/packages.yaml]
estimate_min: 30
---

## Versions

| Version | Date | Event | What changed |
|---|---|---|---|
| v1 | 2026-12-17 | Initial version | Card made from MOD1 (mb-89/SE#2678), blessed at d71b8d2. |

# MOD1.1 Plan points into module folders

Outcome: every card's `where` names a module's own folder, and no plan line names a shared folder.

Why: MOD1 P-list: `shared:` in `ch6/i2/packages.yaml` and the `where` of MF1.2, SH1.1, PS3.4 and MSG1.6 name shared folders; HUB1.4's text says "elements inside the hub process".

Do: Integrator: remove `shared:`; fix the `where` of MF1.2, SH1.1, PS3.4 and MSG1.6, and HUB1.4's text.

Test: `verify65.py` passes; no card's `where` is a shared folder.

Blocked by: none.
Relates: none.

From: MOD1, mb-89/SE#2678.
```

---

## MOD1.2 Resolver replaces the wiring

```markdown
---
id: MOD1.2
title: Resolver replaces the wiring
group: MOD1
kind: feature
where: [se/internal/resolve/, se/internal/hub/]
estimate_min: 240
---

## Versions

| Version | Date | Event | What changed |
|---|---|---|---|
| v1 | 2026-12-17 | Initial version | Card made from MOD1 (mb-89/SE#2678), blessed at d71b8d2. |

# MOD1.2 Resolver replaces the wiring

Outcome: SE starts a project only when its whole wiring is right. Two writers of one name, an unknown link or a missing needed name stop the start. Every error is shown, and nothing loads.

Why: MOD1 P1, P2: `wiring.yaml` and `ports.yaml` (and their copies) list every instance and port in one shared place.

Do: Build the resolver's `check` (pure: `se.yaml`, catalog, declarations to a plan or errors) and `apply` (MOD1 D5 to D10, D15). Delete `wiring.yaml`, `ports.yaml` and their copies. Error IDs `resolve.writer.two`, `resolve.link.unknown`, `resolve.link.direct` (info), `resolve.name.missing`, `resolve.type.mismatch`.

Test: MOD1 T1 to T8. Two writers, an unknown link and a missing needed name each stop the start and load nothing. A direct link gives its info finding. `Answer` sends no `$SRV.INFO` lookup.

Blocked by: MOD1.3, MOD1.4.
Relates: mb-89/SE#2651, mb-89/SE#2719.

From: MOD1, mb-89/SE#2678.
```

---

## MOD1.3 Registry into the resolver

```markdown
---
id: MOD1.3
title: Registry into the resolver
group: MOD1
kind: port
where: [se/internal/resolve/, module folders]
estimate_min: 120
---

## Versions

| Version | Date | Event | What changed |
|---|---|---|---|
| v1 | 2026-12-17 | Initial version | Card made from MOD1 (mb-89/SE#2678), blessed at d71b8d2. |

# MOD1.3 Registry into the resolver

Outcome: each module's commands, parameters, guard rules and help live in its own `module.yaml`, and SE shows the same commands as before.

Why: MOD1 P3: `se/internal/registry/manifests/` holds nine manifests embedded in one shared folder.

Do: Move each manifest to its module folder as `module.yaml` (format `module/1`, MOD1 D14). The resolver writes the value `registry/manifests`. Delete `se/internal/registry/`.

Test: `se help` lists the same commands as before; `se/internal/registry/manifests/` is gone.

Blocked by: MOD1.1.
Relates: mb-89/SE#2449.

From: MOD1, mb-89/SE#2678.
```

---

## MOD1.4 Catalog only

```markdown
---
id: MOD1.4
title: Catalog only
group: MOD1
kind: contract change
where: [ch6/i2/contracts/contracts.cue, se/internal/msg/contracts.cue]
estimate_min: 150
---

## Versions

| Version | Date | Event | What changed |
|---|---|---|---|
| v1 | 2026-12-17 | Initial version | Card made from MOD1 (mb-89/SE#2678), blessed at d71b8d2. |

# MOD1.4 Catalog only

Outcome: the catalog holds only names, their meaning and their message types. A module's examples live with the module. A reader of `findings/*` gets every writer present.

Why: MOD1 P4, P5: the catalog also holds each module's examples and story commands; three readers list four `findings/<module>` names.

Do: Keep names, meanings and types in the catalog; move examples and story commands to their modules; add the family `findings/*` (MOD1 D1, D13). A contract change (DEC-U75): the integrator starts it.

Test: Every seeded bad message gives the same refusal as today; a reader of `findings/*` gets each writer present.

Blocked by: MOD1.1.
Relates: mb-89/SE#2648.

From: MOD1, mb-89/SE#2678.
```

---

## MOD1.5 Owned paths and outside things from the modules

```markdown
---
id: MOD1.5
title: Owned paths and outside things from the modules
group: MOD1
kind: port
where: [module folders, se/internal/io/files/, se/internal/items/, se/internal/checks/]
estimate_min: 150
---

## Versions

| Version | Date | Event | What changed |
|---|---|---|---|
| v1 | 2026-12-17 | Initial version | Card made from MOD1 (mb-89/SE#2678), blessed at d71b8d2. |

# MOD1.5 Owned paths and outside things from the modules

Outcome: each stored path keeps its owner, format and local flag, and each door keeps its outside things, declared in the module's own `module.yaml`.

Why: MOD1 P8, P9, P10, P15: `formats.json`, `files.Default`, `files.Local`, `items.Owners`, `DoorOutside`, `NoDoor`, `GitDoors` list other modules' paths and doors.

Do: Replace them with `owns:` and outside-thing entries in `module.yaml`, read from `registry/manifests`.

Test: Each path keeps its owner, format and local flag; each door keeps its outside things; no core package names a module path.

Blocked by: MOD1.3.
Relates: none.

From: MOD1, mb-89/SE#2678.
```

---

## MOD1.6 Guard rules from the modules

```markdown
---
id: MOD1.6
title: Guard rules from the modules
group: MOD1
kind: port
where: [module folders, se/internal/install/release/checks/, se/internal/checks/]
estimate_min: 90
---

## Versions

| Version | Date | Event | What changed |
|---|---|---|---|
| v1 | 2026-12-17 | Initial version | Card made from MOD1 (mb-89/SE#2678), blessed at d71b8d2. |

# MOD1.6 Guard rules from the modules

Outcome: every module's sentinel and door rules come from its own `module.yaml`; a new module's rules apply with no other change.

Why: MOD1 P6, P7: `se/process/guards/` and `install/release/checks/*.yaml` with `shellModules()` list rules in shared places.

Do: Move the block lists into their modules; delete `shellModules()`. Coordinate with PS3.8 (#2730), which ports the old guard to the sentinel.

Test: Each blocked command of today is still blocked.

Blocked by: MOD1.3.
Relates: mb-89/SE#2437, mb-89/SE#2730.

From: MOD1, mb-89/SE#2678.
```

---

## MOD1.7 Hook duties from the modules

```markdown
---
id: MOD1.7
title: Hook duties from the modules
group: MOD1
kind: port
where: [module folders, se/internal/agent/plugin/]
estimate_min: 90
---

## Versions

| Version | Date | Event | What changed |
|---|---|---|---|
| v1 | 2026-12-17 | Initial version | Card made from MOD1 (mb-89/SE#2678), blessed at d71b8d2. |

# MOD1.7 Hook duties from the modules

Outcome: SE's hook table is built from the `hooks:` entries of the modules, and each module brings its agent files.

Why: MOD1 P11: `plugin.Hooks()` (table H) names which program answers each hook duty; one agent file sits in the installer's folder.

Do: Build table H from `hooks:` entries in `module.yaml`; each module brings its agent files.

Test: `hooks.json` holds today's rows; a new duty needs no change to `plugin.go`.

Blocked by: MOD1.3.
Relates: mb-89/SE#2544.

From: MOD1, mb-89/SE#2678.
```

---

## MOD1.8 A module's own name

```markdown
---
id: MOD1.8
title: A module's own name
group: MOD1
kind: port
where: [module folders]
estimate_min: 60
---

## Versions

| Version | Date | Event | What changed |
|---|---|---|---|
| v1 | 2026-12-17 | Initial version | Card made from MOD1 (mb-89/SE#2678), blessed at d71b8d2. |

# MOD1.8 A module's own name

Outcome: each module opens its hub port by its own declared name, and no module's code names another module's instance.

Why: MOD1 P13: code opens other instances' ports (`release.Instance = "checks"`, `Port("learn")`, and others).

Do: Each module opens its port by its declared name; release code stops using `checks`.

Test: A source scan finds no module code that names another module's instance.

Blocked by: MOD1.3.
Relates: none.

From: MOD1, mb-89/SE#2678.
```

---

## MOD1.9 Command line as a module

```markdown
---
id: MOD1.9
title: Command line as a module
group: MOD1
kind: port
where: [se/cmd/se/, se/cmd/se-hub/, se/internal/app/]
estimate_min: 240
---

## Versions

| Version | Date | Event | What changed |
|---|---|---|---|
| v1 | 2026-12-17 | Initial version | Card made from MOD1 (mb-89/SE#2678), blessed at d71b8d2. |

# MOD1.9 Command line as a module

Outcome: the core program `se-hub` names no module package, and every story command still answers through the command line module.

Why: MOD1 P12: `se/internal/app/` calls module functions and compiles them in; `se hub` lives in the same program as the command line.

Do: Split `se-hub` (core: hub, configuration, catalog, resolver) from `se` (the command line module); each command calls its request; remove the module imports of `app`.

Test: `go list -deps` of `se-hub` names no module package; every story command still answers.

Blocked by: MOD1.2.
Relates: mb-89/SE#2466.

From: MOD1, mb-89/SE#2678.
```

---

## MOD1.10 Type rules out of the hub

```markdown
---
id: MOD1.10
title: Type rules out of the hub
group: MOD1
kind: port
where: [se/internal/hub/route.go, ch6/i2/contracts/contracts.cue]
estimate_min: 30
---

## Versions

| Version | Date | Event | What changed |
|---|---|---|---|
| v1 | 2026-12-17 | Initial version | Card made from MOD1 (mb-89/SE#2678), blessed at d71b8d2. |

# MOD1.10 Type rules out of the hub

Outcome: the hub names no message type; the stamp rules of `log` and `settings` come from the catalog.

Why: MOD1 P14: `route.go` `stamp` tests `NameOf(m) == "log"` and `!= "settings"`.

Do: Move the two stamp rules into a field of the type in the catalog (for example `keeps: [source]`). Part of the contract change of MOD1.4 if both run together.

Test: A read-back log line keeps its stamp; `route.go` names no type.

Blocked by: MOD1.4.
Relates: none.

From: MOD1, mb-89/SE#2678.
```

---

## MOD1.11 Installer outside the system

```markdown
---
id: MOD1.11
title: Installer outside the system
group: MOD1
kind: port
where: [tools/install/, se/internal/install/, se/cmd/runme/]
estimate_min: 180
---

## Versions

| Version | Date | Event | What changed |
|---|---|---|---|
| v1 | 2026-12-17 | Initial version | Card made from MOD1 (mb-89/SE#2678), blessed at d71b8d2. |

# MOD1.11 Installer outside the system

Outcome: a project starts from installed module folders, with no installer code in `se-hub`.

Why: MOD1 P17: the installer is part of SE's code, and the hub reads the installer's record `components.json`.

Do: Move `se/internal/install/` and `cmd/runme` to a separate script outside the system; the resolver reads only installed module folders.

Test: A project starts from installed folders with no installer code in `se-hub`.

Blocked by: MOD1.2.
Relates: mb-89/SE#2624.

From: MOD1, mb-89/SE#2678.
```

---

## MOD1.12 Hook door as a module

```markdown
---
id: MOD1.12
title: Hook door as a module
group: MOD1
kind: port
where: [se/internal/io/localdoor/, se/cmd/se/door.go, se/cmd/se/sentinel.go, se/cmd/se/band.go]
estimate_min: 90
---

## Versions

| Version | Date | Event | What changed |
|---|---|---|---|
| v1 | 2026-12-17 | Initial version | Card made from MOD1 (mb-89/SE#2678), blessed at d71b8d2. |

# MOD1.12 Hook door as a module

Outcome: the hook door, the sentinel and the status band's heartbeat run as module programs that the resolver starts, and `se-hub` names none of them.

Why: MOD1 P16 and later packages: `se/cmd/se/door.go` (AB1.5), `sentinel.go` (PS3.7) and `band.go` (AB5.4) are parts that the `se` program hands to the daemon by name.

Do: The hook door serves its loopback route in its own module program; the process module starts the sentinel, the agent module the band's beat. Delete the three parts in `se/cmd/se/`. The module SDK must give a module a port into each workspace (values and calls).

Test: A hook call passes the sentinel with no part named in `se-hub`; the band's beat still arrives every 5 s.

Blocked by: MOD1.2, MOD1.9.
Relates: mb-89/SE#2670, mb-89/SE#2727, mb-89/SE#2731.

From: MOD1, mb-89/SE#2678.
```

---

## MOD1.13 Module entries in se.yaml

```markdown
---
id: MOD1.13
title: Module entries in se.yaml
group: MOD1
kind: feature
where: [se/internal/settings/, module folders]
estimate_min: 120
---

## Versions

| Version | Date | Event | What changed |
|---|---|---|---|
| v1 | 2026-12-17 | Initial version | Card made from MOD1 (mb-89/SE#2678), blessed at d71b8d2. |

# MOD1.13 Module entries in se.yaml

Outcome: each module's settings and port changes sit under its own entry in `se.yaml`, and `cfg get` finds each value there.

Why: MOD1 D7: top-level settings keys do not name the module they belong to.

Do: Read `config:` and `connect:` under each component; move the top-level module keys under their module. No migration code (DEC-U66): an agent moves the keys when the person asks.

Test: `cfg get` gives each value from its new place; a key of a module that is not a candidate gives an error.

Blocked by: MOD1.2.
Relates: mb-89/SE#2495.

From: MOD1, mb-89/SE#2678.
```

---

## MOD1.14 Completion of connect values

```markdown
---
id: MOD1.14
title: Completion of connect values
group: MOD1
kind: feature
where: [se/internal/lsp/]
estimate_min: 60
---

## Versions

| Version | Date | Event | What changed |
|---|---|---|---|
| v1 | 2026-12-17 | Initial version | Card made from MOD1 (mb-89/SE#2678), blessed at d71b8d2. |

# MOD1.14 Completion of connect values

Outcome: the editor offers, for a `connect:` value, only catalog names and module links whose type matches the port.

Why: MOD1 D8.

Do: The language server offers catalog names and `<module>.<port>` links whose type matches the port's type.

Test: A `connect:` value of the wrong type is not offered.

Blocked by: MOD1.13.
Relates: mb-89/SE#2542.

From: MOD1, mb-89/SE#2678.
```
