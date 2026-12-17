---
id: DEP2
title: Dependency check
group: DEP
kind: tool
serves: [DEC-U57, DEC-U52]
in: [MSG1.7]
where: [se/go.mod, se/internal/checks/deps/, the 37 files that import gopkg.in/yaml.v3]
estimate_min: 90
---
# DEP2 Dependency check

Outcome: SE's Go module holds no dependency that nothing uses and no two dependencies that do the same job; a
check finds either at once.

Bottom line: SE imports `gopkg.in/yaml.v3` in 37 files, while CUE v0.18.1 already brings `go.yaml.in/yaml/v3` (the
maintained fork, same API) and `goccy/go-yaml`. The 37 files move to `go.yaml.in/yaml/v3`, and `gopkg.in/yaml.v3`
leaves `go.mod`. A new check rule `dep-001` fails when `go mod tidy` would change `go.mod` (an unused or a wrongly
marked module) and `dep-002` when two modules of one job are required directly. `fsnotify` is already direct since
night's CUE move, so that part of the card is done.

## For the person

1. **What changes:** one YAML library less in SE. Parsing stays the same: `go.yaml.in/yaml/v3` is the same code under
   its new home.
2. **The job table (decision P1):** "two modules do the same job" needs a list of jobs. It is a short table in the
   check: YAML (`gopkg.in/yaml.v3`, `go.yaml.in/yaml/v3`, `goccy/go-yaml`, `sigs.k8s.io/yaml`), JSON schema, HTTP
   routing, CLI flags. Only direct requirements count, so CUE's own two YAML libraries (indirect) are not a finding.
   Rejected: guessing jobs from module names.
3. **No network in the test:** the check runs `go mod tidy -diff` against the module cache; a test with an empty
   cache seeds a small module.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | Replace `gopkg.in/yaml.v3` with `go.yaml.in/yaml/v3` in all imports; `go mod tidy` removes the old one. | The card; one YAML library for SE's own code, the one CUE brings anyway. | `goccy/go-yaml`: another API, 37 files to rewrite. |
| D2 | `dep-001` (error): `go mod tidy -diff` gives a diff. The finding names each added, removed or re-marked line. | The card: "go mod tidy leaves no change". | A hand list of used modules. |
| D3 | `dep-002` (error): two direct requirements are in one row of the job table. | P1. | |
| D4 | The check runs in `se check` for `go.mod` and in SE's own test suite. It needs Go and the module cache, so it is skipped with a note where Go is missing. | Where `go.mod` changes. | CI only: SE has no CI (DEC26). |

## Interfaces

| Way | Who | Through what | What |
|---|---|---|---|
| The check | `se check`, the tests | rules `dep-001`, `dep-002` on `go.mod` | findings with the module and the remedy |

## Tests

- T1 `TestTidyLeavesNoChange` (card): on SE's own module, `go mod tidy -diff` gives nothing.
- T2 `TestUnusedModuleFinding` (card): a seeded module that nothing imports gives one `dep-001`.
- T3 `TestDuplicateJobFinding` (card): a seeded module that requires `gopkg.in/yaml.v3` and `go.yaml.in/yaml/v3`
  directly gives one `dep-002`.
- T4 `TestNoOldYAML`: no SE file imports `gopkg.in/yaml.v3`.

## Open

- P1: the job table. → mb-89/SE#2657
