---
id: SP3
title: jj spike
kind: spike
group: SP3
element: Undo
serves: [DEC-4d, Q19.b]
in: []
where: [ch5/i2/spikes/jj/]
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
| J9 | Throw-away scripts beside the note. Nothing goes into `se/`. | Brief: a spike's code may be thrown away. | |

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

The suite of `se/` stays green and unchanged.
