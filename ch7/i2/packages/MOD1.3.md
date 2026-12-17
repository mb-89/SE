---
id: MOD1.3
title: Registry into the resolver
group: MOD1
kind: port
serves: [DEC-U88, MOD1 D3, MOD1 D14]
in: [MOD1.1]
where: [se/internal/resolve/, se/modules.go, "<each element's folder>/module.yaml"]
estimate_min: 120
---
# MOD1.3 Registry into the resolver

Outcome: each module's declaration lives in its own folder as `module.yaml`, the shared folder
`se/internal/registry/manifests/` is gone, and `se help` lists the same commands as before.

Bottom line: the nine manifests move to their elements' folders as `module.yaml`. The package `registry` becomes
`resolve`, the resolver's home in MOD1.2; its loader and refusals stay (MOD1 D14: `manifest/1` is the start). SE
finds the files with one embed pattern in the module root (`*/module.yaml` under `internal/` and `tools/`), which
names no module. The value `registry/manifests` keeps its readers; its live writer is the resolver's apply step
(MOD1.2).

## For the person

1. **What changes:** where the declarations live. Commands, help, settings and sentinel rules stay as they are.
2. **No point needs you.** The one choice: SE finds the files by a pattern, not a list, until MOD1.2's resolver
   reads them from the installed module folders.

## The moves

| Element | From | To |
|---|---|---|
| benchmark | `se/internal/registry/manifests/benchmark.yaml` | `se/tools/benchmark/module.yaml` |
| checks | `.../checks.yaml` | `se/internal/checks/module.yaml` |
| help | `.../help.yaml` | `se/internal/help/module.yaml` |
| learn | `.../learn.yaml` | `se/internal/learn/module.yaml` |
| pages | `.../pages.yaml` | `se/internal/pages/module.yaml` |
| process | `.../process.yaml` | `se/internal/process/module.yaml` |
| settings | `.../settings.yaml` | `se/internal/settings/module.yaml` |
| shell (Command line) | `.../shell.yaml` | `se/internal/cli/module.yaml` |
| work | `.../work.yaml` | `se/internal/work/module.yaml` |

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | Each manifest moves unchanged in content (template `manifest/1`) to `module.yaml` in its element's folder. | MOD1 D14: one file per module; the loader and refusals stay. | Rename the template now: MOD1.5 to MOD1.7 add fields; one change of format, later. |
| R2 | `se/modules.go` (package `se`, the module root) embeds `internal/*/module.yaml` and `tools/*/module.yaml` and gives them as one `fs.FS`. | Go embeds only below the embedding package; the root sees all; a pattern names no module (DEC-U88). | One embed per element package and a list of them: a shared list. |
| R3 | Package `se/internal/registry` is renamed `se/internal/resolve`; `Builtin()` reads `se.Modules()`; every import changes. The package's tests move with it. | MOD1 D3: the registry merges into the resolver. | Keep the name until MOD1.2: two renames. |
| R4 | A manifest's path in the loader's refusals and in the item fixtures becomes its new path; the fixtures are written again with `-update`. | The fixtures name the file. | |
| R5 | Nothing new writes `registry/manifests`; its readers keep their fallbacks. | MOD1.2's apply writes it. | A writer now, replaced by MOD1.2. |

## Tests

- T1 `TestHelpListsTheSameCommands` (card): the sorted names, purposes and places of every command from the moved
  files equal a golden list taken from the old files before the move.
- T2 `TestNoSharedManifestFolder` (card): `se/internal/registry/` does not exist.
- T3 `TestEveryModuleFileLoads`: `resolve.Builtin()` finds nine files, one per element, each in its element's
  folder.
- The existing `registry` tests pass as `resolve` tests.

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| The module files | the resolver | Go: `se.Modules()` in `se/modules.go` | - | an `fs.FS` at the module root `se/` |
| The built-in manifests | the registry, help, settings, sentinel | Go: `resolve.Builtin()` | - | `se.Modules()` and the root `se` |
| The manifest files | `resolve.Load` | Go: `resolve.Files(fsys)` | an `fs.FS` | each top `*.yaml` and each `*/*/module.yaml`, sorted |

## Red

- T1 passed before the move: it is the guard that the move keeps the commands.
- T2 `modules_test.go:44: manifests still exists`.
- T3 `modules_test.go:63: files [benchmark.yaml checks.yaml ...] in "se/internal/resolve/manifests"; want
  [internal/checks/mod...`.

## Open

- None.

## Design output

### For the person

- Outcome reached. Each element's declaration is `module.yaml` in its own folder. The folder
  `se/internal/registry/manifests/` is gone. `se --help` lists the same commands as before the move, byte for byte.
- No point needs you.

### What I built

- `se/modules.go`: package `se` at the module root embeds `internal/*/module.yaml` and `tools/*/module.yaml`.
- `se/internal/registry` is now `se/internal/resolve`. `Builtin()` gives `se.Modules()` with the root `se`.
  `Files()` finds the top `*.yaml` files and each `module.yaml` one level down, so the test folders still load.
- The nine manifests moved unchanged, except the comment that names the format's file.
- Fixtures written again with `-update`: each item path is now `se/<element folder>/module.yaml`.
- The remedy for a broken manifest now says "its module.yaml in the element folder".
- `testdata/commands.golden` and `modules_test.go`: T1 to T3.

### How it differs from the card

- Tests that named the old folder or file now name the new one: `gate_test.go` (old-tools.yaml),
  `imports_test.go`, `vale_test.go` and `manifest_test.go` (M1 counts files with `Files`). These are path fixes;
  each test checks the same thing.

### Live check

- `se --help` from a build before the move and from this build: equal. `se cfg get -h`, `se release -h` and
  `se benchmark run -h`: equal.

### Findings

- `se help <question>` answers "not built yet" on both builds: no element answers `help/ask` in the shell, though
  EX1.1 built the element. → new card: se help in the shell answers "not built yet"
- `ch6/i2/packages.yaml` still names the old folder. Chapter 6 is not changed. → no issue: MOD1.1 owns the record

### Time

- **Work:** 45 minutes: the rename, the moves, the embed, the loader, the tests and this file.
- **Overhead:** 20 minutes: two full suite runs, the live comparison, the report.
- **Lost:** 5 minutes: tests that read the old folder by name failed in the full run.
