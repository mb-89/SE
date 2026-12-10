# bare-host: RUNME on a bare host, and RUNME showcase (CR-13 #841, #842)

## The bare host (#841)

- `RUNME` (sh, Linux) installs Git through apt first when Git is missing. It installs Go through apt when the copy
  has no build and Go is missing. Each install prints a progress line ("RUNME: installing Git (apt)").
- It uses sudo only when not root. It runs apt with `DEBIAN_FRONTEND=noninteractive`. A first failed install
  updates the package list once and tries again (a fresh host has an empty list).
- A failed install exits 1 with apt's first `E:` line and a remedy (C21 error 2). With no apt it refuses, exit 2:
  "RUNME: refused: Git is missing and there is no apt to install it; remedy: install Git, then run RUNME again".
- The build runs with `GOTOOLCHAIN=auto` and `-buildvcs=false`: a ZIP has no `.git`.
- Test: `se/internal/runme/script_test.go` runs `RUNME` with a PATH of stand-ins only. A fake `apt-get` records its
  calls and "installs" by putting a stand-in `git` or `go` on that PATH. No real apt runs.
- Cases: nothing missing (no apt call); Git missing; no build and no Go; a bare host as a person who is not root
  (sudo, Git before Go); no apt (Git, Go); an empty package list; a failing apt.
- `RUNME.ps1` (Windows) does the same with winget (`Git.Git`, `GoLang.Go`). It reads PATH again from the registry
  after an install, since winget does not change the PATH of the session.
- Test debt: `RUNME.ps1` has never run. This container has no PowerShell, so it was not even parsed.
- README: one line for a download without Git (the ZIP of the release branch, then `sh <folder>/RUNME setup
  install`; on Windows the `.ps1` line).
- C21 use 1 now says: RUNME installs Git, and without a build Go, through the package manager. `ch6/contracts.json`
  is regenerated. F1 and IF2 in `ch7/board-export.json` already had the #841 text.

### Checked by hand (10 Dec, root, Ubuntu 24.04)

A copy of the repository without `.git` (the tracked files, copied), PATH without Go, a scratch home:

```
no go on PATH
ls: cannot access 'SE/.git': No such file or directory
0
RUNME: installing Go (apt)
no SE component installed
exit 0
no SE component installed
exit 0 (second run, the build is there)
```

The first run on this host also printed "go: downloading go1.24.0 (linux/amd64)": `GOTOOLCHAIN=auto` fetched
the Go that go.mod names over Ubuntu's Go 1.22. That run took 23 s. Git was present on this host. The Git install
is checked only by the test.

## The showcase (#842)

- `RUNME showcase` routes to `se showcase`, as every RUNME command but setup does. `showcase` is a tool of the
  registry (`registry/showcase.toml`, group E1), so the CLI, `se --list` and `se mcp` get it from there.
- `se showcase` (`internal/app/showcase.go`) makes `se-showcase-<date>-<time>` under the system temp folder with
  `se new`. It prints "showcase project: <folder>" first. Then it starts the first harness found with the SE agent
  in that folder, on the fixed prompt. Claude: `claude --agent se "<prompt>"`; Copilot: `copilot --agent se -i
  "<prompt>"`.
- With no harness: "se: refused: the showcase needs an agent; remedy: install Claude Code or Copilot, then RUNME
  setup install". Exit 2, no project.
- The contract lines are in C21 (use 14, error 4): C21 owns the RUNME commands and the start of the agent. C28 owns
  only the registry that lists the tool.
- I/O: `sio.IO` has a new field `Temp` (the system temp folder). Both mains set it. The runme main now builds `At`
  as the se main does, so the showcase reaches the temp folder through the modules of that folder.
- Memory cases: `se/tests/cases/C21.json`, C21.u14 (a fake claude) and C21.e4 (no harness). The runner gives no
  temp folder and no `At`, so in memory the project is made in the case folder. The runner is unchanged.
- Checked by hand with the real modules and a stand-in claude that logs its folder and arguments:

```
showcase project: /tmp/.../showcase/tmp/se-showcase-20261210-180602
exit 0
claude in /tmp/.../showcase/tmp/se-showcase-20261210-180602: --agent se The project: a tool that renames photos by the date they were taken. What do we do next?
```

## Open: two findings for the integrator

1. The agent does not get the terminal. `Programs.Run` (C38) captures stdin and stdout. So `RUNME setup install`
   and `RUNME showcase` start the agent with no terminal: no interactive session. A fix needs a contract change in
   C38, such as a run that hands the terminal to the program. I did not change it.
2. A fresh Git has no identity. On a bare host, Git that RUNME just installed has no `user.name`. Then `se new`
   fails at its first commit, and the showcase with it: "se: critical: cannot commit in se-showcase-... (Author
   identity unknown". The remedy text is also cut off there. Seen by hand with a scratch home.

## Tests

`cd se && go test ./...` and `go test ./tests/` pass. `python3 ch7/lint.py`, `claims.py`, `matrix.py` and
`waves.py --check` report no error and no gap. Their generated files changed for reasons outside this item, so I
did not commit them.

## Follow-up (CR-13 #845)

Row #845: concept-research took #844 for the person's identity decision while this ran.

### The agent gets the terminal

- C38 use 6: `Programs` has `Interactive(name, args, stdin, stdout, stderr)`. stdin, stdout and stderr go straight
  through, and it answers the program's exit code. A failing program is an exit code, not an error.
