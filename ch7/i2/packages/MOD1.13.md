---
id: MOD1.13
title: Module entries in se.yaml
group: MOD1
kind: port
serves: [DEC-U88, DEC-U66, MOD1 D7]
in: [MOD1.2]
where: [se/internal/settings/, se/internal/resolve/, se/internal/state/]
estimate_min: 150
---
# MOD1.13 Module entries in se.yaml

Outcome: `cfg get` gives each value from its new place, and a key of a module that is not a candidate gives an
error.

Bottom line: a project setting of a module moves from the top of `se.yaml` to that module's entry:
`components.se.config.<module>.<key>`. The key names stay (`finding.no-example`, `plan.repos`). Settings of the
core stay at the top; today that is `project.name`. `cfg set --project` writes the new place; an old top-level key
of a module gives an error that names its new place. There is no migration code (DEC-U66): an agent moves a
project's keys when the person asks. This repository's `se.yaml` holds only `project.name`, so it does not change.
Two points need you: P1 and P2.

## For the person

1. **P1 Which keys are the core's.** **Recommended:** only `project.name`, which names the project for every
   part; its declaration moves from Work to Settings, the configuration of the core. The other keys belong to the
   module that declares them: Checks (14, with `release.branch`), Learn (`private.list`), Settings
   (`component.release-notes`), Work (`plan.deadline`, `plan.repos`). A `guard.<rule>` key belongs to the module
   of its sentinel rule. Rejected: keep `finding.*` at the top; they are Checks' keys.
2. **P2 The form under a component.** MOD1.2 P2 put port changes under `components.se.connect` by
   `<module>.<port>`. **Recommended:** the same for settings: `components.se.config.<module>: {<key>: <value>}`.
   Rejected: flat `<module>.<key>` keys under `config`; a key already has dots.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| U1 | `settings.ReadProject` reads `project.name` at the top and `components.se.config.<module>` for the rest; a key there must be one its module declares. | MOD1 D7. | |
| U2 | A key under a module that is no candidate gives `settings.module.unknown`; a top-level key of a module gives `settings.key.moved` with the new place. | The card's test; DEC-U66. | Read the old place too. |
| U3 | `cfg set --project` writes the key under its module's entry, with the file's other lines kept. | One place per key. | |

## Tests

- T1 (card) `TestCfgGetFromNewPlace`: with `components.se.config.checks.finding.no-example: warn`, `cfg get
  finding.no-example` gives `warn`, source project.
- T2 (card) `TestKeyOfNoCandidate`: a key under `components.se.config.ghost` gives `settings.module.unknown`.
- T3 `TestOldPlaceRefused`: a top-level `finding.no-example` gives `settings.key.moved` naming the new place.
- T4 `TestCfgSetWritesNewPlace`: `cfg set finding.no-example warn --project` writes it under Checks' entry.
- The settings story cases pass (their `se.yaml` setups use the new form where they set a module's key).

## Open

- P1, P2 above.
- Two story cases set a module key at the top of `se.yaml`: `RF.json` (`release.branch: stable`, F15) and
  `RF.json` (`tests.background: "on"`, F30). They are tests of chapter 6, so changing their setup to the new form
  needs your yes. → mb-89/SE#2761

## Red

- T1: with the walk of `components.se.config` turned off, `finding.no-example` read its default.
- T2 and T3: with the place check turned off, neither refusal came.
- T4: with the project write turned off, `release.branch: stable` stayed at the top of `se.yaml`.

## Design output

### For the person

- Outcome reached on the paths that exist. `settings/effective` and `se config show` give each value from its
  new place, and a key under a module that is no candidate gives `settings.module.unknown`.
- `se cfg get` has no responder yet; ST1.2 builds it on `settings.ParseProject`, which reads the new place.
- Live path: in a new repository, `se.yaml` held `release.branch: old` at the top. `se config show` gave the
  default. `se config set release.branch stable --project` wrote it under `components.se.config.checks`, removed
  the old line and committed. `se config show` then gave `stable (project)`.

### What I built

- `resolve.Parameter.Core`. `project.name` moved from Work to Settings with `core: true`.
- `settings.ParseProject` reads `components.se.config.<module>`. `Resolve` refuses a misplaced key with
  `settings.key.moved` or `settings.module.unknown`, and the key does not apply.
- `state`: a project set writes a module's key under its module's entry. The project layer ignores a module's key
  at the top.
- `RF.json`: the four `se.yaml` setups of F15 and F30 use the new place. Their steps and answers are unchanged.
  F15 had `release.branch: stable` at the top, twice; F30 had `tests.background: "on"` and `false`. Each now
  sits under `components.se.config.checks`.
- `checks/guard_test.go`: the two `release.branch` rows of `TestGuardPushRelease` use the new place.
- Tests: T1 to T3 in `settings/place_test.go`; T4 `TestCfgSetWritesNewPlace` and `TestOldPlaceNotRead` in
  `state/config_test.go`.

### How it differs from the design input

- T4 sets `release.branch`, because the test schema of `state` has no `finding.*` keys.
- `TestOldPlaceNotRead` is new. The old reader of `/se-config` must agree with `settings/effective`.
- Keys that no module declares, such as `rule.*`, `step.*` and `learn.retro_every`, stay at the top. The other
  story setups therefore did not change.

### Findings

- `se cfg get` has no responder, so the card's Outcome cannot be seen on that command yet. → mb-89/SE#2496
- Two readers of settings exist: `state` and `settings`. Each one checks the place by itself. → mb-89/SE#2496

### Time

- **Work:** 110 minutes: the reader, the place check, the write, the tests, the story setups, the live run.
- **Overhead:** 15 minutes: this file and the report.
- **Lost:** 10 minutes: a restart of the container stopped the full suite.
