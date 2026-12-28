# Change request: `se push` writes your own branch

Provisional, on `provisional/push-own-branch` from the package `33c1ed365`. The person has not said yes to these words. The texts named below stay as they are until then: requirement F26, story 3, use case UC4 and the records.

**What changes for a person.** `se push` pushes the branch you are on, and `main` stays as it is. When the work is to go into `main`, you say so: `se push --into main`.

**Why.** Before, `se push` on any branch merged the work into the default branch without a question. A project that worked on a branch of its own for a week would land in `main` by accident. The trial with se-flow showed exactly that.

## The two pushes

| | `se push` | `se push --into main` |
| --- | --- | --- |
| Writes on the remote | the branch that is checked out, as it is | `main`, with a merge commit |
| Checks before | errors, affected tests, handover, derived pages, a conflict with `main` | the same |
| Moves here | nothing | `main` |
| With an error open | refused, nothing moves | refused, nothing moves |
| With no remote | refused; it says how to add one | merges into `main` on this machine, and says so |

The answer always names the branch and the remote, such as `origin/week holds every commit of week`.

- **On `main` itself**, `se push` is refused with vc-011 once the remote has `main`. The refusal names both ways on: a branch of your own, or `se push --into main`.
- **`se push --into main` on `main`** has the same checks as any landing: tests, handover and derived pages too. Before, a push from `main` looked at the findings only.
- **One exception: the first push of a project.** The remote has no `main` yet, so nothing there can suffer. A new project starts on `main` without a remote, so its first push has to work. SE's own text for it says "then se push". As before, this one push checks the findings of every file, and runs no test.
- `--into` takes only a branch that is there. A slip such as `--into mian` is refused, and the answer gives the right command. It never takes the release branch: that is `se release`.
- In a project of se-flow nothing changes. `--into` is refused there.

## The setting `landing.branch`

A project may name another branch as the one that work lands in, in `se.yaml`: `landing.branch: iteration/2`. Empty means the default branch. A chat cannot change it.

| Who asks | With `landing.branch: iteration/2` |
| --- | --- |
| `se push` | writes your own branch, checked against `iteration/2` |
| `se push --into <branch>` | lands where you say; the name wins over the setting, so `--into main` still goes to `main` |
| `se push` on `iteration/2` itself | refused with vc-011, as on `main` |
| `se state` | "pushed to origin/feat, and not in iteration/2 yet: se push --into iteration/2 lands it there" |
| `se next` | says nothing of a push, before and after this change |
| What counts as new since the last push | what `iteration/2` does not have. For `--into main` it is what `main` does not have |
| The guard | keeps `iteration/2` as it keeps `main`; both move by hand only against the rule |
| A step that commits | is refused on `iteration/2` as on `main` |
| `se release` | takes the default branch, as before. What stands only in `iteration/2` is not in the release: land it in `main` first |
| The retro's list of left-over branches | a branch that `iteration/2` or `main` holds in full |

A name that no branch has stops the push. SE does not take the default branch in silence.

SE reads the setting from the files that are checked out. So write it, land it in `main`, and make `iteration/2` from there. A branch without the setting works as if there were none, and a push on `iteration/2` itself would then write it.

**One function decides**: `state.Target`. It takes the word on the command line, then the setting, then the default branch. An issue of the flow that names its own target gets its place there, before the setting. It is not built.

## The new words, beside the old

| Where | Old | New |
| --- | --- | --- |
| F26 | "SE shall keep the dev branch sound" | "SE shall keep the branch that work lands in sound. A push writes the branch that is checked out. Into the branch that work lands in it goes only when a person or an agent names that branch." |
| F26.a | "While an error or critical finding is open, SE refuses to push work to it, and names the count of each." | "While an error or critical finding is open, SE refuses to push work, to it or to a branch of its own, and names the count of each." |
| F26.e | "An agent pushes only through SE's push tool. SE refuses the agent's raw `git push` and names the tool." | The same, and: "A push means the branch that is checked out. To land work, the agent names the branch." An agent may land: what stops it is an error or a critical finding, never a warning. |
| Story 3 | "push it: the agent calls `se push` once" | The same, and a second line: "push it to main: the agent calls `se push --into main` once". Also "the shell has no `se push`" goes: it has. |
| DEC-U24 | "merge onto main, checks/verdict for the merged tree, push" | "check the merge with the branch that work lands in; push the own branch; push the merge only by name" |
| C18 (words of the code) | "merges the work branch into the default branch and pushes it" | the two pushes above |
| Guidance of the agent | "`se push` checks the committed work and pushes it to the remote." | ""Push" means this one. Only when the person names the branch or says that the work goes in, run `se push --into <branch>`." |

UC4, UC12 and story 2 stay true: work reaches the default branch only when its checks pass. DEC26 speaks of the flow and stays.

## What relied on the old way

- **The guard's rules** `git.push-dev`, `git.dev-branch` and `git.force-push`: their remedies name both pushes now.
- **The texts of `se release`** that said "se push, then se release" say `se push --into main` now.
- **`se state`** said nothing once a branch was pushed. It now says that the work is not in `main` yet.
- **The retro** asked for the default branch only. It asks for both now.
- **`git push` by hand:** the rule for replaced tools does not name it. `git.push-dev` refuses it for the default branch. A raw push of a work branch passes, as before.
- **The judgement** of a landing is still today's: `checks.Blocking` and the tests, called at one place (`gate` in `se/internal/land/dev.go`). The one function of the guard's worker goes there.
- **Not changed:** `se release` reads a `main` of this machine, and stops in a clone without one (stop 21 of the walk). The checkpoint of the new process part (`internal/vc/checkpoint.go`) still knows the default branch alone.

