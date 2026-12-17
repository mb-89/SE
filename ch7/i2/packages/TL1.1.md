---
id: TL1.1
title: se tool from any folder
group: TL1
serves: [F62.a, F62.c]
in: [RG1.2]
where: [se/internal/tools/]
estimate_min: 120
---
# TL1.1 se tool from any folder

Outcome: You run SE's side tools (undo, call listener) from any folder, without a session.

For the person:

- Answer to your send-back ("what do we gain in a non-managed folder?"): nothing, for undo. `se tool undo` runs
  from any folder, but outside a repository jj has no operation log, so undo says "nothing to undo: not a
  repository" and stops. "From any folder" is for the launcher; the call listener is the tool that needs it. Undo
  stays a side tool (your decision).
- `se tool undo` and `se tool call-listener start` work from any folder, inside a project or not. They need no
  session, no agent and no running SE in the background.
- The first call of a tool builds it from its source and says so in one line. Later calls start it at once. After
  an update of SE that changed the tool's source, the next call builds it once again.
- Choice: built tools are kept inside SE's installed folder, so removing SE removes them too. Rejected: built
  programs in the repository, and a cache in your user folder that would stay after an uninstall.
- Risk taken: the first call needs Go. A copy of SE installed with ready-built programs may have no Go. SE then
  refuses and names `RUNME setup install` as the remedy.
- Not in this package: the check of the operating system (TL1.2) and the tools themselves (UN1, TL2).

## Interfaces

