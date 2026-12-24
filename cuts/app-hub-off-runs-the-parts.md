# A process with the hub off starts the parts of the module host

**What is different.** With `SE_HUB_OFF=1` one process does the work of the hub. It started the settings, the process, the reads of Git and the answers with calls of its own.
Now it starts the same parts as the module host does. So `startSettings`, `startVCRead` and `startAnswers` stand in their parts, and `each` runs a part in each workspace.

**For whom.** A user would not notice it. The order of the starts is the same.

- **The harm it prevents:** the hub is off, for a benchmark or a hook of Git with no hub, and nobody answers.
- **The one rule:** a part gets the workspace from its host, whoever that is.
- **What is lost:** nothing.
- **A door that fails.** A port that does not open left its requests with no answer, and the caller is told so. It is the same now. What the gate refuses is kept by a host with findings; with the hub off nobody
  heard it, and nobody does now.
- **How it comes back:** `seHub` in `se/cmd/se/main.go` at 8fad1a13.
