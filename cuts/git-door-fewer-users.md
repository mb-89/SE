# The door of Git has fewer users

A change of `se/internal/io/vcs` reaches 7 % of SE, before 15 %. `land`, `work`, `work/known`, the part of `agent` and with them `app` no longer hang on it, and the hub does not either.

- **The harm that the imports prevented:** none. Each module took the whole door for one small thing.
- **The one rule:** who builds the program opens Git, and a module gets it handed in.
- **What is different:** `sio.IO` has one more function, `Origin`: owner/name of the GitHub origin of the repository in a folder. The queue of se-flow (`known.SavedQueue`) asks it, and no longer opens
  Git itself. `work.Part` gets the function that opens its Git from `se/cmd/se/modules.go`, with the same Git as before: no local paths.
- **The part of `agent`** gets two functions more from the command line, beside those that it has (`agentpart.Commands`): `Git` opens the Git of a repository, and `Top` says which repository a folder is of.
- **`module/world` gives the files of a workspace, and `module/world/mygit` its Git.** They were one package, so who asked for a file hung on Git. `world.IO` gets the function that opens the Git.
- **`land` asks the Git that it has for the top folder.** For a Git without that answer it took a new look with a real git. Only the double in a test is such a one, and a test started a real git by it.
  Now the folder of the call counts there. `vcs.Top` had no other user and went: it was `vcs.At(dir).Dir`.
- **`gitwords` gives less:** the first line of an error, the two errors with their question, and the shared folder of Git. `From` stands in `Common`, its one user, and `Lines` in the door, which reads
  Git's answers with it. The count of the reach took old changes of `port.Lines` and `port.From`
  for these two. On contest-next 18e20dfc the group goes from 22.0 % to 5.7 %; with the two names alone taken away it would say 11.4 %. So the gain that a developer has is the one from 11.4 % to 5.7 %.
- **The program of the hub holds no Git.** It took two things from the door: the names of the variables that bind Git to a repository (`Bound`, now in `gitwords`), and the removal of old folders in the
  temp folder (`Sweep`). Each module host does that now when it starts, beside `Tidy`: the one of all parts, and the one of each part that runs apart. So it runs at each start of the hub, once
  for each host, and again when a host starts anew. It takes only folders older than an hour.
- **The rule that no module opens a door past the gate** (`se/tests/modules/doors_test.go`) looks at `mygit.Real` and `mygit.Of` in place of `world.Git`. `se/cmd/se/modules.go` is on its list of reasons: it opens the Git of the work, and the
  part of the work puts it behind the gate, as before.
- **What that rule cannot see:** where a function that was handed in is called under another name. So it knows by name the two that the program hands to the agent's part (`c.Git`, `c.Top`), counts a door that is handed on
  as opened, and lets `cmd/se/modules.go` open `vcs.Real`, `vcs.In` and `mygit.Of` alone.
- **`Origin` stands behind the gate** as a read of Git, like `Repository`.
- **For whom:** a developer. A user would not notice it.
- **What is lost:** a program that builds `sio.IO` and gives no `Origin` does not know the queue of se-flow. Both programs give it.
- **How it comes back:** `known.SavedQueue` opens a `vcs.Real` itself, and `work.Part` too.
