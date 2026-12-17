---
id: MS1.5
title: Cloud environment runs one setup script from the repository
group: MS1
serves: [MS1]
in: [MS1.4, HUB1.10]
where: [tools/cloud-setup.sh]
estimate_min: 45
---
# MS1.5 Cloud environment runs one setup script from the repository

Outcome: a new cloud session of this repository has SE from night installed and shows exactly one status band, SE's.

Bottom line: `tools/cloud-setup.sh` fetches the night branch through the session's clone, installs SE from it, and
removes the old `se-band`. It never fails the container start. The environment calls it with one line (below).

## For the person

- The environment's setup script becomes this one line (it runs from the folder that holds the checkouts):

  `git -C SE fetch -q origin claude/happy-tesla-va0d5i-night && git -C SE show FETCH_HEAD:tools/cloud-setup.sh | sh -s -- SE || true`

- Every later fix goes into `tools/cloud-setup.sh` on night; the environment line stays.
- Choice: the script fetches night through the clone with `git`, and unpacks it into a temporary folder. The session's
  own checkout stays on its branch. Rejected: a download from `raw.githubusercontent.com`, which needs that host in a
  limited network; a checkout of night in the session's clone, which changes the branch the session works on.
- Risk: each new container builds SE with Go (about 35 s with an empty Go cache).

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Setup | the cloud environment, as root, after the clone | `sh -s -- SE` on the script's text from night | checkout folder (default `SE`); `SE_BRANCH` (default night) | exit 0 always; one status line on standard error |
| Install | the script | `sh RUNME.cmd setup install` in night's unpacked tree | - | `~/.se`, `~/.config/se/hook.json`, plugin `~/.claude/skills/se/` |

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | Fetch night with `git -C SE fetch`, unpack with `git archive | tar` into a temporary folder, install from there, remove the folder. | Works whatever branch the session's checkout is on; leaves it untouched. | `git checkout` of night in the session's clone. |
| C2 | Remove `~/.claude/skills/se-band` first. | The old band of AB5.3 (MS1.4 finding 4); SE's plugin draws the band. | Leave it: two bands. |
| C3 | Every failure is a line on standard error and exit 0. | The card: it never fails the container start. | `set -e`: one failed fetch stops the session. |

## Tests

Runs of the script (shell, no Go test: the script is the bootstrap, like `RUNME.cmd`):

- From a fresh `--depth 1` clone of the default branch `main`, with `HOME` an empty folder that holds only an old
  `se-band`: SE installed (`~/.se/bin/se`, `se-hook`, plugin `se`), `se-band` gone, the clone still on `main`
  with no change. About 34 s.
- No clone (`nothing`): "no clone of SE in nothing; SE is not installed", exit 0.
- A branch that does not exist: "cannot fetch no-such-branch; SE is not installed", exit 0.
- The one-line call above, with `SE_BRANCH` set to this branch (night does not hold the script before the merge):
  SE installed, `se-band` gone.

## Red

- Before the script, this container had `se-band@skills-dir` 0.1.0 and `se@skills-dir` loaded: two band modules
  (MS1.4).

## Design output

### For the person

- **Outcome reached in this container; a new cloud session is not checked yet.** I ran the script for real here
  (`SE_BRANCH` = this branch). Then a real `claude -p` session loaded one plugin of the skills folder, `se@skills-dir`,
  and one band module: "hooks module se@skills-dir loaded". The check in a new cloud session comes after the
  environment line is set. → mb-89/SE#2735
- The one line for the environment is above.

### Findings

1. The install warns "Git has no identity" in a fresh container. The session's harness sets its own identity later.
   → no issue: a warning only; the install goes on.

### Decided without a person

- C1 to C3. Sure: high.

### Time

- **Work:** 20 min (script, five runs). **Overhead:** 10 min (reading the card, this file). **Lost:** 0.
