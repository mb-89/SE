# What SE costs on a slow laptop

**SE no longer leaves an edit or a commit unchecked there, and `se test` takes half the time. `se push` takes twice the time**, for it now
asks Go for the tests each time. A kept answer had let a push out with a failing test.

## Before and after

The times are in seconds. No laptop was measured: both columns are simulated on a Linux machine, on a small Go project.
Each start of a program takes 0.3 s longer. Each file that a program opens takes 0.01 s longer (slow) or 0.003 s longer (less slow).
Without that, each act takes less than 0.4 s here.

| Act | Slow: before | Slow: after | Less slow: before | Less slow: after |
|---|---|---|---|---|
| Session start on a new machine | 5.6 | 6.0 | 4.4 | 5.0 |
| Session start, no SE runs | 5.6 | 3.1 | 4.8 | 1.9 |
| Edit of a text | 0.2 | 0.2 | under 0.1 | under 0.1 |
| First edit of Go | 11.8, not checked | 1.1 | 11.8, not checked | 1.1 |
| Second edit of Go | 3.0 | 1.1 | 0.7 | 0.7 |
| Edit of Go after a session start | 9.6 | 1.1 | 2.3 | 1.1 |
| `se status` | 0.3 | 0.3 | 0.1 to 0.4 | 0.1 |
| `se next` | 1.4 to 4.0 | 3.3 to 4.1 | 1.3 to 3.0 | 1.3 to 1.8 |
| `se check` of a file | 1.0 to 1.1 | 0.5 to 1.1 | 0.6 | 0.2 to 0.6 |
| `se check --all` | 3.8 to 4.0 | 3.9 to 4.0 | 1.7 | 1.7 to 1.8 |
| `se test` after an edit | 57 | 24 to 27 | 22 | 11 to 12 |
| Second Git commit | 5.3, not checked | 4.2, checked | 2.6 | 1.8 |
| `se push` | 23 to 25 | 55 to 57 | 11 to 12 | 22 to 23 |

- After an edit of Go the hook does not wait longer than about 1 s. The full result can come later, up to 15 s after the first edit.
- The first commit is not in the table: it took 2.6 to 11.8 s in all runs, by how many files Git itself read again.
- Each column is one run. Two states of this work before the last ran twice each: the times of `se test` and `se push` differed by less than 1 s.
- The table is from before the last repairs. After them, `se test` took 25 to 29 s and `se push` 58 to 60 s on another, slower machine. That
  machine gave 28 to 31 s and 59 to 60 s for the state before the single look at the tree. So `se test` wins about 3 s, and `se push` about 1 s.
- In SE's own repository the first `se status` after a start of SE takes 1.7 s, and took 2.6 s. That is not simulated.

## Open points

- `se push` is slow on purpose. To make it fast again, the kept answer of Go must be proved right for each case, or the owner takes the risk.
- `se push` takes the findings of the changed files from the hub, which rests on the watcher of the files. That one misses an edit through a
  hard link outside the project, and then a red file goes out. The push could read these files itself, for they are few.
- A release reads each file itself. Yet it still asks the hub which IDs the project has, and for the trace. Where the watcher missed that an item
  went, a release does not find what names it.
- In a push the checks and the tests each look at the tree with Git, for they are two processes. One look there takes 0.7 to 2.9 s.
- No measurement on a real laptop with a virus scanner exists. It would show whether the simulated times are right.
- Nobody tested whether SE takes a commit that a person types in the chat as one of the agent.
- Where a project has a push hook of its own, SE does not look at a push by hand. `se push` does.
- The provisional decisions stand in the messages of the commits, each with what changes if the owner says no.