- **Person or agent, in a shell:** `se tool <name> [words]`. The commands are those of the command line's manifest
  (`shell.yaml`): `tool undo`, `tool call-listener start`, `tool call-listener stop`. There is no request message
  and no answer message (`not_commands`). The words after the command go to the tool unchanged. The answer is the
  tool's own output and exit code. Before a build, one line on stderr: `se tool: building <name> (first call after
  a change)`. A refusal is one line `se: refused: <cause>; expected: ...; remedy: ...`, exit 2. A tool with no
  source prints the help, then `se: not implemented: <command>: not built yet; ...`, exit 3. `-h` gives the help.
- **Command line (RG1.2) to the launcher:** `cli.Line.Side`, set by the app to
  `tools.Launcher.Launch(name, args, stdin, stdout, stderr) (exit int, err error)`. An error that is
  `sio.ErrNotImplemented` means "not built yet"; any other error is a `*msg.Refusal` (cause, expectation, remedy).
- **Launcher to the Programs door:** `Run("go", ["-C", <source>, "env", "GOVERSION", "GOOS", "GOARCH"])`,
  `Run("go", ["-C", <source>, "build", "-trimpath", "-buildvcs=false", "-o", <program>, "."])`, and the new
  `Tool(path, args, stdin, stdout, stderr) (exit, err)`. `Tool` runs only a file below the door's field `Tools`,
  the tool cache.
- **Launcher to the files door of SE's copy:** `Read` and `List` below `tools/<name>/`; `Update` of
  `.build/tools/<name>/<key>/built` as the owner `TL1 Side tools`.
- **`se` main to the app:** `sio.IO.Copy` (the folder of SE's copy) and `sio.IO.CopyFiles` (its files module);
  `programs.Real.Tools` is `<copy>/.build/tools`.
- **Hub, MCP, NATS:** none. The launcher opens no port and calls no subject. The commands are shell commands only.

## Changes after send-back

- The person asked what undo gains in a folder SE does not manage. Answer above. Added test L-9: `se tool undo`
  outside a repository prints "nothing to undo: not a repository", changes nothing and exits 0. Undo stays a side
  tool (UN1), as the person decided.

## What the package does

It builds the launcher behind `se tool <name> [args]`. RG1.2 routes every `tool …` command of the manifests to it;
those commands send no request (`not_commands`). The launcher finds the tool's source in `tools/<name>/` of SE's
installed folder, not of the current folder. It builds the source with `go build` on the first call and keeps the
program in a cache keyed by a hash of the source. Then it runs the program with the terminal handed over and passes
the exit code back. It opens no hub and reads no project.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| L1 | A side tool is the folder `tools/<name>/` with its own `go.mod` and a `main` package at its root. Its name, purpose and help are in the command line's manifest (`shell.yaml`, `tool <name> …`). There is no `tool.yaml`. | One fact once: MF1.2 already declares the tool commands. Own module: a tool's dependencies never reach SE (TL1 D1). | `tool.yaml` per tool (TL1 D1): it repeats the manifest's name and purpose. One module for all tools. |
| L2 | The tool's name is the word after `tool`. `tool call-listener start` runs the tool `call-listener` with the argument `start`. | The manifest's command names already have this form. | A field in the manifest for the folder: one more field to keep in step. |
| L3 | The installed folder is the folder above the folder of the running `se` program; `tools/` is found there. | "From any folder" (F62.a): the current folder must not matter. RUNME puts `se` in `bin/` or `.build/` below it. | The current folder or the project: a call outside a project would fail. |
| L4 | The cache is `<installed folder>/.build/tools/<name>/<key>/<name>` (`.exe` on Windows). The key is a SHA-256 over the sorted relative paths and contents of the tool's files, plus the Go version, the system and the processor. | The content hash is right for a ZIP copy with no `.git`, and after a checkout that changes file times. Inside the installation: an uninstall removes it (IN1.7). | File times: a checkout changes them. A Git tree hash: needs Git and a clone. The user's cache folder: a leftover after uninstall. |
| L5 | A build writes to a temp name and renames it into place. A lock file per tool lets only one call build; a second call waits for it and then runs the result. | Two terminals may call the tool at once. A cut build must never be run. | No lock: two builds write the same file. |
| L6 | The build is `go build -trimpath -o <temp>` in the tool's folder, with `GOTOOLCHAIN=auto`, through the Programs door (`sio.Programs`, `go` is on its list). Before the build, one line on stderr: `se tool: building <name> (first call after a change)`. | Port of RUNME's build line. Q15: the person sees why the first call takes longer. The line is printed every time a build runs, so no clock is needed (DEC-U38). | A progress line after a time limit: needs the wall clock. |
| L7 | The program runs through a new door method `Programs.Tool(path, args, stdin, stdout, stderr)`. It accepts only a path inside the tool cache and hands over the terminal like `Interactive`. | The door's list holds program names on the PATH; a built tool is neither. PR1 P2: only the Programs door starts processes. The path check keeps the door closed to anything else. | Put each tool on the door's list: the list names programs on the PATH, not built files. A named door exception in `tools/`: the scan's list should only shrink. |
| L8 | Three refusals, each with Q5 parts. Go missing: the remedy is `se/RUNME setup install`. A build error: the first five lines of Go's output, and nothing cached. No `tools/<name>/` folder: "not built yet", exit 3, in RG1.2 L7's form. | The person must know what to do next. Exit 3 is the old "not built" code the case runner counts. | A Go stack of messages; a crash. |
| L9 | No hub, no project, no settings, no log line. Counting the uses of a tool is the tool's own work (UN1 logs each undo). | F62.b: standalone. A launcher that needs the hub would fail exactly where a side tool must work. | Log every launch: needs the hub or the state folder of a workspace that may not exist. |
| L10 | Folders in `tools/` without a `go.mod` (today's Python board scripts) are not tools and are ignored. | They go when the board goes (HANDOVER); a call of one gets "not built yet". | Move them first: not this package's work. |

## Ports and message types

- No hub name and no message type: `se tool` runs outside the hub (`not_commands`).
- Uses the Programs door: `Run` for `go`, and the new `Tool` for the built program.
- Uses the OS door for the program's own path, and a files door at the installed folder for the source and cache.
- Gives `tools.Launch(name, args, stdio) (exit int, err error)`; RG1.2's command line calls it.

## Tests

In memory with the fake Programs door and a fake files door. Each can fail:

- T1 `TestFirstCallBuildsSecondDoesNot` (card, F62.c): the first `se tool undo` gives one `go build` and one run; the
  second gives no build and one run.
- T2 `TestChangedSourceRebuildsOnce`: after one file of the tool changes, the next call builds once; the call after
  it does not.
- T3 `TestBothCommandsFromAnyFolder` (F62.a): with the current folder outside any project, `se tool undo` and `se
  tool call-listener start` both reach their built program with their arguments. A hub port that fails on any use
  is never used.
- T4 `TestArgsAndExitPass`: arguments with blanks reach the tool unchanged; its exit code 4 is `se`'s exit code.
- T5 `TestNoGoRefused`: Go missing gives the refusal with the RUNME remedy; nothing is cached.
- T6 `TestBuildErrorRefused`: a failing build gives its first five lines in the refusal; the next call builds again.
- T7 `TestNoSourceNotBuiltYet`: a tool command with no folder gives exit 3 and the "not built yet" line.
- T8 `TestTwoCallsBuildOnce`: two calls at once give one build; both run the program.
- T9 `TestCacheInsideInstallation`: the program is under `<installed folder>/.build/tools/`, and the key changes
  with the Go version.
- T10 `TestToolPathOnly` (Programs door): `Tool` refuses a path outside the tool cache; the scan test of PR1 still
  passes.
- T11 `TestLaunchCost`: the second call's launcher work, without the run, stays within 5 ms times the conversion
  factor, counted with the Cachegrind helper (DEC-U38).

## Changes at build

- DEC-U46 (modules as processes on the hub) changes nothing in this design. A side tool is no hub module: it does
  not attach to the bus and does not start with SE (DEC-U47). The launcher stays outside the hub (L9).
- L5: the files door has no rename. So the launcher writes a marker file `built` next to the program, through the
  door's `Update`, after a good build only. `Update` holds the file's lock, so a second call waits and then finds
  the marker. A cut build leaves no marker, and the next call builds again.
- L6: the build runs as `go -C <source> build -trimpath -buildvcs=false -o <program> .`. `-C` because `Run` takes no
  folder; `-buildvcs=false` as in RUNME, because a ZIP copy has no `.git`. `GOTOOLCHAIN` is not set: Go's default
  is `auto`, and a value the person set stays in force.
- L4: the Go version, system and processor come from `go env`, on every call. So every call needs Go, not only the
  first. A call that builds nothing spends about 15 ms of real time on it.
- L7: `Tool` runs the program in the caller's own folder, not in the repository top as `Run` does.
- L8: a failed build gives the first five lines of Go's output in the refusal. They are joined with " | ", so the
  answer stays one line (C43).
- T3 is in `se/internal/app`, because it tests the wiring from `se` to the launcher. Added:
  `TestToolWithoutSourceExit3` (exit 3 at the command line), `TestCopyOfProgram` (L3), `TestFakeTool` and
  `TestRealTool` (the door, `SE_REAL=1`).
- Test L-9 of the send-back (undo outside a repository says "nothing to undo") is the behaviour of undo itself. It
  goes to UN1. This package covers the launcher's part: the tool runs from any folder (T3) with its arguments and
  exit code (T4).

## Red

- T1: `first call: 0 "" "" not implemented; 0 builds, 0 runs; want the build line, 1 build, 1 run`
- T2: `launch_test.go:126: not implemented`
- T3: `se tool undo: 3 "usage: se tool undo ..." "se: not implemented: tool undo: not built yet: se runs no side tool
  in this build; ..."`, and `se tool call-listener start --now: 2 "" "se: refused: se tool call-listener start has
  no input --now; ..."`