## Tests that held the old way

Each asked for a merge into `main` by a plain `se push`. They ask the same of the landing by name now, or the new thing.

- `se/internal/land`: all tests of a push in `dev_test.go`, `refuse_test.go`, `halfway_test.go` and `faults_test.go` call the landing by name. What they expect is as before; one remedy, in `TestPushWhileTheRemoteMoves`, now names the whole command.
- `se/internal/land/work_test.go`: `TestPushSaysWhatIsDoneAndLeft`, `TestPushSaysThatTheRemoteRefused`: the answer names the own branch.
- `se/internal/app`: `TestPushHasTwoDoors`, `TestPushWithoutTheFlow`, `TestMCPPushNamesTheChatSettings`.
- `se/internal/guard/calls_test.go`: `TestRawPushRefused`: the new remedy. `se/internal/state/config_test.go`: `TestSetProjectOnDefaultBranch`: the new words.
- `se/cmd/se/outside_real_test.go`: both pushes.
- Stored cases: C7.v, C7.vb, C18.e2, F26.vb, F26.vc, F26.vd, Q2.vc, Q9.v, S2.r3c, S2.r3d land by name. S3.u7.e3 (story 3, "push it") expects the own branch.

New: `se/internal/land/own_test.go` and `se/internal/state/landing_test.go`, and one test each in the guard and the retro. The Git of the tests now takes a tag before a branch of the same name, as Git does.

## For the person to decide

1. **An open error stops the push of your own branch too.** That was the order: the same checks. So unfinished work with an error cannot be kept on the remote with `se push`. A plain `git push` of a work branch still does it, for a person and for an agent.
2. **The week's branch has to fit `main` at each push.** After a change in `main` that conflicts, `se push` asks for the merge at once. That is early news of a conflict, and it is also a stop.

Whether you want both to be only a warning for the own branch is your call. I propose to keep the stop: it is the same as in a project of the flow.

## Test runs

`se test` by impact against `33c1ed365`, in runs of at most 385 tests, `claude` off the PATH:

- On `8ee48bd04`: chosen 1576, passed 1459, failed 55, not run 62. 53 of the 55 had one cause, a crash of a test with no files. The other two still asked for the old push.
- On `0bafc4eb5`, the last commit with code: what the repair touches, chosen 253, passed 249, failed 1, not run 3. The one is `TestNoStartHidesARule`, red only under load; alone it passes. Each of the 55 is green there.
- With `SE_REAL=1`: the doors, both pushes, the program outside a session and the landing: 31 of 31.
- `TestRealProgramStarts` is red with `SE_REAL=1`, and on the package `33c1ed365` in the same way: "the first edit of a Go file starts 3 programs; want 1 at most". It is not about the push.
- Not run: real modules and the real daemon, instruction counts (valgrind is missing), paid agent runs, time measurements. Not tried: an agent that reads the new guidance, a running hub, Windows, `se release` with the setting.

## Tried on a real Git

A throwaway project with a local bare remote, and a fresh clone. The own branch moved, and `main` did not, here or there. By name the work went into `main`. An error, a handover and a slip in the name moved nothing. A tag with the name of the branch took nothing past the checks. With `landing.branch: iteration/2` the work went there, and `main` stayed.

## The second reader

It found that the landing on `main` itself skipped most checks, and that a tag with the name of the branch could carry unchecked work. Both were in the old push too, and both are repaired. So are a branch that got stuck after its landing, and remedies that led in a circle.

Left: a project's very first push runs no test and looks for no handover, as before.

## Conflicts with the other branches (git merge-tree)

| Branch | Files | What to take |
| --- | --- | --- |
| `2524-on-package` | `checks/owner.go` | both; `settled` takes the settings of the run now |
| `2903-on-package` | `app/sentinel.go`, `guard/verdict.go` | both; the place of a call has one more field, `Landing` |
| `3030-on-package-2` | the same `sentinel.go` and `owner.go`, `land/release.go`, `guards/line/read.go`, `process/module.yaml` | both; its texts that say `se push` for a landing need `--into` |
| `provisional/all` | `app/sentinel.go`, `checks/owner.go`, `guard/verdict.go` | as above |

None with #2610, #2618, #2627, #2862, #2907, #2916, #2620, #2644, the settings and the merge test.

## Message for provisional/all

Provisional PUSH1

What the person sees: a push sends only the branch you are on; work goes into main only when you or your agent say main by name.

Provisional decisions:
- OP1: an open error also stops the push of your own branch; instead of a warning there; why: it is the same in a project of the flow, and you learn of it early; if no: your own branch goes to the server with its errors, and only main stays closed to them
- a push into main is asked for with the words "se push --into main"; instead of a question each time; why: a question stops an agent that works alone; if no: SE asks before each push into main
- a project can name another branch that its work goes into, for a time; instead of main always; why: a long piece of work can then stay out of main; if no: the setting goes, and work goes into main or stays on its branch
- the very first push of a new project still sends main; instead of a refusal; why: the server is empty then, and a new project begins on main; if no: you name main at the first push too