- The fake records the run in `Interactives`. A taught program gets the stdin `<terminal>`, so a case can see the
  hand-over in `.fake/<name>.log` without a runner change.
- `cli.Answer` has `Exit`: the exit code of a Done answer whose program had the terminal.
- `RUNME setup install` prints its report first, then starts the session interactively and exits with its code. So
  does `RUNME showcase`, after "showcase project: <folder>". `se mcp` hands buffers and no stdin, so an agent
  started there cannot take over the MCP stream.
- Tests: the contract suite case "an interactive run hands over the terminal" (fake, and real with `SE_REAL=1`),
  `TestFakeInteractive`, `TestRealInteractiveStdin`, `TestSessionGetsTheTerminal` (install), and
  `TestShowcaseHandsOverTheTerminal` (app). Memory cases: the new C21.u1b (install) and C21.u14 (now wants
  `<terminal>`).
- By hand, real modules, a stand-in claude that reads a line and exits 3, run under `script` (a terminal):

```
hello
SE 7.2.0 installed for claude
claude: stdin is a terminal
claude read: hello
claude: to stderr
exit 3
```

### The cut message of se new

- The cut was in the cause, not the remedy. `cli.note` keeps the first line of a cause with many lines. Git's
  identity error has many lines, so the line ended "(Author identity unknown" with no closing parenthesis.
- Fix in `cli.first`: when it cuts a text, it closes the parentheses the cut left open. This mends every
  `Fail("... (" + err.Error() + ")")` call, not only `se new`. `TestOneLine` now wants the closed form.
- The line now: "se: critical: cannot commit in p (Author identity unknown); remedy: commit se.toml, .gitignore in
  p". The remedy is whole, but it does not help: a commit by hand fails the same way. The person decided on 10 Dec
  that `RUNME setup install` asks for the identity (CR-13 #844); that is not built here.
- The memory case is a Go test, `internal/state/new_test.go`: a git fake whose commit fails with real git's text.
  The table runner has no setup step for a Git with no identity, and the runner is not mine to change.

### ch7 generated outputs (not committed)

After merging concept-research at 84e0352 and adding C21.u1b, the tools change three files:
- `ch7/claims.md`: the F1.v row has the #841 verification text ("a clean Linux machine that has only apt").
- `ch7/matrix.json`: F1's text and verification are the #841 ones; C21.u1b joins F1's cases.
- `ch7/matrix.md`: the F1 row lists C21.u1b.

The earlier drift (F3.ve dropped) is gone since the merge.

## The Git identity (CR-13 #846, from the person's decision #844)

- C37: `Git.Identity()` gives the identity a commit takes. The real module reads `git var GIT_AUTHOR_IDENT`, so
  both Git's settings and its variables count (the real test runner sets the variables). `Git.SetIdentity()`
  writes the global `user.name` and `user.email`.
- The git fake starts with the identity "SE Test", as a test machine has one. `NoIdentity()` takes it away. Its
  global writes are in `Global`. So no existing memory case sees a prompt.
- `RUNME setup install` asks once, after the packages and before the harness registration. It asks for the name
  and then the email, saves them, and adds "Git identity saved: ..." to the report. With an empty answer, or no
  terminal, it saves nothing. It then warns "Git has no identity: SE cannot commit", names the two git config
  commands as the remedy, and installs all the same.
- `Term.Ask` is new. `Term` now reads one byte at a time, so two questions in a row each get their own line. The
  old `Confirm` read through a buffer that could swallow the next line.
- Tests:
  - git module: the shared suite case (fake, and real with `SE_REAL=1`), `TestFakeIdentity` and
    `TestRealIdentity`. The real test writes only a `GIT_CONFIG_GLOBAL` file in a temp folder.
  - cli: `TestAskTwice`.
  - install: `TestIdentityAsked` (the prompt, the answers, both writes, the session, and no second prompt),
    `TestIdentityKnown` and `TestIdentityNotGiven`.
  - Table case C21.u1c: with an identity, nothing is asked.
- A table case for a Git with no identity cannot be written: the runner has no setup step for it, and the runner
  is not mine. The Go tests above use the same fakes.
- C21 use 1 keeps the unpack wording: the no-Git path stays in the product; only the README drops it (the
  integrator, 10 Dec).
- By hand, real modules, a scratch home and `GIT_CONFIG_GLOBAL` pointing to a scratch file, no Git identity, the
  answers from a file, and the stand-in claude:

```
Git has no identity yet: SE commits with it. Your name: Your email:
Git identity saved: Test Person <person@example.invalid> (git config --global)
SE 7.2.0 installed for claude
```

  The scratch gitconfig then held `name = Test Person` and `email = person@example.invalid`. A second install
  asked nothing.

## Q4.vb removed (CR-13 #847)

- The person (10 Dec): the README is final, the person judges it, and the newcomer test goes.
- Q4.vb is gone from `se/tests/cases/RQ.json` and from `ch8/items.json` (i9-suite). Q4's verification in
  `ch7/board-export.json` is "Inspection by the person: the person reads the README and judges it".
- S1.r2 keeps its run of the install line. It no longer serves Q4.v: the claims tool named Q4.v as no unit.
- `ch7/claims.md`, `matrix.json`, `matrix.md` and `waves.md` are regenerated and committed. lint, claims, matrix
  and `waves.py --check` report 0 errors, 0 gaps and 0 findings.
- `book/ch3.md` and `book/ch7.md` still show the old method; `book/gen.py` makes them, and I did not run it.
