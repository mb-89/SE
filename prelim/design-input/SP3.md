---
id: SP3
title: jj beside Git for undo only
status: preliminary
element: Undo (side tool)
serves: [DEC-4d, Q19.b]
in: []
review: SE agent
---
# SP3 jj beside Git for undo only

Step 5.2 spike. 4d chose jj's operation log for undo, with uses counted and a sunset review. The undo tool works
locally and never pushes, so it needs no pre-push hook (5.5). This spike checks that jj can sit beside an existing
Git repository without changing how Git, SE's version control port and SE's hooks see it.

## Claim

`jj git init --colocate` in an existing Git repository lets `jj op undo` reverse the last repository operation
(a commit, a merge, a checkout, a reset) made by plain Git or by SE, and leaves a state that Git and SE read as
normal.

## Prediction

1. Colocated: after `jj git init --colocate`, `git status`, `git log` and SE's checks give the same answers as
   before.
2. Undo a commit made by `git commit`: `jj op undo` brings the branch back; `git log` agrees.
3. Undo a merge with a conflict resolved by hand: the pre-merge state comes back, files included.
4. Undo a checkout of another branch: the previous branch and working tree come back.
5. Nothing is pushed in any case; the remote refs are untouched.
6. jj imports Git's operations only when it runs; the spike records whether an operation made by Git before the
   last jj command can be undone, and how many steps back work.
7. Install: jj installs from the official sources with winget and on Ubuntu (Q7); its size is recorded.

## What refutes it

- Colocation changes what Git or SE sees (extra refs that SE's checks report, a detached HEAD after undo).
- An undo needs a push or a force push to be consistent.

## Budget

One child session, about one hour. Notes to `ch5/i2/spikes/jj/`.

## Builds on

- **quack5 src/modules/edits (undo, atomic manifest).** Undo of the agent's own edits through one atomic manifest already exists without jj. The spike adds that as the baseline jj must beat.

## Sources

- DEC-4d record (back-check: jj writes Git commits so the push guard still sees them).
- jj documentation: colocated repositories, `jj op log`, `jj op undo`.
