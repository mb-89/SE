---
id: ST1.9
title: Last TOML files to YAML
group: ST1
serves: [DEC-U57, DEC-U66]
in: [ST1.5]
where: [se/internal/process/, se/internal/state/, se/internal/io/files/files.go, se/internal/checks/formats.json, se/internal/api/format.go, se/internal/checks/rules.go, se/internal/guidance/correct.go, se/internal/testsel/suites.go]
estimate_min: 90
---
# ST1.9 Last TOML files to YAML

Outcome: SE has one process format, CUE, for its own process and for a project's process, and keeps its other
files in YAML. A person or an agent writes a project's steps in the same form as SE's installed process.

**Bottom line.** SE still parses four files by hand as TOML. The project's process model becomes CUE: the `.cue`
files in `process/`, in the form of `se/process/installed/steps.cue`, read by PS1.1's loader `process.Load`. The
other three become YAML: `modules.yaml`, `.se/corrections.yaml` and `.se/io-suites.yaml`, read by one strict YAML
reader in `api`. The four hand-written TOML parsers and `state.StringArray` go. There is no migration code and no
reader for the old files (DEC-U66). After this, the only `.toml` file SE knows is `cliff.toml`, which belongs to
the release tool.

## Versions

- v1: all four files to YAML.
- v2: the project's process model is CUE, read by PS1.1's loader; the other three stay YAML (the person's note).

## For the person

- Answer to your note: yes, the project's process model is CUE now, one process format only. A project writes
  `process/*.cue` with `uses: {...}` and `#Step`, as the installed process does. `parseModel` goes.
- The other three stay YAML: `modules.yaml`, `.se/corrections.yaml`, `.se/io-suites.yaml`. They are plain records
  with no definitions or parameters, and YAML is SE's data language (PS2.5). SE writes two of them, and YAML keeps
  the person's comments when SE writes.
- An old `.toml` file is not read and nothing tells you about it. An agent ports an old project when you ask.
- The YAML shapes stay the same as the TOML ones. Lists use the same singular key (`module:`, `correction:`).
  The I/O suite record becomes `suite:` with one `{hash}` entry per module. The format numbers stay at `/1`.
- A project's process replaces the installed one whole, as `process/model.toml` did. Rejected: adding the
  project's steps to the installed steps. That would be a new behaviour, and nothing asks for it.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | One reader `api.YAML(path, format string, b []byte, v any) error`: strict decode (`yaml.v3`, `KnownFields(true)`), then `api.Format` on the `format` field. A YAML error is `api.Unreadable` with the line YAML gives. | One place reads SE's own YAML files and checks their format. DEP2 swaps the YAML library later; then one file changes. | Three direct `yaml.Unmarshal` calls with three format checks. A reader in `state`: `api` is imported by all three callers and has no cycle. |
| D2 | The project's process is the `.cue` files directly in `process/` (`Files.List`, one level, as `installed/*.cue`). `state.Model` hands them to `process.Load` as an `fs.FS`, with the embedded schema `#StepDef`, and maps each `Use` to a `Step` as `installedModel` does (`gate` is `kind: "gate"`). With no `.cue` file there, the installed process stands. The first finding of the load is `api.Unreadable` with its file and line. | The person: one process format. PS1.1 already reads, checks and resolves CUE; no second reader. | YAML for the model (v1): two process formats. Reading sub-folders of `process/`: the installed process has none. All findings in one refusal: the old reader gave the first fault too. |
| D2a | `checks/formats.json` drops `process/`: a CUE file has no format line, and the schema `#StepDef` is its format. | se-002 would ask a format line of every `.cue` file. | A `format` field in CUE: `uses` is the only top field the schema knows. |
| D3 | The three other files stay YAML, not CUE. | They are flat records with no definitions, parameters or unification, which is what CUE adds. YAML is SE's data language (PS2.5). SE writes corrections and the suite record; `yaml.v3` nodes keep comments, CUE has no such edit in SE. | CUE for `modules.yaml`: a schema check is nice, but `KnownFields` already refuses an unknown key. |
| D3a | `modules.yaml` (`modules/1`): `format`, `module:` a list of `{name, folder, suite, io, blocks}`. An unknown key is refused. No file: no modules, as before. | Same fields as the old parser. | A map keyed by module name: the old file is a list and its order is the order of `ModuleOf`. |
| D4 | `.se/corrections.yaml` (`corrections/1`): `format`, `correction:` a list of `{id, words, check}`. Other keys in an entry are allowed and kept (the old reader kept them too). `se correct` decodes the file into a `yaml.Node`, appends one map to `correction:` and encodes it again. A new file starts with the format line. | ST1.5's way to write YAML (D3 there): comments and the person's `check:` lines stay. | Append text at the end of the file: it breaks when `correction:` is not the last key. Decode to structs and write the whole file: the comments go. |
| D5 | `.se/io-suites.yaml` (`io-suites/1`): `format`, `suite:` a map from module name to `{hash}`. A file that does not read gives "not stale", as before. | Same rule as the old reader. A map, because the old file had one section per module. | Top-level module keys: a module named `format` would clash. |
| D6 | Remove the four parsers (`parseModel`, `checks.Modules` body, `corrections`, the scan in `IOStale`) and `state.StringArray`. Port the paths in `files.go` (owners), `checkpoint.go`, `checks/formats.json`, `process/installed/steps.cue` (comment), `install/release/agents/se.md` and the tests and cases. | DEC-U52: a new path replaces the old one. | — |
| D7 | The retro text "registry/<name>.toml with replaces" names the manifest form, `registry/<name>.yaml`. | It tells an agent to write a TOML file that RG1.2 removed. | Leave it: it is a `.toml` string in SE's code, which the test T1 refuses. |

## Interfaces

- **Every `se` command that needs the process model: `state.Model(Files)`.** Lists `process/` and reads its `.cue`
  files through the `Files` door (`List`, `Read`), then calls `process.Load(fs.FS) (*Model, []msg.Finding)`. No
  `.cue` file gives the installed CUE process. A finding is the refusal `api.Unreadable{Path, Format, Cause}`. Hub calls `E2.step {id}` → `Step`
  (`id, name, inputs, owns, gate, repeatable, renamed_from, template`) and `E2.gates {}` → list of step ids. The
  message types do not change.
- **The checks (`se check`) and test selection (`se test`): `checks.Modules(Files)`.** Reads `modules.yaml`;
  answers `[]Module{Name, Folder, Suite, IO, Blocks}`. No hub subject changes.
- **Person or agent: `se correct "<words>"`.** Reads and writes `.se/corrections.yaml` through `Files.Update`, owner
  E3 Guidance. Answer: `cli.Answer` as before ("kept as c-NNN; ..." or "c-NNN already kept; ...").
- **The checks: hub call `E7.io_stale {module, folder}` → `true` or `false`.** Reads `.se/io-suites.yaml`.
- **The format check `se-002`.** `checks/formats.json` names the three YAML paths with their formats and no longer
  names `process/`.
- **Any agent:** `install/release/agents/se.md` names `.se/corrections.yaml`.
- No new CLI command, flag, NATS subject or MCP tool.

## Tests

- T1 `TestNoTOMLRead` (`se/internal/settings/notoml_test.go`, next to ST1.5's test): no non-test `.go` file under
  `se/` holds a string literal that ends in `.toml`, except `cliff.toml`.
- T2 `TestProjectProcessCUE` (`state`): `process/steps.cue` with every field (a gate, a repeatable step, a
  `renamed_from`, a `template`) gives the same `[]Step` as the old TOML fixture gave (values written out in the
  test). A use with an unknown field is `api.Unreadable` naming the file and line. A `process/model.toml` alone
  gives the installed process. `E2.step` answers empty lists as `[]`, not null.
- T3 `TestModulesYAML` (`checks`): a `modules.yaml` with two modules gives both, in order, with `io` and `blocks`;
  an unknown key is refused; no file gives no modules.
- T4 `TestCorrectionsYAML` (`guidance`): `se correct` makes `.se/corrections.yaml` with the format line; a second
  correction keeps a comment and a `check:` line the person added; the same words again are "already kept".
- T5 `TestIOStaleYAML` (`testsel`): a hash in `.se/io-suites.yaml` that differs from the module's files is stale;
  an equal hash is not; a broken file is not.
- T2a `TestProcessNoFormatLine` (`checks`): a `process/steps.cue` with no format line gives no se-002.
- T6 `TestYAMLReader` (`api`): a newer major is `api.Newer`, another format and no format are `api.Unreadable`, an
  unknown key names its line.
- The old tests and the cases in `se/tests/cases/*.json` that hold these four files change to CUE or YAML, values
  unchanged (by a script, as ST1.5 did).
