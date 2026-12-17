---
id: SP3
title: jj spike note
claim: failed as stated; held with a repair step
recommendation: keep only Git
---
# SP3 jj spike note

**Bottom line: keep only Git.** Git's reflog undid every case that jj undid, in smaller steps, with no new
program. jj cannot replace Git either: it needs Git to push and fetch, and it runs no Git hooks.

For the person:

- The claim failed as stated. One `jj undo` after a Git step takes back only half of it. The branch comes back,
  but HEAD stays detached on the undone commit. Two undos after a checkout went to jj's empty root commit and
  emptied the working tree.
- jj held with a repair step: `jj op restore` to an operation the tool recorded before the step, then `git switch`
  back to the branch. That brings back commit, merge, checkout and reset exactly. Nothing was pushed in any case.
- Git alone did the same: one reflog step back (`git reset --keep HEAD@{1}`, or a switch back after a checkout).
  It held in every case and took back one Git commit at a time. jj took back three at once.
- Uncommitted edits: neither tool brings them back without a snapshot. With one (jj's on any jj command, or
  `git stash create` kept under a ref of SE's), both brought them back.
- "Only jj" is not possible: jj needs Git 2.42 or newer for push and fetch. jj runs no Git hooks. SE's guard
  lets every `jj` line through, `jj git push -b release` included.
- Proposal: UN1 builds `se tool undo` on Git's reflog plus SE's own snapshot ref. DEC-4d (jj) is reversed. That is
  your decision: "Open" below.

## Answers to the design input

| Test | Result | Evidence |
|---|---|---|
| J-1 colocate | held | Git's status, branches, tags, HEAD and files are the same. jj adds `refs/jj/keep/*` refs (3 after init), so `git log --all` shows 3 commits instead of 1. `.jj/` is ignored by Git. |
| J-2 se-checks | held | `se status`, `se check` and `se state` give the same answers before and after colocation. |
| J-3 undo-commit | failed with `jj undo`; held with restore and switch | one undo: branch back, HEAD detached on the new commit, new files in the tree. |
| J-4 undo-merge | as J-3 | the merge with a hand-resolved conflict comes back exactly with restore and switch. |
| J-5 undo-checkout | as J-3 | two undos went past the colocation to jj's root commit: no HEAD, empty tree. |
| J-6 undo-reset | as J-3 | the lost commit and its files come back with restore and switch. |
| J-7 nothing-pushed | held | the ref hash of the bare remote is the same in every case. |
| J-8 batch | see below | jj imports Git steps only when jj runs. Three Git commits with no jj command between were one jj step. |
| J-9 detached | failed | after every jj undo or restore, HEAD is detached. Only an explicit `git switch` fixes it. |
| J-10 install | from build and documentation | see "Install". |
| J-11 git-uses | see "Does SE still need Git?" | |
| J-12 undo-dirty (added) | failed for both tools | edits made after the last jj command are lost by `git reset --hard`; jj never saw them. |
| J-13 snap-dirty (added) | held for both tools | a snapshot before the reset brings the edits back, by jj or by Git. |

All numbers: `results/cases.txt` (44 case lines); the full commands and outputs: `results/run.txt`.

## Does SE still need Git?

Yes. Each use, checked:

| Git use | jj covers it? | Evidence |
|---|---|---|
| Push and fetch (GitHub, the bare remote) | only through Git: jj runs Git for remote operations and needs Git 2.42 or newer | J-11e pushed to the bare remote; jj's install page, "Runtime Requirements" |
| Pull requests | no: jj has none; the GitHub CLI needs `GIT_DIR=$(jj git root)` when the folder is not colocated | jj's "Working with GitHub" page |
| Git hooks (pre-push, pre-commit) | no: jj runs no hooks | J-11a, J-11b: a refusing hook did not run, and the commit was made; jj's Git compatibility page, "Hooks: No" |
| SE's guard of agent commands | no: every `jj` line is "unguarded", allowed and logged | `results/guard.txt`: `git push origin release` hits the release step (refused by default); `jj git push -b release` hits nothing |
| SE's version control door and other tools that read `.git` | only colocated; in a jj-only folder Git finds no repository, so SE sees a foreign folder | J-11d |
| Go's `-buildvcs` | colocated: stamped as before; jj-only: builds, no revision stamp | J-11c; RUNME builds with `-buildvcs=false` anyway |
| Windows install | one more program: `winget install jj-vcs.jj`, and Git is still needed | jj's install page (not run: no Windows machine) |
| Editors (VS Code, JetBrains) | their Git views need a colocated `.git` | jj's Git compatibility page (not run) |
| CI | GitHub's checkout is Git; jj plays no part | not run |
| Git LFS, submodules, `.gitattributes`, worktrees | no | jj's Git compatibility page |

## The three options

| Option | What it gives | What it costs |
|---|---|---|
| **Only Git (proposed)** | undo of commit, merge, checkout and reset by the reflog, one step at a time (J-3 to J-8). With an SE snapshot ref, uncommitted edits too (J-13). | UN1 writes a small reflog reader and a snapshot ref in SE's Git door. No new program. |
| Only jj | nothing more than both | not possible: jj needs Git to push and fetch. SE's Git door (3375 lines, used by 37 files), the guard and the hooks would need a jj form. |
| Both | jj's operation log | 45 MB more per machine (33 MB stripped), a second tool the guard cannot read, detached HEAD after each undo, coarse batches, and an undo that can overshoot to an empty tree. |

## Install

- Linux: built here with `cargo install jj-cli --locked --version 0.45.1`. The binary is 45 MB (33 MB stripped).
  The proxy blocked the release download from GitHub. jj 0.46 to 0.48 need rustc 1.97.1; this container has
  1.97.0.
- Windows: `winget install jj-vcs.jj` or `scoop install main/jj` (from documentation, not run).
- Ubuntu: no apt package is named; the release archive or cargo (from documentation). Ubuntu 22.04's Git is
  too old for jj.

## Baseline: quackitect's edit undo

`src/modules/edits` journals both halves of every file the agent's edit tools write, under `.se/.runtime/undo`.
An undo writes the old text back and refuses when a file drifted. It covers the agent's own edits, not a commit,
merge, checkout or reset. It needs no program. It stays useful beside a reflog undo: it covers edits that were
never committed.

## How the probe works

`probe/main.go` (Go, its own module) makes a Git repository and a bare repository as its origin in a temporary
folder for each case. It compares what SE's door reads (status, log of branches, remotes and tags, the refs
outside `refs/jj/`, HEAD, the branch, a hash of the files) before the step and after the undo. Each case runs with
five undo forms: `undo1`, `undo2`, `restore`, `restore+switch` and `git-reflog`. Run: `go run ./probe <jj> <se>`.

`guardprobe/zz_jjprobe_test.go.txt` was run once as a test in `se/internal/checks` and then moved out.

## Open

- O1 (for the person): DEC-4d chose jj. This spike proposes Git's reflog and an SE snapshot ref for UN1, and no jj.
  UN1's card says "through jj's operation log" and must change with it.
- O2 (for UN1): what goes in a snapshot, and when: before each SE command that writes, or on each hook event.
- O3 (finding): `se/internal/io/programs` lists `jj` as a program agents may run. If jj goes, that entry goes.
- O4 (finding, if jj stays): SE's guard reads no `jj` line, so `jj git push` passes the release-push step.
