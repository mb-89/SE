# Cases of story 16 that wait

Three of the six cases run now. These three wait, because the program does not do what the line says.

## S16.u4.e2: the runner workflow, pinned to the version of the file

**Issue:** Story 16 says how the flow tool is set up and configured (#3019)

- **What:** The line says that `setup claude` writes the runner workflow, pinned to the version of the file. The flow tool writes the workflows with `setup --write`, and refuses the word `claude`. No version stands in them: each job takes `.flow/flow.html` of the default branch when it starts.
- **For whom:** The person who sets the tool up for a project.
- **How big:** The line of the story and one case, less than an hour. The code stays as it is.
- **Proposal:** The owner changes the line to "`setup --write` writes the workflows; each job runs the file of the default branch". A pin would need a change of the workflows at each new version. No open issue has this.

## S16.u6.e2: a setting of the flow tool, set by a command

**Issue:** Story 16 says how the flow tool is set up and configured (#3019)

- **What:** The line sets `references` with `config set`. The flow tool has no such command and no such setting. The check itself is there: the setting `trace` names a JSON file, and `check` then refuses an unknown id.
- **For whom:** The person who gives a project its settings.
- **How big:** The line of the story and one case, less than an hour. A command that writes settings is a small feature in mb-89/se-flow.
- **Proposal:** The owner changes the line: `trace: <file>` stands in `flow.yaml`, and a card that serves an unknown id is refused. The person writes the file by hand, as today. No open issue has this.

## S16.u7.e1: the agent adds the tool to the project

**Issue:** TF2 Tool files as modules: one wrapper (#2936)

- **What:** The person asks the agent to add the flow cockpit to the project. SE refuses the write of the agent to `se.yaml` (`settings.files`). The remedy names `/se:cfg set`, and that command knows no key for `components`. So only a person who edits `se.yaml` by hand can add a tool. The rest works: with the entry there, SE takes the tool and the hub runs it (S16.u7.e2).
- **For whom:** Each person who adds a tool file to an SE project.
- **How big:** About half a day: one command, its proof of a person, its tests, and the run of this case.
- **Proposal:** It belongs to #2936 (TF2), which is open. Its text says "You can ask the agent to write the lines", and that does not hold. A command such as `se tool add <file>` reads the version, works out the hash and writes the entry. The person confirms it, because the entry lets a program run.
