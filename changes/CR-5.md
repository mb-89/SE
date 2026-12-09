**CR-5: contract gaps found in wave 1** (8 Dec 2026)

State: decided by the integrator during the unattended build (8.4); open to the person's review. Input: [ch8/review-w1.md](../ch8/review-w1.md) (findings 2, 3, 13 to 18, 21, 22) and [ch8/wave-notes.md](../ch8/wave-notes.md).

## Why
The wave 1 code had to guess where a contract was silent. Each guess is a defect that waits. Rule: a trivial fix is made; a real choice is asked. None of these changes a requirement, a design choice or a gate verdict. Each fills a gap with the answer that keeps the existing rules. The person can reverse any of them.

## Decisions
| # | Source | Contract | Decision |
|---|---|---|---|
| D1 | f2 | C37, C02 | `git.commit` takes the paths to commit. E2 commits only the changed files in the step's owned paths; never `add -A`. |
| D2 | f3 | C04 | A set on a layer that changed outside `se config` starts from that layer as at HEAD (project) or empty (chat). The answer names the dropped change. |
| D3 | f13 | C18 | A push that fails after the local landing is not a refusal. The landing stands; the answer is a result with a warning (C43): "landed a1b2c3 on main; not pushed: <the remote's reason>". Same rule as a checkpoint (C26). |
| D4 | f14 | C36, C06 | `files.append(path, line, by)`: one append per line, never a rewrite. The op log uses it. |
| D5 | f15 | C39 | `harness.caller()` gives the chat and who called (agent or person). Claude Code: the SessionStart hook writes `SE_CHAT_ID` to `CLAUDE_ENV_FILE`, so every shell call of the agent carries it; a call without it is the person's. Copilot: wave 0, Copilot half. |
| D6 | f16 | C39, C20 | `harness.spawn_depth()` gives the depth. Unset in Claude Code counts as 1 (the install sets it, A12). Copilot: 4 by default. |
| D7 | f17 | C37, C18 | `git.default_branch()`: `origin/HEAD` when set, else `init.defaultBranch`, else the one of `main` or `master` that exists. The remote is the default branch's upstream remote, else the only remote; with none, the landing stays local and says so. |
| D8 | f18 | C37 | Trailers are an ordered list of key and value; a key may repeat. One `SE-Chat-Setting` trailer per setting. |
| D9 | f21 | C07, C41 | `se decide "<title>" --option A --option B`. Fewer than two options -> refused. A decision file starts with the front-matter line `format: madr/4`. |
| D10 | f22 | C42, C02 | With no `process/model.toml`, the model of the installation is used. The SE version in a checkpoint trailer is the version of the `se` program. |
| D11 | notes | C06 | `logged(path)` reads the last hash line of a path (E2, C04 error 4). |
| D12 | notes | C37 | `git.log` gives each commit's id, date, author and trailers (C33 "since"). |
| D13 | notes | C39 | A hook event carries the working folder (`cwd`) of the call. |
| D14 | notes | C33 | A bad `/se-config` is a refusal in the C43 form; nothing changes. |
| D15 | notes | C18 | A landing reads error and critical findings only. A missing tool of a warning-level rule does not stop it. |
| D16 | f1, f6 | C18, C02 | New errors: uncommitted changes refuse a landing; a checkpoint or a project setting on the default branch is refused. |
| D17 | review | ch7 | Test defects: C02.u2, E2.b4 and C33.u2 commit on main (setups need a work branch); E9.b6 (looks for the retro sentence), C29.u6 (findings as additional context), C33.u4 (the date), a checkpoint with `.se/` files present. |
| D18 | fix-1 | C02, C37, C43 | The first commit of a new project may be on the default branch. `git.untracked()`; the C41 local paths count as ignored without a `.gitignore`. A multi-line cause from another program keeps its first meaningful line. |
| D19 | fix-A | C37 | `git.show(ref, path)` reads a file at a commit (D2 needs it). `init.defaultBranch` counts only when that branch exists. |

## Ripple
| Chapter | Change |
|---|---|
| 6.1 | C02, C04, C06, C07, C18, C20, C33, C36, C37, C39, C42 as above |
| 6.2 | none: the designs name the contracts, not the operations |
| 7 | cases for the new and changed lines (scaffold, then written); D17 |
| 8 | wave 2 items for the code |

## The person's verdict (9 Dec, gate 8 review)
Accepted, except where this list says otherwise. The changes go into [CR-11](CR-11.md).
- D2: reversed. SE reads the settings file as it is on disk, and reads it again when it changes. The layers are the defaults, then `se.toml`, then the chat command; the higher layer wins. `se config show` names the winning layer. The check of the logged hash for a hand edit is removed (lenient by default).
- D3: accepted. The local result stands, and the answer says that the push failed.
- D5: accepted. The engine adds the ID; the agent has no part in it. CR-11 K3 changes how the ID gets in.
- D10: accepted. A project with no process model of its own follows the process of the installed SE, and so changes with each upgrade. The person wants no old processes.
- D15: accepted, under the new names of CR-11 K1.
- D16: replaced. Uncommitted changes do not stop a push to dev. SE checks and pushes the committed state only. The answer names the files that stay uncommitted on the branch. A checkpoint or a setting on the default branch gives a warning, not a refusal.
