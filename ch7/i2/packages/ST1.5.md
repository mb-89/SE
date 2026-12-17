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
- `se cfg set` and the chat layer write YAML: `se.yaml` and `.se/sessions/<chat>.yaml`. A value changes where it
  is, nested or dotted, and the comments stay. A new key goes at the end of the deepest block it belongs to, dotted.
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
| D3 | A write (`cfg set`, `reset`) edits the YAML node tree of the file (`yaml.v3` nodes): the value changes where it is, nested, dotted or in the long form, with its comments. A new key goes at the end of the deepest map its key starts with, with the rest of the key dotted. No format line is written. | The old TOML code kept the layout; a node edit does the same with no line parser. ST1.1 refuses an unknown top key such as `format`. | Rewrite the whole file on a nested key: the comments go. A hand line editor for YAML: a second parser. |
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
- **The check `se-002` (format lines).** `se.yaml` and `.se/sessions/` leave C41's format table
  (`checks/formats.json`): YAML settings have no format line.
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
- T6 `TestDoorAppliesInstalledLists` (`checks`, old test, now YAML): an edited list applies; a broken list gives
  `se-008` naming `checks/git.yaml`.
- T7 `TestRetroReadsYAMLReleaseRecord` (`learn`) and `TestReleaseTags` (`land`, old test): the record is
  `.se/releases/<v>.yaml` with `format: release/1`, and the retro reads its `missed` list.
- The old tests that name `se.toml` as the settings file or marker change to `se.yaml`.

## Red

- T1 `TestNoTOMLLibrary`: `go.mod names github.com/BurntSushi/toml`, and `internal/checks/blocklist.go`,
  `internal/learn/retro.go`, `internal/state/setting.go` import it.
- T2 `TestSeYamlMarksTheProject`: `with only se.toml: SE`.
- T3 `TestLayersReadSeYaml`: `nested: {Value:error Scope:default} <nil>`.
- T4 `TestSetWritesSeYaml`: `se.yaml "# the team agreed\nrule:\n  tst-002:\n    level: warning # for now\n":
  map[rule.tst-002.level:{Value:warning Why: By:}] []` (the set wrote `se.toml`).
- T5 `TestNewWritesSeYaml`: `no se.yaml: not found`.
- T6 `TestDoorAppliesInstalledLists` with YAML lists: `an entry added to the list: {Kind:0 ...}` and `se-008: []`.
- T7 `TestRetroReadsYAMLReleaseRecord`: `missed: []`; `TestReleaseTags`: `record "" not found`.

## Design output

### For the person

- Outcome reached: SE reads and writes its settings only in `se.yaml`, and the TOML library is gone from `go.mod`.
- `se.yaml` marks an SE project. A folder with only `se.toml` is "foreign", with no word about the old file.
- `se cfg set` edits `se.yaml` in place: nested keys stay nested, comments stay. A new key is added dotted.
- The shell block lists and the release records are YAML too; their texts did not change.
- Dropped at bless: the migration code, its refusals, the round trip check and its log line. No `se.toml` of SE's
  own existed, so nothing was converted by hand.
- Risk: four files SE parses by hand stay TOML (`process/model.toml`, `modules.toml`, `.se/corrections.toml`,
  `.se/io-suites.toml`). They need no library; a later package moves them.

### What was built

- `se/internal/state/setting.go`: the project layer is `se.yaml`, the chat layer `.se/sessions/<chat>.yaml`. Reading
  uses ST1.1's `settings.ParseProject`. Writing (`set`, `unset`, `render`) edits `yaml.v3` nodes (`tree`, `find`,
  `keep`, `encode`). The TOML reader (`TOML`, `flatten`, `settings`), the line scanner (`scan`, `depth`, `edit`) and
  `notTOML` are gone; `notYAML` takes the place of `notTOML`.
- `se/internal/state/config.go`: no "written whole" warning; "already set" compares the value, not the bytes.
- `se/internal/state/mode.go`, `new.go`: the marker and the new project's file are `se.yaml`.
- `se/internal/io/files/files.go`: `se.yaml` is owned by E2 in place of `se.toml`.
- `se/internal/checks/blocklist.go` and `se/internal/install/release/checks/*.yaml`: the four shell block lists in
  YAML, same entries; the files list guards `se.yaml`. `guard.go`: a folder entry stands as `chat.yaml`.
- `se/internal/checks/formats.json`: `se.toml` and `.se/sessions/` leave the format table.
- `se/internal/land/release.go`, `se/internal/learn/retro.go`: the release record is YAML.
- `se/go.mod`, `go.sum`: `github.com/BurntSushi/toml` removed (`go mod tidy`).
- Tests: `settings/notoml_test.go`, `state/seyaml_test.go`, `learn/release_record_test.go`. The old tests and the
  cases in `se/tests/cases/*.json` that named `se.toml` or held TOML settings now use `se.yaml` and YAML
  (converted by a script, values unchanged). `TestSettingsAreTOML` became `TestSettingsAreYAML`.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass; `SE_REAL=1` passes for `internal/io`, `checks`, `state`
and `tests`.

### Differences from the design input

- D3 changed in the build: the first plan rewrote the file for a nested key. The node edit keeps nesting and
  comments, so there is no whole-file rewrite and no warning for it.
- The check `se-002` no longer asks a format line of `se.yaml` and of chat files (not in the design input).
- The case runner's chat step (`tests/runner_test.go`, `chatFiles`) writes `.se/sessions/<chat>.yaml`.

### Findings for later packages

- `process/model.toml`, `modules.toml`, `.se/corrections.toml` and `.se/io-suites.toml` are TOML read by hand
  (`state.StringArray`, `checks.Modules`). `cliff.toml` is the release tool's own format. DEC-U66 and DEC-U57 point
  to YAML for SE's own files; a later package should move the four.
- ST1.2 (`cfg set`): the node editor (`Schema.set` in `state/setting.go`) can move into `settings` when the old
  `state` layers go.
- The dependency check of DEC-U57 can now pass for TOML; `notoml_test.go` is a stand-in until that check exists.
- `ch8/*.md` and `ch5/i2/records.md` still name `se.toml` and the library in history text; left as history.

## Open

None.
