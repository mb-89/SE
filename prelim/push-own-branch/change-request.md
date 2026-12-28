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
- **One exception: the first push of a project.** The remote has no `main` yet, so nothing there can suffer. A new project starts on `main` without a remote, so its first push has to work. SE's own text for it says "then se push".
- `--into` takes only a branch that is there. A slip such as `--into mian` is refused and names `main`. It never takes the release branch: that is `se release`.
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

**One function decides**: `state.Target`. It takes the word on the command line, then the setting, then the default branch. An issue of the flow that names its own target gets its place there, before the setting. It is not built.

## The new words, beside the old

| Where | Old | New |
| --- | --- | --- |
| F26 | "SE shall keep the dev branch sound" | "SE shall keep the branch that work lands in sound. A push writes the branch that is checked out. Into the branch that work lands in it goes only when a person or an agent names that branch." |
| F26.a | "While an error or critical finding is open, SE refuses to push work to it, and names the count of each." | "While an error or critical finding is open, SE refuses to push work, to it or to a branch of its own, and names the count of each." |
| F26.e | "An agent pushes only through SE's push tool. SE refuses the agent's raw `git push` and names the tool." | The same, and: "The agent lands work only when the person asks for it." |
| Story 3 | "push it: the agent calls `se push` once" | The same, and a second line: "push it to main: the agent calls `se push --into main` once". Also "the shell has no `se push`" goes: it has. |
| DEC-U24 | "merge onto main, checks/verdict for the merged tree, push" | "check the merge with the branch that work lands in; push the own branch; push the merge only by name" |
| C18 (words of the code) | "merges the work branch into the default branch and pushes it" | the two pushes above |
| Guidance of the agent | "`se push` checks the committed work and pushes it to the remote." | "\"Push\" means this one. Only when the person names the branch or says that the work goes in, run `se push --into <branch>`." |

UC4, UC12 and story 2 stay true: work reaches the default branch only when its checks pass. DEC26 speaks of the flow and stays.

## What relied on the old way

- **The guard's rules** `git.push-dev`, `git.dev-branch` and `git.force-push`: their remedies name both pushes now.
- **The texts of `se release`** that said "se push, then se release" say `se push --into main` now.
- **`se state`** said nothing once a branch was pushed. It now says that the work is not in `main` yet.
- **The retro** asked for the default branch only. It asks for both now.
- **`git push` by hand:** the rule for replaced tools does not name it. `git.push-dev` refuses it for the default branch. A raw push of a work branch passes, as before.
- **Not changed:** the checkpoint of the new process part (`internal/vc/checkpoint.go`) still knows the default branch alone.

## Tests that held the old way

@@TESTS@@

## For the person to decide

1. **An open error stops the push of your own branch too.** That was the order: the same checks. So unfinished work with an error cannot be kept on the remote with `se push`. A plain `git push` of a work branch still does it, for a person and for an agent.
2. **The week's branch has to fit `main` at each push.** After a change in `main` that conflicts, `se push` asks for the merge at once. That is early news of a conflict, and it is also a stop.

Whether you want both to be only a warning for the own branch is your call. I propose to keep the stop: it is the same as in a project of the flow.
