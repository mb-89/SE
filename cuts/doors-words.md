# Words stand apart from the doors that change

**What is different.** Six small packages took the words and pure functions that other modules read from a door. The tests of the old names name the new places.

| New package | From | What | Who needed the whole door for it |
|---|---|---|---|
| `io/localdoor/talk` | `io/localdoor` | `hook.json`, the ports, the headers of a hook, the waits, the URIs of files | install, plugin, language server, harness |
| `io/localdoor/inprocess` | `io/localdoor` | a connection to a server in the same program | hub |
| `io/harness/chatwords` | `io/harness` | the variables of a chat, the folder of the transcripts, "no session log" | app, state, learn |
| `io/statedir/where` | `io/statedir` | the state folder of a workspace, the name of the file of open notes | items, install |
| `io/files/owns` | `io/files` | who owns a path, what a write may touch, the hash of a tree, a folder as a file system | sedoc, items, install, status bar, hub |
| `io/files/fake` | `io/files` | the files as a map: `files.Fake` and `files.NewFake` still name it | hub |
| `io/programs/quote` | `io` | a word as a shell reads it: `quote.Word`, before `sio.Quote` | checks, sentinel, state |

`port/remember.go` has `Patient`, `Hurried`, `Opened`, `Share` and `Learn`. They ask the door whether it remembers. Before they looked whether it is a `files.Real`. Only `files.Real` can do it, so the
answer is the same for each door.

**For whom.** For a developer only.

- **The harm it prevents:** a change of the socket of the hooks reaches 43 % of SE, for one constant.
- **The one rule:** a constant or a pure function that another module reads does not stand beside a socket.
- **What is lost:** nothing that somebody can do. A developer finds a word in a second place.

**The memory of the files.** `module.Host` held `*files.Memory`, so each part of SE imported the disk. It holds a small interface now, `module.Memory`, and a part hands it back: `files.Of(h.Memory)`. `Of` gives
the memory and no door: who opens the disk still names its folder and its rules itself. `Host.IsProject` asks the memory. A host with no memory panics there, in place of a silent second way to the disk.

**Tests inside `io/files` that moved or changed**

| Test | Now |
|---|---|
| `TestDrivePathIsAbsolute`, `TestWhereMostSpecificArea` | in `io/files/owns`, with the rules that they check. Only `abs` became `Abs` |
| `TestATempFileIsKnownByItsName`, `TestRealFolderReadsTheFolder` | the same file; they name `owns.IsTemp` and `owns.Folder` |
| `in_test.go` | the field `real` of the rules is `Resolve`, for the disk and the fake set it from their packages |
| `memory_test.go` | `Share`, `Learn`, `Opened`, `Patient` and `Hurried` are those of `io/port` |

`TestNoModuleNamesAnother` lets `owns.go` say "install" in place of `files.go`: the same constant, `Installer`, in its new file. Tests of the local door that check `hook.json` alone moved to `talk`.

**How it comes back.** Each package goes back into its door by its own move of a file.
