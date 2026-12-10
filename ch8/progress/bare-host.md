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
