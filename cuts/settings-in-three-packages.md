# The package settings is three packages

**A user notices nothing.** No code went with this cut: it only stands in other places.

| Package | What it has | Who needs it |
|---|---|---|
| `se/internal/settings` | The owner of `settings/effective`: `se cfg`, the parameters, the layers | The program, the agent, the sentinel, the help |
| `se/internal/settings/settingsfile` | What stands in `se.yaml` and in the file of a chat, and the levels | `process` and `state` |
| `se/internal/settings/component` | The components of a project and the editable tags | `sedoc` and `state` |

- **For whom it is different:** a developer. `settings.Tags`, `SetEditable`, `DropEditable`, `Editable`, `On`, `RunOf`, `Components`, `Pin` and `ReadLock` are in `component`.
  `NoLevel` and `NeedsReason` are in `settingsfile`. `LocalFile` is `sio.LocalFile`.
- **The harm** of the one package: a change of `se cfg` reached 44 % of SE, because five modules read one constant or one file with it. Now it reaches 10 %.
- **The one rule:** who only looks into a settings file imports the package that reads the file, not the owner.
- **What is lost:** nothing. `state.Restored` gets the function `settings.Replay` handed in by `app`, its one caller.
- **How it comes back:** move the files of the two folders up, and rename the package in the callers.
