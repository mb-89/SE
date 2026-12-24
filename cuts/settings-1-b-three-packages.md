# The settings are three packages

**No user notices it.** For a developer: the names, the readers of the files and the values in force stay in `se/internal/settings`. The owner of
`settings/effective` (`cfg get`, `cfg set`, `cfg reset`, `Service`, `Fresh`, `Replay`) stands in `settings/effective`, and the components of a
project (`Pin`, `Editable`, the tags) in `settings/components`.

- **The harm it prevents:** a change of `cfg set` reached 44 % of SE, though only the shell and the agent's door start the owner.
- **The one rule:** who only reads a name of the settings does not import their owner.
- **What is lost:** nothing. The tests moved with their code, and each stands under its old name in the new folder.
- `state.Restored` gets `effective.Replay` handed in from `se/internal/app/app.go`, so `state` does not import the owner.
- Three lists name the new package beside the old one: `se/tests/modules/testdata/between.yaml` (agent, sentinel, shell), `se/internal/app/testdata/pending.yaml`
  (hook) and `se/cmd/se/testdata/unreached.yaml`. `between.yaml` says that it only shrinks. It got three lines for one package that is now two. In `pending.yaml` the import is
  new for `app`: `state` had it before.
- **Back:** move the files into `se/internal/settings` again.
