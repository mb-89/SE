# Spike: Git's own hooks judge the acts of Git

The question: can a hook of Git judge a push or a commit where it really runs? Today a reader guesses the folder from the text.

The answer: yes, for the acts of Git. For the files, a look at the file after the call does the same. A small reader stays for the rest.

## Who stops what

2754 lines, 1780 of them must be refused. The folder "guard-harness" has the lines. "Through" is refused by nobody; "no cause" is refused though it is harmless.

| | through | no cause |
|---|---|---|
| main's reader | 588 | 130 |
| reader-3 | 101 | 86 |
| hooks and main's reader | 310 | 88 |
| hooks and reader-3 | 84 | 78 |
| hooks, the look at the files, and main's reader | 112 | 69 |
| hooks, the look at the files, and reader-3 | 73 | 69 |

By number the small shape does not beat reader-3. By kind it does. All its 112 lines are writes outside the repository. Reader-3 also lets
through 17 pushes, commits and merges, and 24 writes to the settings.

The bash lines with acts of Git ran with a real Git, a project and a remote folder. Each ran without and with the hooks: 2794 pairs of runs.
Without the hooks a guarded branch moved in 709 lines. With them no push to main and no force got through, and no harmless act was stopped.

What is calculated and not run:

- The 152 lines of PowerShell with an act of Git. No PowerShell is here. Git is the same program there.
- The look at the files. In all 396 lines that change `se.yaml` or `.se` in the project, the line also names it.
- 12 lines with recursion.

The table counts pushes from a second working tree as harmless. They are not: the hooks stop them, and each reader lets them pass.

## How it works

- `hooks/act` is one script for `commit-msg`, `pre-push` and `post-merge`. A normal call starts no program.
- The variable `CLAUDECODE` tells the agent's shell from the terminal of the person. The person is never stopped.
- SE's own Git runs with `core.hooksPath` switched off for that one process. So no sign is needed that an agent could copy.
- The hooks come in by two ways. The project's own setting `core.hooksPath` covers each shell and each second working tree. `GIT_CONFIG_COUNT` in `CLAUDE_ENV_FILE` covers other clones too, and a changed setting.
- Claude Code gives that file to PowerShell only when each line is a plain assignment. SE writes a line for the PATH there, which is none.
- A clone never switches hooks on by itself. SE must do it at the start of a session.

## What it costs

Starts of the script, and the time on this Linux machine:

| | starts | more time |
|---|---|---|
| status, checkout, fetch, stash, rebase | 0 | none |
| commit | 1 | 3 ms |
| push | 1, and 1 for its commit | 5 ms |

A start of `sh` on Windows is not measured here.

`hooks/act-every-move` uses `reference-transaction`, which sees each move of a branch before it happens. It is too dear: 400 starts for a fetch of 200 new branches, 108 for a rebase of 10 commits.

## What stays open

- Words that switch the hooks off: `--no-verify`, `core.hooksPath`, `GIT_CONFIG_`, `env -i`, `git send-pack`. A look for the words in the line refuses them, whatever the folder.
- A merge that only moves local main forward is told afterwards, not stopped. The rule is a warning by default.
- `git reset`, `git branch -f`, `git update-ref` and `git fetch . x:main` on local main give no sign. The push of it is stopped.
- A new project whose main no remote has is free.
- The look at the files comes after the write, and puts the file back. A command in the background writes later than the look. The person may change the same file in that moment.
- A write outside the repository: only the reader sees it. Main's reader lets 112 of these lines through, the same as today.
- `gh pr merge` and the API: the words in the line, as today, and GitHub's own rule on main.

## The size

| | lines |
|---|---|
| main's reader | 3503 |
| reader-3 | 5836 |
| main's reader without the branches and folders of Git, about | 3080 |

That is 47 % less than reader-3, a little under the half that was asked for. The number 3080 is an estimate from the list of functions; nothing is taken out yet.

## Run it

Put these files into the folder "guard-harness" of `provisional/guard-harness`, and run `forms.py 2ec42aecc`, `hookforms.py`, `hooksum.py`, `combine.py`, `rowcheck.py`, `files.py`, `extra.py` and `cost.sh hooks/act`. `hooks` needs the links `commit-msg`, `pre-push` and `post-merge` to `act`. It needs root, for each line runs in a cell of its own.
