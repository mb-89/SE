# What must change in #2835 (se retro starts the batch workflow)

Only on this branch. It follows the text of #2834 in `prelim/round/2834.md`: a chat reads the issues, and no run on GitHub does. The issue is in the backlog, and its text on GitHub is of 22 December.

A Go program cannot start the helpers of a chat. So little is left: at an overhaul, `se retro` names the command, and the session does the reading. It could join another issue.

**What stays, in new words**

- At an overhaul, and only then, `se retro` prints for the session: `node .flow/flow.html retro --overhaul --number <n>`. At a plain retro it prints nothing about it.
- The guidance of the retro tells the session to call the command again and again until the report is there, and then to show it to the person.
- `se retro` also names the command of the free count, `node .flow/flow.html retro`.
- A project without the flow tool gets one line: the issues were not read, for this project has no se-flow.

**What goes**

- The start of a run: `startBatch`, the type `ask`, the type `Batch`, the lines `Batch run:` and `Vault:` in the report, and the options `--start`, `--get` and `--since`.
- "Exactly three values leave the machine": nothing leaves it by this issue.
- The prices $0.70 and $1.40, the sign-in, and each warning about a start that failed.
- `.github/workflows/flow-retro.yml` in `where`, D3 and D5. With it the reason why a session has to build it.
- CH2 to CH6 of its Design speak of the run. Each needs a line that says so.
- The title: nothing starts a workflow any more.

**What it waits for:** #2834.
