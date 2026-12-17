---
id: SP3
title: jj spike
kind: spike
group: SP3
element: Undo
serves: [DEC-4d, Q19.b]
in: []
where: [ch5/i2/spikes/jj/]
estimate_min: 150
---
# SP3 jj spike

For the person:

- The spike finds out whether jj can undo your last repository step: a commit, a merge or a checkout. Git and SE
  must see the repository as before. If it holds, `se tool undo` (UN1) is built on jj.
- Every case runs on a throw-away repository in a temporary folder, with a local stand-in for the remote. Nothing
  touches GitHub or your projects, and no case pushes.
- Main question for you later: jj imports Git's steps only when jj runs. One undo may then take back several Git
  steps at once. The note counts how often that happens and how far back undo reaches.
- Risk taken: jj adds a hidden `.jj` folder beside `.git` in each project where undo is used. The spike checks that
  Git ignores it and that SE's checks report nothing new.
- You do nothing during the run. jj is one more program that SE installs; the note records its size.
- Your question at bless: if SE uses jj, does it still need Git? The note lists each Git use that jj cannot
  cover and recommends one of three: only Git, only jj (Git as its storage and remote format), or both, with
  the cost of each. If only one stays, the other goes.

## Changes at bless

The person blessed it with this change: "ok. if we use jj, do we still need git? spike. If we dont need both, we
should only keep one." Applied as decision J10 and test J-11 below. Undo stays a side tool either way
(UN1): it runs through `se tool` from any folder and does nothing in a folder that is not a repository.

The design input was copied from the design branch of front 2: the first design branch had dropped it.

## What the package does

It tests the claim of the preliminary input (`prelim/design-input/SP3.md`). The claim: run `jj git init --colocate` in an
existing Git repository. Then `jj op undo` reverses the last operation of plain Git or of SE: a commit, a merge, a
checkout or a reset. Git and SE then read the state as normal. The note `ch5/i2/spikes/jj/note.md` marks each of the
seven predictions held or failed, with the jj and Git versions. UN1 (undo as a side tool) builds on it. If the
claim fails, DEC-4d's rejected options come back for the person: a forward revert, or quackitect's own undo of the
agent's edits.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| J1 | Take the claim, the seven predictions and the two refutations of the preliminary input as they are. | Clear, and each can fail. | |
| J2 | Every case runs in a new temporary folder: a Git repository and a bare repository as its `origin`, both local. | DEC-U40: no GitHub repository in any test or agent run; a local bare repository is the remote. | A sandbox on GitHub: DEC-U40 removed it. |
| J3 | "Nothing pushed" is checked by a hash of all refs of the bare repository before and after each case. | A push of any kind changes a ref; the hash shows it with no network. | Trust that jj was not asked to push: the claim is about what jj does on its own. |
| J4 | "Git sees the same" is checked by the output of `git status --porcelain`, `git log --all --oneline`, `git for-each-ref` and `git rev-parse HEAD`, before colocation and after it. After an undo, the same outputs are compared with those before the undone step. | These are what SE's version control door reads (VC1). A byte diff leaves no room to argue. | Read the working tree by eye. |
| J5 | SE's own checks: the old `se` checks of a Git tree run before and after colocation; any new finding is a failure. | Refutation 1 names SE's checks. | Skip SE: the refutation could not fail. |
| J6 | Prediction 6 (Git steps between jj commands) runs as two cases. A: one Git commit, then `jj op undo`. B: three Git commits with no jj command between, then one `jj op undo`, then `jj op log` to count what came back. | This is the open point of UN1. The person must know whether one undo can take back more than one step. | One case only: it would hide the batching. |
| J7 | jj is installed from its official release for Linux in this container. Windows (winget id) and Ubuntu (apt or the release) are answered from the official install documentation, marked "from documentation". The size of the binary is measured. | Q7: official sources only. No Windows machine is attached. | A build from source with cargo: not what a person's machine would get. |
| J8 | The baseline: quackitect's undo of the agent's edits (one atomic manifest, `src/modules/edits`). The note says which cases it covers and which it cannot (merge, checkout). | The preliminary input names it as what jj must beat. | No baseline: the person could not judge what jj adds. |
| J9 | Throw-away scripts beside the note. Nothing goes into `se/`. A probe of SE's guard runs once as a test file and is then moved out of `se/`. | Brief: a spike's code may be thrown away. | |
| J10 | Answer "Git, jj, or both" from evidence: each Git use of SE and of the person is checked against jj, by a run where possible (push to the bare remote, hooks, the guard, `.git` readers, `-buildvcs`) and from documentation where not (GitHub pull requests, Windows, editors, CI). | The person's change at bless. | Answer from opinion: the person asked for a spike. |

