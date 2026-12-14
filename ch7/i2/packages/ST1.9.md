---
id: ST1.9
title: Last TOML files to YAML
group: ST1
serves: [DEC-U57, DEC-U66]
in: [ST1.5]
where: [se/internal/process/, se/internal/state/, se/internal/api/format.go, se/internal/checks/rules.go, se/internal/guidance/correct.go, se/internal/testsel/suites.go]
estimate_min: 75
---
# ST1.9 Last TOML files to YAML

Outcome: SE keeps every file of its own in YAML, so a person or an agent writes the process model, the module list,
the corrections and the I/O suite record with the same YAML they use for `se.yaml`.

**Bottom line.** The four files that SE still parses by hand as TOML become YAML: `process/model.yaml`,
`modules.yaml`, `.se/corrections.yaml` and `.se/io-suites.yaml`. One small strict YAML reader in `api` reads all
four and checks the format line. The four hand-written TOML parsers and `state.StringArray` go. There is no
migration code and no reader for the old files (DEC-U66). After this, the only `.toml` file SE knows is
`cliff.toml`, which belongs to the release tool.

## For the person

- The new file names are `process/model.yaml`, `modules.yaml`, `.se/corrections.yaml` and `.se/io-suites.yaml`.
  An old `.toml` file is not read and nothing tells you about it. An agent ports an old project when you ask.
- The shapes stay the same, only the syntax changes. A list of tables becomes a YAML list under the same singular
  key: `step:`, `module:`, `correction:`. The I/O suite record is `suite:` with one entry per module: `{hash}`.
- The format names keep their number (`process/1`, `modules/1`, `corrections/1`, `io-suites/1`). Rejected: a new
  major number. Nothing old is read, so a new number protects nothing.
- `se correct` adds a correction by editing the YAML tree, so your comments and your `check:` lines stay.
- Risk: the project's own process model is now YAML, while the installed process is CUE (PS1.1). If the PS
  packages later want the project model in CUE too, this file moves once more.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | One reader `api.YAML(path, format string, b []byte, v any) error`: strict decode (`yaml.v3`, `KnownFields(true)`), then `api.Format` on the `format` field. A YAML error is `api.Unreadable` with the line YAML gives. | One place reads SE's own YAML files and checks their format. DEP2 swaps the YAML library later; then one file changes. | Four direct `yaml.Unmarshal` calls with four format checks. A reader in `state`: `api` is imported by all four callers and has no cycle. |
| D2 | `process/model.yaml` (`process/1`): `format`, `step:` a list of maps with the fields of `Step` (`id`, `name`, `inputs`, `owns`, `gate`, `repeatable`, `renamed_from`, `template`). An unknown key is refused, as before. Empty lists stay `[]`, not null, in the JSON answer of `E2.step`. | Same fields and same refusals as the old parser; `Step` gets `yaml` tags beside its `json` tags. | A project model in CUE now: the PS packages own that question, and the card asks YAML. |
| D3 | `modules.yaml` (`modules/1`): `format`, `module:` a list of `{name, folder, suite, io, blocks}`. An unknown key is refused. No file: no modules, as before. | Same fields as the old parser. | A map keyed by module name: the old file is a list and its order is the order of `ModuleOf`. |
| D4 | `.se/corrections.yaml` (`corrections/1`): `format`, `correction:` a list of `{id, words, check}`. Other keys in an entry are allowed and kept (the old reader kept them too). `se correct` decodes the file into a `yaml.Node`, appends one map to `correction:` and encodes it again. A new file starts with the format line. | ST1.5's way to write YAML (D3 there): comments and the person's `check:` lines stay. | Append text at the end of the file: it breaks when `correction:` is not the last key. Decode to structs and write the whole file: the comments go. |
| D5 | `.se/io-suites.yaml` (`io-suites/1`): `format`, `suite:` a map from module name to `{hash}`. A file that does not read gives "not stale", as before. | Same rule as the old reader. A map, because the old file had one section per module. | Top-level module keys: a module named `format` would clash. |
| D6 | Remove the four parsers (`parseModel`, `checks.Modules` body, `corrections`, the scan in `IOStale`) and `state.StringArray`. Port the paths in `files.go` (owners), `checkpoint.go`, `checks/formats.json`, `process/installed/steps.cue` (comment), `install/release/agents/se.md` and the tests and cases. | DEC-U52: a new path replaces the old one. | — |
| D7 | The retro text "registry/<name>.toml with replaces" names the manifest form, `registry/<name>.yaml`. | It tells an agent to write a TOML file that RG1.2 removed. | Leave it: it is a `.toml` string in SE's code, which the test T1 refuses. |

## Interfaces

- **Every `se` command that needs the process model: `state.Model(Files)`.** Reads `process/model.yaml` through the
  `Files` door (`Read`); no file gives the installed CUE process. Hub calls `E2.step {id}` → `Step`
  (`id, name, inputs, owns, gate, repeatable, renamed_from, template`) and `E2.gates {}` → list of step ids. The
  message types do not change.
- **The checks (`se check`) and test selection (`se test`): `checks.Modules(Files)`.** Reads `modules.yaml`;
  answers `[]Module{Name, Folder, Suite, IO, Blocks}`. No hub subject changes.
- **Person or agent: `se correct "<words>"`.** Reads and writes `.se/corrections.yaml` through `Files.Update`, owner
  E3 Guidance. Answer: `cli.Answer` as before ("kept as c-NNN; ..." or "c-NNN already kept; ...").
- **The checks: hub call `E7.io_stale {module, folder}` → `true` or `false`.** Reads `.se/io-suites.yaml`.
- **The format check `se-002`.** `checks/formats.json` names the four YAML paths with their formats.
- **Any agent:** `install/release/agents/se.md` names `.se/corrections.yaml`.
- No new CLI command, flag, NATS subject or MCP tool.

## Tests

- T1 `TestNoTOMLRead` (`se/internal/settings/notoml_test.go`, next to ST1.5's test): no non-test `.go` file under
  `se/` holds a string literal that ends in `.toml`, except `cliff.toml`.
- T2 `TestModelYAML` (`state`): a `process/model.yaml` with every field gives the same `[]Step` as the old TOML
  fixture gave (values written out in the test); an unknown key and a missing format line are `api.Unreadable`;
  a `process/model.toml` alone gives the installed process.
- T3 `TestModulesYAML` (`checks`): a `modules.yaml` with two modules gives both, in order, with `io` and `blocks`;
  an unknown key is refused; no file gives no modules.
- T4 `TestCorrectionsYAML` (`guidance`): `se correct` makes `.se/corrections.yaml` with the format line; a second
  correction keeps a comment and a `check:` line the person added; the same words again are "already kept".
- T5 `TestIOStaleYAML` (`testsel`): a hash in `.se/io-suites.yaml` that differs from the module's files is stale;
  an equal hash is not; a broken file is not.
- T6 `TestYAMLReader` (`api`): a newer major is `api.Newer`, another format and no format are `api.Unreadable`, an
  unknown key names its line.
- The old tests and the cases in `se/tests/cases/*.json` that hold these four files change to YAML, values
  unchanged (by a script, as ST1.5 did).
