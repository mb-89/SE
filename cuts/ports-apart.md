# The contracts that seldom change stand apart from the port of Git

**What is different.** `se/internal/io` holds the port of Git, `IO` and what goes with them. The other contracts (files, programs, harness, clock, hub, their values
and errors, the marks of a project) stand in `se/internal/io/port`. `Quote` stands in `se/internal/io/shellword`. A package that needs neither Git nor
`IO` imports only `port`. `sio.Files` and the other names still work in a package that takes `IO`: `se/internal/io/names.go` gives them as aliases of the same types.

**For whom.** For a developer only. No command, no text and no file of SE changes.

- **The harm that the one package prevented:** none. It was the first place for each new contract.
- **The one rule that would do:** a contract stands where the ones stand that change together with it.
- **What is lost:** a developer who looks for a contract has two files to look in, and `io.go` names the second one.

**Why the aliases.** 37 packages take `IO` and also name a file, a clock or an error. Without the aliases each of their files has two imports, and each branch
that is under way has to follow. They may go once those branches are in.

**What else moved with it**

- `api.Call(x, name, args)` is `x.Call(name, args)`: a method of `IO`, which holds the calls. So `api` needs no `IO`. `api.ErrNotImplemented` is `sio.ErrNoCall`, with the same words.
- `v.Need(remedy)` is `sio.Need(v, remedy)`, for `NotChecked` stands beside `IO`.

**How it comes back.** `git revert` of the commit, or move the declarations of `port.go` into `io.go` and drop `names.go`.
