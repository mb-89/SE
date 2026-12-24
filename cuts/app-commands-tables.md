# The checks and the setup have a table of their commands

- **Different:** `checks.Commands` and `install.Commands` name the function of each command of their module. `app.go` takes these tables. It names by hand
  only the commands to which it hands something of another module: `bench`, `change`, `raid`, `pre-push`, `state`, `test`, and its own. A user does not notice it.
- **Why not each module:** a table of the others would need the values handed in, and be longer than the row it takes away.
- **Harm that it prevents:** a new command of the checks changes two modules.
- **The one rule:** a module names its commands itself where it needs nothing of another module for them.
- **Lost:** nothing. The gate of each command is as before: the doors that the manifest of its module names.
- **Back:** take the rows back into `commands()`.
