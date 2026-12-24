# The contracts of the doors stand in two packages

**What is different.** `se/internal/io` had every contract. Now `se/internal/io/port` has those that nearly each module names: files, clock, hub, programs, the system, and the values that
cross them. `se/internal/io` keeps version control, the harness, the releases and `IO`, which holds every door. Its `names.go` gives the names of `port` too, so `sio.X` still means the
same in each file that reads both.

**For whom.** For a developer only. A user, an agent and a hook see nothing. A module that takes no `IO` and no `VersionControl` imports `port` alone, under the same short name `sio`.

- **The harm it prevents:** a new question to Git counts as a change of 91 % of SE.
- **The one rule:** what changes often stands apart from what everybody names.
- **What is lost:** one place to look. A new name in `port` needs a line in `names.go` where a file of the other package wants it.

**What moved to keep it so**

| Was | Is | Why |
|---|---|---|
| `Value.Need(remedy)` | `sio.Need(value, remedy)` | `Value` is in `port`, and `NotChecked` is not. `se status` writes its one sentence itself, with the same words |
| `api.Call(x, name, args)`, `api.ErrNotImplemented` | `x.Call(name, args)`, `sio.ErrNoCall` | `api` is imported by 18 packages |
| `private.LoadFrom(x sio.IO, ...)` | it takes who has `Person()` | the same |
| `settings.Tags`, `Pin` and the others took `sio.IO` | they take who has `Repo()` | they read the files and the remotes alone |
| `vc`, `private`, `release`, `sentinel/line`, `pages/data` took `sio.VersionControl` | an interface of their own | each names only what it asks. `sio.VersionControl` has the description of each method |
| `cli` and `IO.Path` had the rule of a path together in `IO` | `port.From(dir, path)` | `cli` needs no door for it |

The others still take a `sio.IO`, so no call of them changed. `sio.ErrNoCall` has the text of `ErrNotImplemented` and is another error, as before: the runner of the cases tells the two apart.

**The named errors are constants now.** `ErrNotFound` and its kin were variables of `errors.New`. They are constants of the type `port.Err` with the same text, so both packages can name the same one, and
nobody can overwrite one. `errors.Is` finds them as before. Only `err := sio.ErrNotFound` needs `var err error = ...`: that stood once, in `se/internal/land/prepush.go`.

**One check follows, and is stricter.** Each folder below `se/internal/io` is a door that leads to an outside thing, and may touch the world. `port` leads nowhere. So the check of the
imports (`se/internal/checks/boundary`) knows it as the folder of the contracts: it needs no outside thing, and it may touch nothing outside. A new test plants a read of a file there.

**One test follows.** `TestEveryPartIsReached` finds the parts by the name of the type `HubPort`, which stands in `se/internal/io/port` now. It learns the new place, and checks the same.

**Not taken: `sentinel` without `sio.IO`.** Its `Place` holds the whole `IO`, and seven files of its tests make one so. With the refusal of a missing input and the name of the hooks it is about 15 files, and
it brings 3 points of the reach of `io.go`.

**The cost, said plainly.** A new question to Git that `vc` asks stands in two places: `VersionControl` and `vc.Git`. The compiler names the second one.

**What the numbers do not say**

- Two of the last 15 changes of `io.go` were about `Files`. That contract is in `port` now, so such a change still reaches 91 %. The judge counts them for `io.go`, which stays where it is. So the judge gives each old change to the file that holds the declaration now.
- The count "not pure" of the whole repository falls from 775 to 262. **That is no gain.** The analyzer takes only `se/internal/io` for doors. The judge adds the folders of the contracts to its doors.

**How it comes back.** Take back the commit "The contracts that nearly each module names stand in io/port".
