# The installer

`RUNME setup` installs, lists, upgrades, repairs and removes SE and its components. It is a Go module of its own,
`se/installer`, joined to SE's module by `se/go.work`. SE's module never imports it: a test says so
(`TestSEImportsNoInstaller` in `se/internal/installed`).

- `install/`: the installer's work. It writes the installation folder (`~/.se`): the programs, the lockfile
  `apm.lock`, and each installed module as a folder `modules/<module>/` with its `module.yaml` and its program.
- `runme/` and `cmd/runme/`: the program behind the `RUNME` script. `RUNME setup` is the installer; every other
  command goes to `se`.

SE reads what the installer wrote through `se/internal/installed` (the lockfile) and the resolver
(`resolve.Installed`, the module folders).

An installed module's `module.yaml` has, besides the manifest rows, a `program:` row when it has a program of its own:

```yaml
program: {file: echo, version: 1.0.0, names: [echo/ask]}
```

The hub starts that program for each project whose `components` name the module.
