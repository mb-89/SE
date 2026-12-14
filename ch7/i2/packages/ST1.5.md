---
id: ST1.5
title: se.toml migrated
group: ST1
serves: [DEC-U13, DEC-U66, DEC-U57]
in: [ST1.1]
where: [se/internal/state/setting.go, se/internal/state/config.go, se/internal/state/mode.go, se/internal/state/new.go, se/internal/checks/blocklist.go, se/internal/learn/retro.go, se/internal/land/release.go, se/go.mod]
estimate_min: 120
---
# ST1.5 se.toml migrated

Outcome: SE reads and writes its settings only in `se.yaml`, and SE has no TOML reader and no TOML library left.

**Bottom line.** SE's own code moves from `se.toml` to `se.yaml` once, by hand in this package. Every use of the TOML
library goes: the settings layers, the shell block lists and the release records become YAML. Then
`github.com/BurntSushi/toml` leaves `go.mod`. There is no migration code: a project with only `se.toml` is no SE
project (DEC-U66).

## For the person

- `se.yaml` marks an SE project; `se.toml` no longer does. A folder with only `se.toml` is "foreign". Nothing tells
  you about the old file; an agent ports an old project when you ask (DEC-U66).
- `se cfg set` and the chat layer write YAML: `se.yaml` and `.se/sessions/<chat>.yaml`. A value on its own top-level
  line is changed in place; a value nested in a block is written by rewriting the file, without its comments, as the
  old TOML code did for inline tables.
- To drop the library, two more TOML readers go: the four shell block lists of the installation (`checks/*.yaml`)
  and the release records (`.se/releases/<version>.yaml`). Rejected: keep the library for them (DEC-U57 asks it gone).
- Files that SE parses by hand with no library stay TOML: `process/model.toml`, `modules.toml`,
  `.se/corrections.toml`, `.se/io-suites.toml`, and `cliff.toml` (the release tool's own format). A finding names them.

## Changes at bless

The person blessed with changes (DEC-U66, no backwards compatibility): convert SE's own `se.toml` files to `se.yaml`
once, then delete the TOML reader and the TOML library from `go.mod`; no migration code, no refusal message, no
detection of an old file. Dropped from the first design: `Migrate` and `migrate.go` (M1), the round trip check (M5),
the finish of a cut-short move and the refusal when both files differ (M6), the refusal for broken TOML (M7), the
log line (M9). The repository holds no `se.toml` of its own: only test fixtures and code name it.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | The old settings layers (`state/setting.go`) read `se.yaml` with ST1.1's `settings.ParseProject`, then flatten each value to the text a layer keeps. The keys `template` and `steps` are skipped, as in ST1.1. | One YAML reader for one file (DEC-U52: port over, remove the old). The long form `{value, why, by}` and both key forms then work in the old code too. | A second YAML reader in `state`. |
| D2 | The chat layer file is `.se/sessions/<chat>.yaml`, same format. | Same reader; no TOML left. | Keep the chat layer in TOML: it needs the library. |
| D3 | A write (`cfg set`, `reset`) changes the line `<key>: <value>` at column 0 in place, or appends it. A key set nested is written by rewriting the whole file in dotted form, and the answer says why. No format line is written. | The old TOML code did the same for inline tables (`Schema.set`, `whole`). ST1.1 refuses an unknown top key such as `format`. | A YAML node editor that keeps nesting and comments: ST1.2 builds `cfg set` anew. |
| D4 | `state.Mode` and `se new` use `se.yaml`. `files.Default` owns `se.yaml` by E2, not `se.toml`. | DEC-U13: `se.yaml` marks the project. | Accept either file: DEC-U66. |
| D5 | The shell block lists become `checks/<module>.yaml`, read with `yaml.v3`: `format: blocklist/1`, `module`, `entry:` a list of `{match, do, cause, remedy}`. The texts stay the same. | The library must go; `yaml.v3` is in `go.mod` already. | Hand-parse TOML: a new TOML reader. |
| D6 | The release record is `.se/releases/<version>.yaml` (`format: release/1`, `version`, `branch`, `report`, `missed`), written and read with `yaml.v3`. | Its only reader used the library. | Keep a TOML writer and a hand reader. |
| D7 | Remove `github.com/BurntSushi/toml` from `go.mod` and `go.sum` (DEC-U57). | The person's change. | — |

## Interfaces

- **Person or agent: `se cfg` (`/se-config`).** `se cfg set <key> <value> [--project]`, `reset`, `show`: unchanged
  commands; they now read and write `se.yaml` and `.se/sessions/<chat>.yaml` through the `Files` door
  (`Read`, `Write`, by `E2 Session and state`). Answers: `cli.Answer` as before.
- **Every `se` command: `state.Mode`.** Reads `se.yaml` through `Files.Read`; "SE" or "foreign".
- **`se new <name>`.** Writes `se.yaml` (empty settings) in the new folder.
- **The shell door (`checks`).** Reads `checks/<module>.yaml` of the installation (`install.File`). A list that does
  not read gives finding `se-008` as before.
- **`se push release` (land) and the retro (learn).** Land writes `.se/releases/<version>.yaml`; the retro reads its
  `missed` list.
- No hub subject, MCP tool or message type changes. ST1.1's `settings/effective` already reads `se.yaml`.

## Tests

- T1 `TestNoTOMLLibrary` (`se/internal/settings/notoml_test.go`): `go.mod` names no `BurntSushi/toml`, and no `.go`
  file under `se/` imports it.
- T2 `TestSeYamlMarksTheProject` (`state`): a repository with `se.yaml` is "SE"; one with only `se.toml` is "foreign".
- T3 `TestLayersReadSeYaml` (`state`): a nested and a dotted key in `se.yaml` resolve with scope `project`; a chat
  file `.se/sessions/<chat>.yaml` beats it.
- T4 `TestSetWritesSeYaml` (`state`): `se cfg set --project` writes `se.yaml`, and `settings.ParseProject` reads the
  value back.
- T5 `TestNewWritesSeYaml` (`state`): `se new` makes `se.yaml`, no `se.toml`.
- T6 `TestShellBlockListsAreYAML` (`checks`): the installed lists read with no `se-008` finding.
- T7 `TestReleaseRecordIsYAML` (`land`, `learn`): the record is `.se/releases/<v>.yaml`, and the retro reads its
  `missed` list.
- The old tests that name `se.toml` as the settings file or marker change to `se.yaml`.
