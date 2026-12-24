# The local door, and what others only read of it, stand apart

**What is different.**

- `se/internal/io/localdoor/terms`: `hook.json`, the port range, the headers of a hook, the waits, the notices, and the names of files between an editor and SE. Who writes the hooks or answers them imports this.
- `se/internal/io/localdoor/inprocess`: the connection of the hub to its own server. It has nothing to do with the door.
- `se/internal/io/statedir/place`: where the state and the runtime folder stand. `se/internal/io/harness/chats`: the name of a chat and of the folder of its transcripts.
- `ErrNoTranscript` stands beside the other errors of the ports.

**For whom.** For a developer only.

- **The harm that one package prevented:** none.
- **The one rule that would do:** a constant that two sides agree on stands in a package that does nothing.
- **What is lost:** four small folders more.

**Where the tests went:** `TestPortChoice`, `TestConfigPath`, `TestDecode` and `TestPathsAndURIs` are in `terms`, `TestRun` in `place`, the two of `inprocess` in `inprocess`, each as it was.

**How it comes back.** `git revert` of the commit.
