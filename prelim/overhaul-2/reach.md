# The reach of a change: what causes it, and the ten cuts

**Bottom line.** Half is out of reach for cuts of imports alone. Ten of them bring the reach from 42.5 % to about 29 %, a third less. The first two are tried: they gave 38.6 %, and the
simulation had said 38.4. If no module imported the ports of the doors at all, 24 % would still stand.

What holds:

1. **The goal stays half.** An entry is rated by the points that it gains. Half needs a change of the shape: `ports.md` looks at one.
2. **One session makes cuts 1 and 2 before the contests**, once the sentinel is in dev. They change about 160 files in all folders, and only names move. In the contests they would
   meet each group's work.
3. **Cuts 3 to 5 bring most after that**, and need thought: the facts are handed in. They are where entries can differ.
4. **Parting the ports of the doors (`se/internal/io`) is the largest cause and the dearest cut.** In a package of its own, the port of Git brings 1 point.

## The cause in one sentence

A module imports a large one for one small word. Of all imports, 199 are there for one or two names. Without them the reach would be 33.5 %.

The clearest one: `vc` imported the whole Git door for the function `None`, which looks at an error. So each change of the Git door reached `vc`, the state of
the steps, the command line, and all that stands on them. That is 62 % of SE, and without this import and four like it 14 %.

## The ten

Measured at 307adf008 of `provisional/sentinel`. "Share" is the part of the 42.5 points that the package causes; a line that two changed packages reach counts half for
each. "Far" is how much of SE a change of it reaches. "After" is the reach with this cut and all before it.

| | Package | Share | Far | Why | The smallest cut | After | Gain |
|---|---|---|---|---|---|---|---|
| 1 | `io/vcs`, the Git door | 4.0 | 62 % | 5 modules read only its errors: `None`, `ErrNoRepo`, `Line`, `Common` | These words leave into `io/vcs/gitwords`. **Tried** | 40.3 | 2.2 |
| 2 | `cli`, `api`, `work/state`, and each module with a name | 4.4 | 53 to 71 % | Constants and small texts: the name of a module, the address of the cockpit, the count of the status bar, the nearest name | The count, the texts and the nearest name each get a small package; the name of a module gets one below its own module. **Tried**, 38.6 measured | 38.4 | 1.9 |
| 3 | `testsel`, the test runner | 0.8 | 13 % | It imports the checks, the state, the items and the steps, so 6,000 lines are reached by each of their changes | `testsel` names what it needs in an interface of its own, and `testsel/part` and `app` hand it in | 35.5 | 2.9 |
| 4 | `checks` | 3.0 | 25 % | It imports `state` for the mode and the settings, and `learn` for one question | The mode, the layers of the settings and the model come in with the call | 34.2 | 1.4 |
| 5 | `errid`, and the levels in `api` | 3.0 | 95 % | The register of rules stands beside the IDs that 45 packages use | The register in a package of its own, the levels beside the settings | 33.0 | 1.2 |
| 6 | `io/files` | 3.3 | 75 % | The rules of paths, the memory of reads and the disk are one package | Three packages. `items`, `checks` and `sedoc` take the port and not the memory | 31.9 | 1.1 |
| 7 | `process/guards/line` | 1.2 | 30 % | `checks` takes the type `Reading` for three lists of it | Hand the lists in | 31.5 | 0.5 |
| 8 | `hub` | 1.4 | 39 % | `install` reads the record of the components, `log` one name and one number | The record in a package of its own | 31.1 | 0.4 |
| 9 | `io/localdoor` | 2.3 | 43 % | Four things for four users: the client of a hook, the language server, the settings, the door | Four packages | 30.6 | 0.4 |
| 10 | `settings` | 2.1 | 44 % | Names of files and requests, and one parser, stand beside the service | The words in a package of their own | 29.4 | 1.2 |

**The largest cause has no small cut: `se/internal/io`, share 5.7, far 93 %.** `sio.IO` carries every port, so 67 packages import it, and 6 of its 12 changes were
about Git. A package for the port of Git brings 1.1 points alone and 1.3 after the ten. It only works when `sio.IO` no longer carries Git, so each
module that asks Git changes. A test kit is no cause: the kits count as tests. The registry (`resolve`) is a small one, 0.7.

## What the two tried cuts showed

| | Simulated | Measured |
|---|---|---|
| Start | 42.6 | 42.5 |
| After cut 1 | 40.3 | 40.3 |
| After cut 2 | 38.4 | 38.6 |

- The Git door reaches 14 % of SE now, before 62 %. `vc` reaches 45 %, before 57 %.
- **All behaviour holds, and ten rules on the structure are red.** 2,726 tests pass and 10 fail. Each of the ten is a rule on who may import or name whom, or a list of
  such places. No test of what SE does failed. The spike stops there; the list below is the work that is left.
