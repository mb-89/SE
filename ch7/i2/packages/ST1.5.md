---
id: ST1.5
title: se.toml migrated
group: ST1
serves: [DEC-U13]
in: [ST1.1]
where: [se/internal/settings/migrate.go]
estimate_min: 60
---
# ST1.5 se.toml migrated

**Bottom line.** When the Settings element first reads a project that still has `se.toml`, it moves every value
into `se.yaml` and removes `se.toml`. Nobody runs a command (Q6). It removes `se.toml` only after it reads the values
back from `se.yaml` and they are equal. If it cannot move a value safely, it changes nothing and says why.

For the person:

- SE moves `se.toml` to `se.yaml` by itself, on the first settings read of the new version. There is no command for
  it. The next checkpoint commits the change; the migration does not commit.
- Comments and the layout of `se.toml` are lost. Only the keys and their values move, as nested YAML, sorted by key.
- If a project has `se.yaml` and `se.toml` with different values, SE changes neither file. Each settings read then
  gives a refusal that tells you to move the rest by hand and delete `se.toml`. Rejected: a merge where one file
  silently wins.
- Risk: old SE code still uses `se.toml` as the project marker (`state/mode.go`) and writes it in `se new`. After the
  move, that old code sees no project. This package does not change it; a finding asks a later package to switch
  the marker to `se.yaml` (DEC-U13).

## What the package does

