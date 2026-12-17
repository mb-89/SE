---
id: VC1.3
title: No Git outside the port
group: VC1
serves: [Q11.f]
in: [VC1.1]
where: [se/internal/checks/boundary/git.go]
---
# VC1.3 No Git outside the port

## What the package does

It finds every Git call in SE's Go code outside the Git port (`se/internal/io/git/`, VC1.1). A Git call is a
process start of the program `git`, or an import of a Git library. Each call outside the port and outside a named
door gives an error finding (`#Finding`, rule `boundary.git`). A test runs the check on SE's own tree, so a new
Git call elsewhere fails `go test ./...`. This is the Git half of the boundary checks; AT1.5 adds the import check
in the same folder.

The design input of the group (`prelim/design-input/VC1.md`) says only that the git calls stay in `io/git`
(DEC28). The decisions below come from the card, PR1's process scan and its door list, and the VC1.1 finding
"the git calls are in `io/git` only".

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| G1 | The check parses each non-test Go file of the module (`go/parser`), as PR1's scan does. It skips `_test.go` files and the folders `testdata`, `vendor` and hidden folders. | A parse does not match comments or text in strings. Test files may run git in their own real suites (the Git port's suite, the sandbox). | A text search for `git`: it matches the guard's command parser, help texts and `git-cliff`. Test files too: the real suites set up repositories with git. |
| G2 | Three signs of a Git call. (1) An import of a Git library: `github.com/go-git/`, `gopkg.in/src-d/go-git`, `github.com/libgit2/git2go`. (2) A call whose first text argument names the program git (`git`, `git.exe`, or a path that ends in one), when the called function is one that starts or finds a program: `Command`, `CommandContext`, `StartProcess`, `ForkExec`, `Exec`, `LookPath`, `Run`, `Start`, `Sealed`, `Interactive`, `Detach`. (3) A file that starts a process (PR1's sign) and holds the text `git` or `git.exe`. | (1) SP10 measured go-git in the process (Q21); it must stay inside the port too. (2) catches git through any door (`os/exec`, the programs door, the OS door). (3) catches the program name in a variable or a map, which (2) cannot follow. | Type information (`go/types`): it needs the whole module built, which makes the check slow and fragile. |
| G3 | The boundary is the folder `internal/io/git/`. Named doors outside it may run git, each with its reason. A door that runs no git any more gives an error finding, so the list only shrinks. | PR1's pattern (P2). One door exists today: the OS door's `git --version` probe (`internal/io/osdoor/real.go`), which reads the installed Git version for the install element (C44, CR-13 #828). | Fail on the probe: the brief says to name an offender, not to change another package. Move the probe into the Git port: that is a change to the OS door and the install element. |
| G4 | The check works on an `fs.FS`. The tests use `fstest.MapFS` in memory, and the tree test uses `os.DirFS` of the module. | Tests run in memory; the planted file needs no disk. | A path on disk: each planted case would write files. |
| G5 | One finding per call: rule `boundary.git`, severity `error`, the path from the module, the line, and Q5's cause, expectation and remedy. The id is `boundary.git/<path>/<line>`. | Q11.f asks for an error finding. The form follows `findings/checks` (the fixture "a link that names no item"). | A failed test only: the card's out is a check, and AT1.5 and CK1 read findings. |
| G6 | The check is not yet a part of `se check`. It runs as a Go test in `go test ./...`, on SE's own code. | `se check` reads the project's files; SE's Go code is the code of SE, not of a project. No check of this kind is wired yet (DI1.1 runs on the hub only). | Wire it into `se check --all`: that would run it on every project. |

## Ports and message types

No hub port. The check gives `msg.Finding` values (type `finding`). It reads files through `io/fs` only.

## Tests

- B1 `TestGitOnTodaysTree`: the check on SE's module gives no finding. Every door on the list still runs git.
- B2 `TestPlantedGitCallIsAnError` (Q11.f, the card): a file outside the boundary that runs `exec.Command("git",
  …)` gets one error finding with its path and line; the finding passes `msg.Check`.
- B3 `TestEachSign`: an import of go-git, of git2go; `exec.Command("git")`, `exec.CommandContext(ctx, "git")`, a
  path `/usr/bin/git`, `git.exe`; a door's `Run("git")`, `Start("git")`, `Sealed("git")`; `LookPath("git")`; a
  variable `"git"` in a file that imports `os/exec`.
- B4 `TestNoFalseAlarm`: `git` in a comment, in a longer text, as a map key in a file that starts no process,
  `git-cliff`, `exec.Command("go")`, and a test file that runs git.
- B5 `TestInsideThePortIsAllowed`: the same call in `internal/io/git/real.go` gives no finding.
- B6 `TestStaleDoor`: a door on the list that runs no git gives an error finding.
- B7 `TestSkippedFolders`: a Git call in `testdata`, `vendor` or a hidden folder gives no finding.

## Red

The tests ran first against a stub: `Git` gave no finding and no error, and `GitDoors` was empty. Each test failed as
below.

- B1 `TestGitOnTodaysTree`: `no door: the OS door's git --version probe is expected on the list`.
- B2 `TestPlantedGitCallIsAnError`: `0 findings, want 1: []`.
- B3 `TestEachSign`: `exec.Command: no finding` (and one line per sign: CommandContext, a path, git.exe, LookPath,
  door Run, door Start, door Sealed, a variable, a map, go-git, old go-git, git2go).
- B6 `TestDoors`: `findings []; want one error for the stale door internal/old/o.go`.
- `TestBrokenFile`: `a broken file passed`.
- B4 `TestNoFalseAlarm`, B5 `TestInsideThePortIsAllowed` and B7 `TestSkippedFolders` passed in red: a stub that finds
  nothing raises no false alarm. They guard the build, not the stub.

Mutation checks after green, one at a time:

- With the door list empty, B1 fails: `internal/io/osdoor/real.go:102 internal/io/osdoor/real.go runs git directly:
  starts a process and names the program "git"`.
- With sign (3) off, B3 fails for `a map` and `a variable`, and B1 fails: `the door internal/io/osdoor/real.go runs
  no git any more`. So the OS door's probe is found only by sign (3).

After the first build, `TestNoGlobalState` (`cmd/se`) failed: `package-level variable GitDoors` (and
`gitLibraries`, `starters`). They are now functions, as PR1's `RunList`.

## Design output

**Built.**

- `se/internal/checks/boundary/git.go`: `Git(fsys, doors) ([]msg.Finding, error)`, `GitPort`, `GitRule`
  (`boundary.git`) and `GitDoors()`, the named doors with their reasons.
- `se/internal/checks/boundary/git_test.go`: B1 to B7 and `TestBrokenFile`.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass, the old tests included. The check reads the whole module
in about 50 ms.

**Today's tree.** The check passes, with one named door. No offender outside the port and the door.

- Door (an offender in the strict sense): `internal/io/osdoor/real.go:102`. `probes()` maps `git` to `--version`,
  and `Packages` starts it through the OS door's `Start`. It runs git outside the port to read the installed Git
  version (C44, CR-13 #828). I did not change it (brief). See Open 1.
- Not read by the check (G1): test files that run git directly, outside the port: `tests/real_test.go`,
  `cmd/se/main_test.go`, `internal/io/programs/contract_test.go`. They set up or inspect real repositories in their
  own suites.
- Not read by the check: `internal/install/release/hooks/pre.sh` is a shell file; it holds the word git but is not
  Go code.

**Differences from the design input.** None in the decisions. `GitDoors` became a function because of
`TestNoGlobalState`.

**Findings for later packages.**

- AT1.5 (boundary import check): build in this folder. `Git` shows the frame: walk an `fs.FS`, parse each non-test
  Go file, give `msg.Finding` values with one rule per boundary, and keep a door list that only shrinks. The walk and
  the skip rules can become one helper for both checks.
- PR1's `TestNoProcessOutsidePrograms` and this check overlap on the process start. PR1 asks "who starts a process";
  this check asks "who names git". Both door lists name files of `io/git` and `osdoor`. A move of the OS door's
  probe changes both lists.
- Sign (3) is coarse: a file that starts a process and names `git` anywhere is a finding, also when `git` is only an
  argument to another program. Such a file can go on the door list with its reason.
- Sign (2) knows the starters by name only (`Run`, `Start`, ...). A new door with another method name, or a program
  name built at run time (`"g" + "it"`) in a file that starts no process, is not found. Type information would close
  this; it costs a full module load.
- No `se help boundary.git` text exists yet. The findings name it as their link (Q5). The help element (HL) should
  add it, or AT1.5 should give the boundary rules one help page.

## Open

1. **The OS door runs `git --version` (G3).** Provisional decision: a named door with its reason, so the check passes
   on today's tree. Question for the person: should the probe move into the Git port (for example `Version()` on
   `sio.VersionControl` or `sio.Identity`), so the door list is empty?
2. **Test files are not read (G1).** Three test files outside the port run git directly. Provisional decision: the
   boundary is for production code. Question: must the real suites also reach git only through the port, or the
   sandbox (SB1)?
3. **The check is not part of `se check` (G6).** It runs as a Go test on SE's own code. Question: is a Go test the
   right home for the boundary checks, or should `se check` run them on SE's repository (CK1)?
