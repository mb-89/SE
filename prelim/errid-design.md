# The errors of a module stand in the module

**Provisional.** A design, no build; nobody builds it before the research on many repositories has its result. Read at
main `4205a59`. It touches MOD1 (#2678) and MOD2 (#2863).

**Bottom line.** Each module gets its constants in a small package of its own. That alone saves little: a new error
reaches about 2222 tests in place of 2403. The reason is `module.yaml`: it is built into a package that most others
import. If the errors also become data that the programs hand over, it is between 1840 and 2105. The gain is more in the
structure: new errors of two modules no longer meet in one file.

## 1. What is there today

- **The register** is the list `errors:` in each `module.yaml`. 17 of the 28 modules have one, with 417 entries.
- **The generator** is a test, `se/internal/errid/errid_test.go`. With `--update` it writes `ids_gen.go` beside it: one
  constant for each entry, and the lists `Rules()` and `Errors()`. The type `ID` stands in `errid.go`, `Entry` in `entry.go`.
- **`se help <id>`** reads data already: `se/internal/resolve/manifest.go` makes a help entry of each error, and
  `se/internal/help/help.go` finds it. `se/internal/settings/levels.go` reads the same data.
- **Who imports `errid`:** 56 of 114 packages, tests included. Nearly all want constants, for `msg.Refuse`, `cli.Refuse`
  and `cli.Fail`. `checks` and `state` also read the lists, for levels and expectations.
- **The checks:** `err.shape` (`se/internal/checks/errshape/`) finds an error without an ID or a remedy. `manifest.cue`
  in `resolve` holds the form of an entry. `Load` in `manifest.go` refuses what two modules declare.

## 2. What holds each promise

| Promise | Held today by | In the design |
|---|---|---|
| An error with no registered ID does not compile | The type of the constants is private to `errid`. `errid.Read("x")` and `nil` compile; `err.shape` finds them. | Choice 1 |
| A number is never given again | `TestNoNumberIsGivenTwice`: each number below the highest is an entry or stands in `gone:`. | The same, for each module |
| An old ID leads to the new one | `was:` in the entry, read by help and settings; `TestHelpOfAnOldID`. | Unchanged |
| Two modules cannot take one number | The number carries the module's `short:`. `Load` refuses a `short:`, ID or name that two modules have. | Unchanged |

Two gaps exist today, found by reading:

- Someone removes the entry with the highest number and forgets `gone:`. No test fails, and the next error gets that
  number. A key `last:`, the highest number ever given, closes this.
- `se test` does not run the tests of `errid` when only a `module.yaml` changes. A forgotten `--update` then shows only
  in CI, or where the constant is used. For the 96 rules, a test of `settings` finds it.

## 3. The design

**Constants.** Each module with errors gets one generated package, named by its `short:`. For `vc` it is
`se/internal/vc/vcid`, and code writes `vcid.VcGit`. It holds constants only, and imports only `errid`.

**The type.** `errid` keeps `ID`, `Text`, `Read`, `Name` and `Entry`. It changes only with its interface: it is a library.

**The register is data.** `Rules()` and `Errors()` go. `checks` and `state` get the entries as a value from the program
that starts them.

**The errors stand apart from `module.yaml`** (choice 2), in `errors.yaml` beside the constants. A second collector holds
these files, and only programs and tests import it. Go builds in only files below a package's own folder. So the
collector is two small packages, in the folders `se/internal` and `se/tools`. They name no module.

**The same way out for `module.yaml`?** `se/modules.go` builds in every `module.yaml`, and `resolve` and `install` import
it, so each change there reaches 2168 tests. Handing it over from the programs serves only partly, to about 1718 at best,
for many tests read the real manifests themselves.

**Import cycles.** The constants cannot stand in the main package of a module. `hub` imports `msg`, and `msg` gives errors
of the module `hub`. A package that imports only `errid` cannot close a circle.

**Packages in no module.** Only the root package `se` is in none, and it gives no error. The packages that nearly all
others import (`msg`, `io`, `api`, `resolve`) belong to `hub`. So its package `hubid` reaches as many as `ids_gen.go` today.

**Errors of another module.** 61 constants are used outside their module. Five of them are used by the core, in `resolve`
and `api`: `SettingsParamSchema`, `SettingsParamNoDefault`, `StateFormat`, `StateNewer` and `SeUnexpected`. The core may
not build from another module, and `TestCoreNamesNoModule` holds that. These five move to `hub` with new numbers, and
`was:` leads there from the old ones. The other uses stay until MOD2, which forbids an import from module to module.

**Other ways, and why not:**

- *The packages stand below `errid`* (`se/internal/errid/internal` holds the type). The compiler then keeps the first
  promise. But a module's constants stand outside its folder, and a module in its own repository could have none.
- *No constants: code gives the text `"vc-001"`, and `err.shape` looks it up.* A wrong ID compiles: the promise is gone.

**In one repository or in many.** The design holds either way.

- *The number:* the module gives it, from its own list. No common file is needed for that. Only the `short:` must be
  unique. With many repositories one small list of them stands with the kit, and changes only for a new module.
- *The register:* it comes together from the folders of the installed modules when SE starts, not in a build. A clash
  shows only then, so SE must refuse the newer module alone. Today `Load` refuses everything.
- *The library:* `errid` is part of the kit and has a version. No module can take a constant from another one.

**Choices that are the person's:**

1. A constant in another package needs a public type, so `errid.Known("x")` compiles anywhere, as `errid.Read("x")` does
   today. Is the check `err.shape` enough, or must the compiler hold it? Proposal: the check is enough.
2. MOD1, decision D14, wants one file for each module. `errors.yaml` breaks that. Proposal: do not split now; MOD2 reads
   the manifests from disk and may make it needless.
3. Is it worth it? Proposal: steps 1 to 3 for the structure only, once the research has its result. They save about 8 %.

## 4. What it saves

Of the last 25 first-parent commits, 2 changed `ids_gen.go`. The other 23 save nothing.

| Commit | Tests | `ids_gen.go` reached | After step 3 or 4 |
|---|---|---|---|
| `7a3a7b1`, one new error of `hub` | 2428 | 2381 | 2378 |
| `2ba8c60`, new numbers for all modules | 2419 | 2372 | 2372 |

So for these 25 the saving is nearly nothing. The other files of `7a3a7b1` alone reached 2334 tests.

What does one new error reach? This is the mean over the 417 errors, at `4205a59` with 2450 tests:

| New error in | Today | After step 3 | After step 4 |
|---|---|---|---|
| mean | 2403 | 2222 | 1840 to 2105 |
| `log` | 2403 | 2168 | 858 to 1934 |
| `vc` | 2403 | 2176 | 1783 to 2050 |
| `checks` | 2403 | 2188 | 1895 to 1981 |
| `settings` | 2403 | 2185 | 2185 |
| `cli` | 2403 | 2206 | 2206 |
| `hub` | 2403 | 2400 | 2400 |

`hub`, `settings` and `checks` hold 231 of the 417 errors, and most others build from them.

**How exact.** Today's numbers come from `go list` and the rule of `goModuleTests` (`se/internal/testsel/golang.go`). A
second count, made apart, gave the same. Tests are Go tests that `se test` runs by default. No test ran. The other columns
are a model: each use of a constant becomes an import. The higher number holds when `msg/kit` imports the collector.
It would have to, for it makes a test value from the built-in manifests.

**With the contract stop**, a change of `ids_gen.go` could end at `hub`, and most of this saving would come from the stop.

## 5. The way there

Each step is to be green alone.

1. `errid` gets the public type. `err.shape` learns the new packages and allows the type only in generated files. The
   generator can write a package for one module. `last:` closes the first gap. The five errors of the core move to `hub`.
2. One module at a time: its constants move, and a script rewrites the uses. `ids_gen.go` keeps the entries with the ID as
   text, for `errid` must not import `vcid`. Start with `log`, end with `hub`. Two tests need a rule for the new packages:
   `TestRouterHasNoElements` and `TestOnlyPendingCommandsImportModules`.
3. `checks` and `state` take the entries as a value, with `expects:`. `ids_gen.go` goes. Only now does a test less run.
4. Only after choice 2: `errors.yaml` and the collector. These read the errors from `module.yaml` today and must follow:
   `checks/run.go`, `checks/owner.go`, `msg/kit/load.go`, and tests in `app`, `process/vale` and `process`. The hash of a
   manifest must cover both files. The test of each package builds from its `errors.yaml`, which closes the second gap.

**Back.** Revert the step, then run `se test --update` on the packages of the constants. Only the five numbers of step 1
are given for good: after a revert they go to `gone:`.

## 6. The same for `msg`

`se/internal/msg/contracts.cue` holds all names, and any change of it reaches 2400 of 2450 tests. #2862 does not change
that: it removes the second copy. #2863 does: each module gets a `contract.cue`, and the 15 message types stay in the kit.
That is the right place, but not enough. The text does not say which step cuts the file apart. Its kit has five packages,
and `errid` is none of them, though `msg` imports it. And it does not name `msg/kit`, whose example files reach 1844 tests
and changed in 22 of the last 100 commits. Those examples belong to the module that owns the message: a request or a value
goes to the module that answers or writes it. Only examples of a shared type alone stay in the kit. The owner's tests can then
check three things: what each user needs, the last release, and the kept examples of that release. The kept examples are
needed: a comparison in CUE alone missed a newly required field, as the integrator reports.