`Migrate` looks for `se.toml` at the top of the project. With no `se.toml` it does nothing. Else it reads the TOML,
writes the same keys and values to `se.yaml`, reads `se.yaml` back through ST1.1's `ParseProject`, compares each
value, and removes `se.toml`. It logs one line for the move. A second run finds no `se.toml` and does nothing, so the
move happens once.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| M1 | `Writer.Write` (ST1.1) calls `Migrate` before it reads `se.yaml`, when the writer has a `Files` door. A run with no `se.toml` costs one failed read. | D6 of ST1: "on first start of this version", no manual step (Q6). The writer is the one reader of `se.yaml`. | A command `se cfg migrate`: a person must remember it. The installer: it does not run per project. |
| M2 | Read TOML with `github.com/BurntSushi/toml` (already in `go.mod`); flatten the tables as old SE does (`state/setting.go`, `TOML`, `flatten`). Port the two functions; do not import `state`. | Port, do not reinvent. `settings` must not depend on the old `state` package. | Import `state.TOML`: a new element on old code. A new TOML reader. |
| M3 | Write `se.yaml` nested (`rule:` then `links:` then `level:`), keys sorted, with `yaml.v3`. Strings, integers, floats, booleans and arrays keep their type. A TOML date or time becomes text: a local date `YYYY-MM-DD`, any other time RFC 3339. | ST1.1 resolves the nested form; it is the form a person writes by hand. ST1.1's `text` type takes a date as `YYYY-MM-DD`. | The dotted form: harder to read. YAML timestamps: ST1.1 treats them as dates only. |
| M4 | The TOML key `format` (`settings/1`, old SE's file format line) is dropped. | It is the format of the TOML file, not a setting. ST1.1 would refuse it as an unknown key. | Carry it as `template:`: the template is a later package's mark. |
| M5 | Order: write `se.yaml`, read it back, compare, then remove `se.toml`. If any step fails, `se.toml` stays. | No value may be lost (G4 of ST1). A failed write leaves the old file in force. | Remove first, or rename the file: a crash in between loses values. |
| M6 | Both files there: if every value of `se.toml` is already in `se.yaml` and equal, remove `se.toml` (a move cut short by a crash). Else change nothing and give a Q5 refusal. | It makes the move safe to repeat. A person's hand edit in `se.yaml` must not be overwritten. | Merge, with `se.yaml` winning: a value from `se.toml` is lost without a word. |
| M7 | `se.toml` that is no TOML: change nothing, give a Q5 refusal with the parse error. | The person fixes the file; nothing is guessed. | Skip the bad lines: values are lost. |
| M8 | Write and remove as `E2 Session and state`, the owner of `se.toml` in `files.Default`. Add `se.yaml` under the same owner. | The file rules (C02) check the owner. Settings is E2's successor for these files. | A new owner `Settings`: it must take `se.toml` from E2, and old tests check that table. |
| M9 | Log one line of kind `operation` through `settings.log` (`log/append`): `se.toml migrated to se.yaml: <n> values`. | F11.c: each settings change is logged. The port is in `ports.yaml`. | No log: the file change is then visible only in Git. |
| M10 | No commit. The next checkpoint commits `se.yaml` and the removal of `se.toml`. | `settings` has no `vc` port. ST1 D6 says "in the same checkpoint". | An own commit: a new port for one call. |

## Interfaces

- **In: the settings element (hub instance `settings`) calls `Migrate`.** Go call inside the package:
  `Migrate(f sio.Files) (Result, []*msg.Refusal, error)`. `Writer.Write` calls it when `Writer.Files` is not nil.
  `Result` has `Moved int` (the number of values) and `Done bool` (a file changed). No person, agent or other module
  calls it directly.
- **Door `se-yaml` (`sio.Files`, `ports.yaml` `io: [se-yaml]`).** `Read("se.toml")`, `Read("se.yaml")`,
  `Write("se.yaml", data, "E2 Session and state")`, `Remove("se.toml", "E2 Session and state")`.
- **Out: `settings.log` to `log/append` (hub call).** Ask `msg.Log` with `kind: operation`, `session` (the caller's,
  or `se`), `text: "se.toml migrated to se.yaml: <n> values"`. Answer: `msg.Log`. Only when a file changed.
- **Out: refusals.** `msg.Refusal` (cause, expectation, remedy) on the list `Writer.Write` already gives, for M6
  and M7. Example cause: `se.toml and se.yaml both set rule.links.level, with different values`. Remedy: `move the
  values of se.toml into se.yaml by hand, then delete se.toml`.

## Tests

In `se/internal/settings/migrate_test.go`, with an in-memory `sio.Files` fake and a fake hub port:

- T1 `TestMigrateMovesEveryValueOnce` (card): a `se.toml` with a string, an integer, a float, a boolean, an array, a
  date and a nested table. After one run `se.toml` is gone and `ReadProject` gives every value; a second run
  changes nothing.
- T2 `TestMigratedValuesResolve`: after the move, `Resolve` gives `rule.links.level` with source `project`.
- T3 `TestFormatLineIsDropped`: `format = "settings/1"` does not reach `se.yaml`, and `ParseProject` gives no refusal.
- T4 `TestBrokenTomlChangesNothing`: both files as they were, one Q5 refusal.
- T5 `TestConflictChangesNothing`: `se.yaml` with another value for a key: both files as they were, one Q5 refusal.
- T6 `TestInterruptedMoveIsFinished`: `se.yaml` already holds every value: `se.toml` is removed, `se.yaml` unchanged.
- T7 `TestFailedWriteKeepsToml`: the fake refuses the write of `se.yaml`: `se.toml` stays, the error comes back.
- T8 `TestNoTomlNoChange`: no `se.toml`: no write, no log line.
- T9 `TestWriterMigratesFirst`: `Writer.Write` with a `Files` door and only `se.toml` writes `settings/effective`
  with the migrated value and logs one line.

No contract test is new: `log/append` has no row for ST1.5 in `verification.md`, and the call uses `msg.Log` as
the contract has it.

## Open

1. **The project marker (finding).** `state/mode.go` (C13) and `state/new.go` still use `se.toml`. DEC-U13 says
   `se.yaml` marks the project. A later package must switch both. Until then, no `se` entry point wires
   `Writer.Files`, so the migration does not run in real use.
2. **Records.** The brief names DEC-U49 to DEC-U51; `ch5/i2/records.md` in the base ends at DEC-U46. I followed the
   brief for those (estimate, replies, version list).
