# The hooks of Git are read and written by the files door

- **What is different:** SE reads a hook through the memory of Git's own files, and writes it with `files.Replace`. Before, the Git door had a memory
  for hooks and a write of its own. Nobody notices it. On Windows a hook that is right is no longer written once more by each process.
- **The harm that it prevents:** a read of each hook at each act, and a Git that runs half a hook.
- **The one rule that does:** a file whose stamp is the same is not opened again, and a new one takes its place in one step.
- **What is lost:** a hook that SE wrote less than a moment ago can be read once more, for the memory does not trust a file that is new. A Git door with no memory reads the hooks
  each time; no program of SE has one that sets hooks more than once.
- **How it comes back:** revert `setHook` in `se/internal/io/vcs/hooks.go`.
