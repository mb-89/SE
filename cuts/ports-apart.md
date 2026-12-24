# The contracts that seldom change stand apart from the port of Git

**What is different.** `se/internal/io` holds the port of Git, `IO` and what goes with them. The other contracts (files, programs, harness, clock, hub, their values
and errors, the marks of a project) stand in `se/internal/io/port`. `Quote` stands in `se/internal/io/port/shellword`. A package that needs neither Git nor
`IO` imports only `port`. `sio.Files` and the other names still work in a package that takes `IO`: `se/internal/io/names.go` hands them on, so those packages did not change.

**For whom.** For a developer only. No command, no text and no file of SE changes.

- **The harm that the one package prevented:** none. It was the first place for each new contract.
- **The one rule that would do:** a contract stands where the ones stand that change together with it.
- **What is lost:** a developer who looks for a contract has two files to look in, and `io.go` names the second one.

**Why `names.go` stands there.** It only hands on, 70 lines of it. 31 packages take `IO` and also name a file, a clock or an error, in some 270 files. Without
it each of them has two imports, and each branch that is under way has to follow. It may go once those branches are in.

**The errors are constants now** (`port.Err`): `sio.ErrNotFound` and its kin. A variable cannot be handed on without a second variable, which `TestNoGlobalState` forbids. The texts and
`errors.Is` are as before. One place in `land` had to say `var err error`, for a constant has a type of its own.

**What else moved with it**

- `api.Call(x, name, args)` is `x.Call(name, args)`: a method of `IO`, which holds the calls. So `api` needs no `IO`. `api.ErrNotImplemented` is `sio.ErrNoCall`, with the same words.
- `v.Need(remedy)` is `sio.Need(v, remedy)`, for `NotChecked` stands beside `IO`.

**What the numbers do not say.** The measure of the impure functions (`gopure`) knows only `se/internal/io` as the place of the doors. A call of a door that stands in `port` now
passes for pure there, so `not_pure` falls from 775 to about 240 with no function made pure. With `-doors se/internal/io,se/internal/io/port` it says about 754.

**The check of the doors.** `se/internal/checks/boundary` asks of each folder below `se/internal/io` to which outside thing it leads. `port` leads to none, so the check leaves it out by name.

**How it comes back.** `git revert` of the commit, or move the declarations of `port.go` into `io.go` and drop `names.go`.