## Ports and message types

None in SE. The spike informs UN1 (`se tool undo`), which goes through the side-tool launcher of TL1.1 and writes
one log line per use (DEC-4d: uses counted).

## Tests

A spike writes no contract tests. Each case is one run of `run.sh` with its outputs in `results/`, and each can
fail:

- J-1 `colocate`: after `jj git init --colocate`, the J4 outputs equal those before; `.jj` is ignored by Git.
- J-2 `se-checks`: the old SE checks give no new finding after colocation.
- J-3 `undo-commit`: a `git commit`, then `jj op undo`: the J4 outputs equal those before the commit.
- J-4 `undo-merge`: a merge with a conflict resolved by hand, then undo: the state before the merge, files included.
- J-5 `undo-checkout`: a checkout of another branch, then undo: the previous branch and working tree.
- J-6 `undo-reset`: a `git reset --hard`, then undo: the lost commit and files are back.
- J-7 `nothing-pushed`: in every case the ref hash of the bare repository is unchanged (J3).
- J-8 `batch-a` and `batch-b`: J6; the note records how many Git steps one undo took back.
- J-9 `detached`: after every undo, HEAD is on its branch, not detached (refutation 1).
- J-10 `install`: the Linux release runs; Windows and Ubuntu from documentation, with the size.
- J-11 `git-uses`: for each Git use (GitHub push and pull requests, the pre-push guard and Git hooks, tools that
  read `.git`, Windows install, Go's `-buildvcs`, editors, CI), jj covers it, covers it only through Git, or not.

## Interfaces

None in SE: a spike adds no way in or out. The note feeds UN1, whose interface is planned as: the person (or an
agent) runs `se tool undo` through the side-tool launcher (TL1.1) in any folder; no request fields; the answer is
one line naming the operation taken back, or "not a repository, nothing done". One log line per use (DEC-4d).

The suite of `se/` stays green and unchanged.

## Design output

Bottom line: the claim failed as stated and held with a repair step. The note recommends keeping only Git. The
note is `ch5/i2/spikes/jj/note.md`.

For the person:

- One `jj undo` takes back half of a Git step and leaves HEAD detached. `jj op restore` to a recorded operation,
  then `git switch` to the recorded branch, brings back a commit, a merge, a checkout and a reset exactly.
- Git's reflog alone did the same in every case, one Git commit at a time. jj took back three commits at once.
- jj cannot replace Git: it needs Git to push and fetch, and it runs no Git hooks. SE's guard lets every `jj`
  line through.
- Proposal: build UN1 on Git's reflog and an SE snapshot ref, and drop jj. This reverses DEC-4d: your decision.

## What was built

- `ch5/i2/spikes/jj/probe/`: a Go program, its own module, that runs 44 case lines on throw-away repositories.
- `ch5/i2/spikes/jj/results/`: `cases.txt` (verdicts), `run.txt` (commands and outputs), `guard.txt` (how SE's
  guard reads jj lines).
- `ch5/i2/spikes/jj/note.md`: the answers, the Git uses, the three options and their costs.

## Differences from the design input

- jj 0.45.1, built with cargo: the proxy blocked the release download (J7 rejected cargo). Newer jj needs a newer
  rustc than the container has.
- jj 0.45 has `jj undo` in place of `jj op undo`, and `jj git init` colocates by default.
- Added undo forms (`undo2`, `restore`, `restore+switch`, `git-reflog`) and cases J-12 and J-13 (uncommitted
  edits). Without them the note could not compare jj with Git alone.
- J-2 used `se status`, `se check` and `se state` of the current build as "SE's checks".
- The guard probe ran once as a test file in `se/internal/checks` and was moved out. `se/` is unchanged.

## Findings for later packages

- UN1: its card says "through jj's operation log". If the person takes the proposal, it becomes Git's reflog
  plus an SE snapshot ref (`git stash create` kept under `refs/se/`).
- `se/internal/io/programs` lists `jj` among the programs an agent may run. It goes if jj goes.
- If jj stays: the guard must read `jj` lines (`jj git push` passes the release-push step today), and the undo
  must switch back to the recorded branch after each restore.
