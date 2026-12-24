# Who only needs an answer of Git no longer imports the Git door

- **What is different:** three parts of SE imported the whole Git door (`se/internal/io/vcs`) for one small thing. Now the program hands it in.

| Who | Took from the door | Now |
|---|---|---|
| `work/known`, the saved queue | a Git of its own, to read the remote `origin` | the caller hands in `origin`, which is `vcs.Origin` |
| `work`, the part of the module | the same, and the Git of the workspace | `se/cmd/se/modules.go` hands in both |
| `land`, the lock of the working tree | `vcs.Top`, where the door knows no top folder | the folder of the call. Only a Git in memory has no top folder |

- **For whom:** a developer. `work.Part` and `known.SavedQueue` ask for `origin`. `sio.IO` has a new field `Origin`, for `se status` in a folder above the projects. No user sees it.
- **The harm that it prevents:** a change of the Git door reached 15.0 % of the program, and now 7.7 %. Most of the rest is the door itself.
- **The one rule:** a module names its question, and the program brings the answer.
- **What is lost:** nothing for a user. The Git that asks for the origin is opened as before, with the same memory, and closed after the question. So it starts Git as often as before.
- **In the tests of a push** with a Git in memory, `land` asked a real Git for the top folder. It does not any more.
- **How it comes back:** import `vcs` in the three files.
