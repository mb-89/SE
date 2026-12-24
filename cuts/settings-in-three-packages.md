# The package settings is three packages

**A user notices nothing.** No code went with this cut: it only stands in other places.

| Package | What it has | Who needs it |
|---|---|---|
| `se/internal/settings` | The owner of `settings/effective`: `se cfg`, the parameters, the layers | The program, the agent, the sentinel, the help |
| `se/internal/settings/settingsfile` | What stands in `se.yaml` and in the file of a chat, and the levels | `process` and `state` |
| `se/internal/settings/component` | The components of a project and the editable tags | `sedoc` and `state` |

- **For whom it is different:** a developer. `settings.Tags`, `SetEditable`, `DropEditable`, `Editable`, `On`, `RunOf`, `Components`, `Pin` and `ReadLock` are in `component`.
  `NoLevel` and `NeedsReason` are in `settingsfile`. `LocalFile` is `sio.LocalFile`.
- **One name is written twice more:** `items/fields.go` and `process/part/steps.go` hold `"settings/effective"` as a text of their own, in place of `settings.Name`. So do
  `work`, `release`, `toolfile` and others already. `items` then imports nothing of the settings, and that is the one line that `between.yaml` is shorter: a name went over
  from an import to a text, and no dependence on the value went away.
- **The harm** of the one package: a change of `se cfg` reached 44 % of SE, because five modules read one constant or one file with it. Now it reaches 10 %.
- **The one rule:** who only looks into a settings file imports the package that reads the file, not the owner.
- **One order changed:** `se.local.yaml` with two faults, a key that does not belong there and an entry with no path, names the key first now (cfg-021). Before, the entry (cfg-022) came first where the key stands after `components` in the alphabet. Both are said, as before.
- **What is lost:** nothing. The file `replay-is-handed-in.md` has the step that goes with it.
- **Tests:** `components_test.go` moved with its code. The tests of `install` import `component` under the name `settings`.
- **How it comes back:** move the files of the two folders up, and rename the package in the callers.
