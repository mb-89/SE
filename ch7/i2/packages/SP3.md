---
id: SP3
title: jj spike
kind: spike
element: Undo
serves: [DEC-4d, Q19.b]
in: []
where: ch5/i2/spikes/jj/
---
# SP3 jj spike

For the person:

- A short trial: can jj, set up beside Git in a project, undo the last commit, merge or checkout, so that Git and SE
  see a normal repository afterwards and nothing is pushed? This decides whether the undo side tool keeps jj
  (DEC-4d).
- The baseline jj must beat is quackitect's undo of the agent's own edits, which needs no extra program.
- It runs in this cloud container on throw-away repositories with a local bare remote; no real project and no
  GitHub repository is touched.
- The install on Windows (winget) is answered from jj's documentation and winget's package list, marked "not run";
  the Linux install is run and its size recorded.
- Nothing is needed from you. If the claim fails, the note proposes the fallback (quackitect's edit undo, or a
  revert commit).

## What it does

It tests the claim of the preliminary design input (`prelim/design-input/SP3.md`): `jj git init --colocate` in an
existing Git repository lets `jj op undo` reverse the last repository operation made by Git or SE, and leaves a state
that Git and SE read as normal. The note `ch5/i2/spikes/jj/README.md` marks each of the seven predictions held or
failed. UN1 builds on it.

## Decisions

| # | Decision | Because | Rejected |
|---|---|---|---|
| D1 | Take the claim, the seven predictions and the refutation of the preliminary input as they are. | Clear and testable. | |
| D2 | jj from its official release for Linux x86-64 (the release archive of the jj project), version pinned and recorded. | Q7: official sources. The container has no winget. | Build from source with cargo: not the way a person installs it. |
| D3 | Each case on a fresh repository in a temporary folder with a bare repository as `origin` (DEC-U40: no GitHub). After each undo: `git status`, `git log`, `git show-ref` and SE's own checks (`go run ./cmd/se status` where it runs) compared with the state before the operation. | Prediction 1 and the refutation: extra refs or a detached HEAD. | |
| D4 | "Nothing pushed": the bare remote's refs are listed before and after every case and must be equal. | Prediction 5; DEC-4d: jj never pushes. | |
| D5 | Prediction 6 (Git operations made between jj commands): the note records how many Git operations back an undo reaches when jj ran only before the first. | jj imports Git's operations only when it runs. | |
| D6 | The baseline: quackitect's `src/modules/edits` undo is read and described (what it undoes, what it cannot); not run. | The preliminary input names it. | Port it now: that is UN1's choice after the note. |
| D7 | Throw-away scripts in Go beside the note, as their own module. No code in `se/`. | A spike's code may be thrown away (brief). | Shell scripts: Go only. |

## Questions the note answers

1. Does colocation change what Git or SE sees?
2. Does `jj op undo` reverse a commit, a resolved merge and a checkout, files included?
3. Is anything pushed in any case?
4. How far back does undo reach when Git made several operations since jj last ran?
5. How is jj installed on Ubuntu and Windows, and how large is it?

## Ports and messages

None in SE. The spike informs UN1 (Undo as a side tool).

## Checks

Per prediction: held, failed, or "from documentation, not run", with the commands, the before and after states, and
the size and version of jj.
