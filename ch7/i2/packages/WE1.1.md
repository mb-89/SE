---
id: WE1.1
title: Worktree ready in one step
group: WE1
serves: [C1.a]
in: [SB1]
where: [se/internal/vc/worktree/setup.go]
---
# WE1.1 Worktree ready in one step

For the person:

- One call makes a fresh workspace for a worker: its own branch, the project's own hooks, the dependencies installed, and no settings carried over from another project.
- The workspace lives in SE's state folder, outside your project folder.
- A worker cannot start if Git has no name and email; SE stops at once and says how to set them. SE never invents an identity.
- If any step fails, nothing is left behind.
- Dependencies are installed for Go, uv and npm projects. Rejected: free setup commands in a setting.
- Risk: tested on Linux only; Windows is the known debt.

## Hub decision

No change from DEC-U46.

## What the package does

It makes a fresh Git worktree ready for a worker in one call: a new branch from a base, the project's own hooks,
a Git identity that commits work, the dependencies installed, and an environment with nothing inherited from
another project. It gives back the folder and the environment the worker starts with. AB2.1 (`session/start`) and
AB3.1 call it; WE1.2 checks the result. DEC-U29 asked for it after earlier builds lost time on half-ready worktrees.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| W1 | Package `se/internal/vc/worktree`, function `Setup(Options) (Ready, error)`. `Options`: the repository port, the base ref, the branch, the folder, the programs port, the environment of the caller. `Ready`: the folder, the branch, the environment for the worker, and the steps done. | The card's `where`. One call is the card's "one step". | A command: no caller needs one yet; AB2.1 calls the function. |
| W2 | The version control port gets `AddWorktree(dir, branch, base)` and `RemoveWorktree(dir)`, in the real door and the git fake. Ported from quack5 `src/modules/git` (`door_refs.go`). | Only the door runs Git (5.5 black box). The prelim plan names this reuse. | Run `git worktree` through the programs port: Git outside its door. |
| W3 | The folder is in SE's state folder, `<state>/worktrees/<branch with / as ->`, never inside the repository. `statedir.Outside` checks it. | A worktree inside the repository shows as untracked files and its tools scan the parent. | A sibling folder of the repository: it writes beside the person's projects. |
| W4 | Hooks: when the project tracks `.githooks/`, `Setup` turns on `extensions.worktreeConfig` and sets `core.hooksPath` to the worktree's `.githooks` for this worktree only (`git config --worktree`). Without `.githooks/`, it sets an empty per-worktree `core.hooksPath`, so no hook path of the main checkout or the person's global settings applies. | DEC-7e (the tracked hook); "nothing inherited" (the card). A shared hook path would run another checkout's hooks. | Copy the hooks into `.git/hooks`: a copy goes stale. |
| W5 | Identity: `Setup` reads `Identity()`. With none, it refuses with Q5 (cause, expectation, remedy `git config --global user.name` and `user.email`). It sets no identity itself. | VC1 D4: only Installation sets the identity. A worker that cannot commit must stop at the start, not at its first commit. | Make up a worker identity: commits under a name nobody owns. |
| W6 | Dependencies: one step per marker file at the worktree's top or in a top-level folder: `go.mod` gives `go mod download`; `uv.lock` gives `uv sync --frozen`; `package-lock.json` gives `npm ci`. Each runs through the programs port in its folder. A step that fails stops `Setup` with its output in the refusal. A missing program is a refusal that names RUNME. | The three ecosystems SE and its projects use today (Go; obs through uv; pages tools through npm). The lock files make the install repeatable. | A project setting with free commands: a shell string, against DEC-U28. Detect more ecosystems now: no project needs them. |
| W7 | Environment: the worker's environment is the caller's without the variables that bind to another project: `VIRTUAL_ENV`, `CONDA_PREFIX`, `PYTHONPATH`, `PYTHONHOME`, `NODE_PATH`, `GIT_DIR`, `GIT_WORK_TREE`, `GIT_INDEX_FILE`, `GIT_CONFIG*`. `PATH` loses entries that point into another virtual environment (a `bin` or `Scripts` folder with a `pyvenv.cfg` beside it). | The card's "nothing inherited"; the planted gap of WE1.2 is an inherited virtual environment. | Start from an empty environment: the harness needs its own variables. |
| W8 | A folder or branch that already exists is refused with Q5; `Setup` changes nothing then. A failure after the worktree is added removes it again (`RemoveWorktree`) and deletes the branch. | One step: ready, or nothing left behind. | Reuse an existing worktree: it may hold another worker's state. |
| W9 | Tests run on the git fake and a programs fake. The door suite (`SE_REAL=1`) runs the card's test: a bare repository in a temporary folder seeded by `sandbox.Reset` with a Go module, then `Setup`, then `go build ./...` and `go test ./...` in the worktree pass at the first run. | DEC-U40: no GitHub sandbox; only the door suite meets real Git. SB1's finding. | A GitHub repository: DEC-U40. |
| W10 | Windows: `GOOS=windows go build ./...` passes and the paths use `filepath`. The Windows run of the door suite is not run here (debt D1). | Standing rule "harness-neutral": Windows is debt D1. | |

## Ports and message types

- `sio.VersionControl` (with `AddWorktree`, `RemoveWorktree`), `sio.Programs`, `statedir`.
- No hub message. No contract row in the verification table for WE1.1.

## Tests

`se/internal/vc/worktree/setup_test.go` (git fake, programs fake):

- W-1 `TestSetupMakesAReadyWorktree`: branch from base, hooks path per worktree, the identity read, `go mod
  download` run in the module folder, in this order.
- W-2 `TestNoIdentityRefused`: refused with Q5 before any change.
- W-3 `TestNoHooksFolderClearsHooksPath`: an empty per-worktree `core.hooksPath`.
- W-4 `TestInheritedEnvironmentDropped`: each variable of W7 and a virtual environment entry of `PATH` are gone;
  others stay.
- W-5 `TestDependencyStepPerMarker`: `go.mod`, `uv.lock`, `package-lock.json`, and none.
- W-6 `TestFailedStepLeavesNothing`: a failing `go mod download` removes the worktree and the branch.
- W-7 `TestExistingFolderOrBranchRefused`.
- W-8 `TestFolderOutsideRepository`: a folder inside the repository is refused.

Door suite (`se/internal/io/git/`, fake and `SE_REAL=1`):

- D-1 `AddWorktree` and `RemoveWorktree`: the folder is on the new branch at base; after removal, no folder and no
  worktree entry.
- D-2 (`SE_REAL=1` only) the card's test: a sandbox seeded with a Go module; after `Setup`, `go build ./...` and
  `go test ./...` pass in the worktree at the first run.
