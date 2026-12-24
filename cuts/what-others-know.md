# What other modules know of the hub

- **Different:** `internal/module/host` holds what a part knows of its process: `Host`, `Part`, `Turn`, `Caught`, `AtMost`. `internal/hub/known` holds
  what other modules know of the hub: the name of a workspace, the size of its log and the install record.
- **For whom:** a developer of a part imports the small package. No user or agent notices it.
- **Harm that the old shape prevented:** none. One package was simply there first.
- **The one rule:** a module imports the words that it uses, and not the program that serves them.
- **Lost:** nothing. `module.Host`, `module.Part`, `hub.Workspace` and `hub.Record` are still there, for a program that needs the whole package.
  `module.Turn`, `module.Caught` and `module.AtMost` are now `host.Turn`, `host.Caught` and `host.AtMost`.
- **Back:** take the commit back. It moves code and changes none.
- **A test changed with it:** `TestRouterHasNoElements` lets the hub import these two packages too. They are its own words and those of the module SDK.