- T4: `0 "" not implemented; want the arguments unchanged and exit 4`
- T5: `not implemented (*errors.errorString); want a refusal`
- T6: `not implemented (*errors.errorString); want a refusal`
- T7: `not implemented (*errors.errorString); want a refusal`; at the command line: `3 "usage: se tool undo ..."
  "se: not implemented: tool undo: not built yet: se runs no side tool in this build; ..."; want the help, then not
  built yet naming tools/undo/, exit 3`
- T8: `[not implemented not implemented]; 0 builds, 0 runs; want 1 build, 2 runs`
- T9: `launch_test.go:246: not implemented`
- T10: `real: Tool("/bin/sh"): not implemented; want a refusal that names the tool cache` (the same for the fake);
  `TestFakeTool: 0 not implemented "" "" []`; `TestRealTool: 0 not implemented "" ""`
- T11: `launch_test.go:277: not implemented` (the first call before the count)
- L3: `CopyOf("/opt/se/bin/se") = ""; want "/opt/se"`

## Design output

Outcome: You run SE's side tools (undo, call listener) from any folder, without a session. Reached for the
launcher: `se tool <name>` builds and runs any tool whose source is in `tools/<name>/`. Undo and the call listener
themselves come with UN1 and TL2; until then their commands say "not built yet", exit 3.

For the person:

- `se tool undo` and `se tool call-listener start` now work from any folder, with no project, no session and no
  hub. The first call builds the tool and says so in one line; later calls start it at once (17 ms in a real run).
- Changed from the design: every call needs Go, not only the first. The launcher asks Go for its version each time,
  so a Go update gives a fresh build. Without Go, SE refuses and names `se/RUNME setup install`.
- Removed (DEC-U52): the old line "se runs no side tool in this build; run the tool by hand". The Python scripts in
  `tools/` stay; they are not tools (L10) and go with the board.

## What was built

- `se/internal/tools/launch.go`: the launcher. It checks `tools/<name>/go.mod`, hashes the source, asks `go env`,
  builds under the files lock, then runs the program through the Programs door.
- `se/internal/io/programs`: the new door method `Tool` on the real door and the fake, and the field `Tools` (the
  cache). A path outside the cache is refused before anything runs.
- `se/internal/cli/line.go`: a command `tool …` goes to `Line.Side` with its words unchanged, before the input
  parser. No launcher, or no source: the help, then "not built yet", exit 3.
- `se/internal/app/app.go` and `se/cmd/se/main.go`: the app sets `Line.Side`. Main finds SE's copy from its own
  program path. It gives the copy a files module that writes only `.build/tools/`.
- A real run from a folder outside any repository: the first call built in 1.8 s, the second ran in 17 ms. The tool
  ran in the caller's folder; its arguments with blanks and its exit code 4 passed through.
- `gofmt -l .`, `go vet ./...` and `go test ./...` in `se/` pass; `SE_REAL=1` for the Programs door passes. T11
  counts 117,508 instructions against a budget of 47,174,579.

## Findings for later packages

- UN1: implement test L-9 (undo outside a repository: "nothing to undo: not a repository", exit 0). This package
  adds no tie to jj; the manifest's help of `tool undo` still names jj's operation log (MF1.2). If the dependency
  review drops jj, that help line changes with UN1. The launcher does not care which backend the tool uses.
- TL1.2 builds on `tools.Launcher`; the systems check fits before the build in `Launch`.
- The files door's lock counts as stale after 10 s. Two calls at once with a first build longer than that may build
  twice. A wait longer than 30 s is refused as "locked". Both are rare for one person.
- The fake files module's `Read` and `List` are not safe beside a running `Update`. T8 wraps it; a later package
  may move the lock into the fake.
- IN1 (installer, DEC-U47) installs the tools' source into `tools/` of SE's copy. An uninstall that removes the copy
  removes the cache in `.build/tools/` too.

## Open

- None.
