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

## Open

- None.
