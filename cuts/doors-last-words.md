# One keeper of the last words of a program

**What is different.** Two types kept the end of an error stream: 4 KB for a module of the hub, 8 to 16 KB for a tool file. One type does it now, with 8 to 16 KB.

**For whom.** A module that crashes with a very long trace: the person reads its line "panic: ..." also where the trace after it is longer than 4 KB. Before, they read the last line of the trace
then. Every other text is the same.

- **The harm it prevents:** the output of a program that talks for ever fills the memory.
- **The one rule:** keep the last 16 KB.
- **What is lost:** 12 KB of memory for each module that runs.

**Also joined, with no difference that anybody can see:** the five places that take variables out of an environment (`without`), the two that run a program in the folder of the caller (`asCaller`), and
the two that read `hook.json` before a post (`doorOf`).

**The shorter insides of entry b** came in by hand: the fakes hold their lock in one place each, the door of the hooks is made before it serves and needs no lock, the writer of the minute is one loop, the
watchers of the systems share their folder and their walk, and the harness has one way to the file of a chat. Each gives the same answer. `statedir` follows links as `io/files` does, so a link to a folder that is
not there yet is followed too, and a state folder behind it in the repository is refused where it passed before.

**How it comes back.** `tail` in `programs/node.go` and `tailBuffer` in `programs/modules.go`.
