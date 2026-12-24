# The handover note is read as each front matter

`se next` reads the line `head:` of `.se/handover.md` with `state.FrontMatter`, as SE reads the other notes. Before, it had a reader of its own.

- **What is different:** a front matter with no closing `---` has no keys. So `se next` names the note, also when a checkpoint is newer than it. SE writes the note itself, always with the end.
  Quotes around the commit are read now, and a line `head:` that stands deeper in the note's YAML is not.
- **For whom:** a person who breaks the note by hand.
- **What is lost:** nothing else.
- **How it comes back:** bring back `noteHead` in `se/internal/work/module.go`.
