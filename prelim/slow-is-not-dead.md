# Slow is not dead

SE ends a part of its own only when the part does nothing any more. A sweep of the code found places where SE took slow for dead, ended the
part and began again from nothing. One rule cures most of them. All of this is provisional.

## The rule

Before the hub ends a part that is late, it asks the program of the part whether it still works in that project. It works when a program
runs for it there, such as Git, or when it read a file of the project in the last 30 s. Then the part gets 30 s more, again and again, for one hour
at most. SE says once that the part takes long (hub-084), and the line goes when the part answers. A part that does nothing is ended as before.

The sentinel has a fixed time, for a tool call waits for it. When Git is late, it judges the words of the call after 1.2 s. What only Git
can tell passes with "not checked", and the hook of Git judges it at the commit and at the push.

## The cases of the sweep

| Case | What happened | What cures it |
| --- | --- | --- |
| 1 | The host of the parts was ended while the checks read a long history. | the rule; the look of the checks runs beside its lock |
| 2, 8 | A part that dies after each start began again for ever. | the branch no-crash |
| 5 | Each part that waited 3 s started the same Git once more. | all wait for the one that runs |
| 9 | At the system's limit of file watches SE read everything at each ask, and said nothing. | a warning with the command that raises the limit |
| 10 | A new hub had 3 s for its first word. | it has the 10 s of any start |
| 28 | A read of Git counted as stuck after 40 s, and that Git may take 10 minutes. | the rule |
| 31 | `se next` waited for the whole reading of the history. | it answers from the last states after 5 s, and says so |
| 32 | An ID of one project waited for the branches of another one. | each project has a lock of its own |
| 33 | The sentinel was ended after 3 s, and one Git in it may take 20 s. | the fixed time above |
| 34 | A command of a tool lost the time that the one before it took. | its time begins at its turn |

## Measured

- A Git that waits 4 s, with the real programs. Before: a force push passed, and the sentinel was ended. Now: the force push is
  refused, and the sentinel is the same program all the time (`slowgit_real_test.go`).
- A `git log` of 45 s, on a clone with 1693 commits. Before: the host of the parts started 3 times in 200 s. Now: once.
- With a normal Git the host rests between two asks, and a check of one file takes 1.1 to 1.6 s.

## What stays slow

`se check` runs the slow `git log` by itself too, so its first answers still take as long as that Git.

## Provisional decisions, and what follows from a no

| Decision | If no |
| --- | --- |
| A part that works has one hour at most. | another number, `slowMost` in `hub/fault.go` |
| Each program that SE starts for a part counts as work, also one with no limit of its own. | a fetch from a slow network is ended after 30 s again |
| The sentinel gives up on Git after 1.2 s. | the hub ends it after 3 s, and the next call waits as long |
| A long text with a late Git is refused. | an agent could hide a call in one |
| A Git that hangs holds all who need the same answer until its own limit. | each starts one more after 3 s |
| An ask for all checks hears "ask again" while a look runs. | it waits for the look |
| `se next` answers after 5 s from the last states. | two numbers in `work/module.go` |
| A command of a tool waits 5 s behind one other command, and 30 s behind all. | two numbers in `toolfile/run.go` |
| An ID that was drawn and not used is not drawn again until SE starts anew. | a failed take gives its IDs back |
| SE keeps reading everything while the limit of file watches is reached. | an answer can be some seconds old, and has to say so |
| A step back to a very old build waits 10 s, once. | such a build has to be known by its file |