- Names clash. `words`, `names`, `closest` and `said` are names of variables in many files. Choose a package name that no variable has.
- A name can draw its own imports along. The counts of the status bar stood in one file with the writer of the state, so the file had to be parted in two.
- The spike is on the branch `provisional/spike-reach`, on 307adf008 of the sentinel. It is there to read, not to join: ten rules are red. It touched 159 files: 945 lines
  in, 818 out.

### The ten red rules, and what each asks for

| Rule | What to do |
|---|---|
| `TestTheCoreNamesNoModule`, `TestNoModuleNamesAnother`, `TestRouterHasNoElements` | No list of all module names: the core may not know a module. Each name goes into a small package below its own module. The simulation gives the same 38.4 |
| `TestNamesInSeesModuleName` | The check looks for `ModuleName` in its old place: it learns the new one |
| `TestNoProcessOutsidePrograms` | `None` compares with an error of `os/exec`. The Git door turns that error into `ErrNoRepo` or one of its own, and `gitwords` needs no `os/exec` |
| `TestElementTestsImportNoOtherElement`, and IT28 in `TestCases` | A test of the contract of `work` used the counts. It moves to the package of the counts |
| `TestOnlyPendingCommandsImportModules` | The nearest name is a small tool and no module: its place in the list of the test needs a reason |
| `TestTheImportsBetweenModulesOnlyShrink` | Four lines of `between.yaml` go. Three modules import `work/counts` in place of `work/state`, which the rule calls new: the counts need a home outside `work`, or a request on the hub |
| `TestEveryPartIsReached` | `internal/pages` held only its name, and no program needs the package any more |

The list `se/tests/modules/testdata/between.yaml` holds every import from one module into another. It may only get shorter. Read it before cuts 3 to 10.

## Making cuts 1 and 2: the brief for the session that does it

Start when the sentinel and `provisional/unfinished` are in dev, on the newest dev. The branch is `provisional/reach-1-2`.

1. **Make it again, do not join the spike.** Between the spike and the newest sentinel are 35 commits already, and more files will clash than the two that do today. Read
   `git diff 307adf008 provisional/spike-reach` for where each word went, and move the words by a script: `imports.py` here corrects the imports.
2. **Cut 1 first, with its own commit, and green.** Then cut 2. Each can go back alone.
3. **Keep the ten rules.** Change one only where it asks for something that the cut makes pointless, and name each in the commit. One looks like that:
   `TestNamesInSeesModuleName` knows only the old place of a name.
4. **Measure** with `python3 compare.py <before> <after>`. Before is a checkout of the dev you started from. It takes the same commits for both, and a moved file keeps its commits.
   For 307adf008 and the spike it says 42.5 and 38.6.
5. **Finished** needs vet for both systems, the full suite and `se check --all`. The walks on the real program run once too: `SE_REAL=1 SE_AGENT=recorded se test se/tests/stories`.

Where the spike put the words, and what to do otherwise:

| Words | In the spike | In the real cut |
|---|---|---|
| `None`, `ErrNoRepo`, `Line`, `Lines`, `Common`, `From` of the Git door | `io/vcs/gitwords` | The same, without `os/exec`: `None` also takes "no git on this machine", so the door has to answer that with an error of its own |
| The name of each module | One list, `module/modname` | A package below each module, with that one constant. Nothing may list them all |
| `Closest`, `Near`, `Distance` of `cli` | `spelling` | The same |
| The address of the cockpit and of the source, and the error of a YAML file in one line | `said` | The same package. The name `said` clashes with variables in tests: choose another |
| The counts of the status bar (`Counts`, `ReadCounts`, `Critical`, `Queue`, `StepsOf`, and their kin) | `work/counts` | Outside `work`, for three other modules read them. A request on the hub is the other way, and dearer |

One trap: the first run of the suite after the move did not count, for some test packages did not compile. Run `go vet ./...` before the suite.

## What the number does not tell

- **A few commits weigh much.** 16 of the 115 commits that touch the program reach more than 90 % of SE. They alone make 13 of the 42.5 points. Twelve of them changed the ports of the
  doors. So the number moves with the days that it looks at: compare two heads only over the same commits.
- **A register that a program writes does not count.** Each new error changes `ids_gen.go`, and 45 packages use it. `count.py` calls it generated, so the reach looks
  better than it is.
- **It counts packages, not effort.** A change of a comment in `io.go` counts as 93 %.

## How to try a cut before you make it

`names.go.txt` writes which names each file uses. `cut.py` reads that and says what the reach would be, with no line of SE changed. `cuts.yaml` holds the ten.

- `python3 cut.py <SE> names.txt` lists the 40 imports whose end brings most, with their names.
- `python3 cut.py <SE> names.txt cuts.yaml` gives the column "After".
- It does not see that a name draws its own imports along, and it takes a dropped import as possible. So the numbers of cuts 3 to 10 are the best case.
