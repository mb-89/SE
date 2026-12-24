# The program hands the work what says that a push has the tree

- **What is different:** the work imported `state` for the type that knows whether a `se push` has a commit of its own checked out. Now `se/cmd/se/modules.go` builds it and hands it in. A second
  method, `HeardAny`, says that something changed and nobody knows which file. Before, the caller named the path of the push record for that. The check of the owners calls it too.
- **For whom:** a developer. `work.Part` and `work.New` ask for it. A process that lives as long as one command hands in `work.NoMerges`, and waits for no push, as before.
- **The harm that it prevents:** the work imported all settings and checkpoints for four names. This link was a part of the circle of 16 modules.
- **The one rule:** a module names its question, and the program brings the answer.
- **What is lost:** nothing.
- **How it comes back:** import `state` in `part.go`.
