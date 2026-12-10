# Backlog
Ideas and open work for the next iteration. One line each, with a link to the notes. The board card e951 holds the older talk items.

## Bridges as remotes (10 Dec)
Notes: [ch8/bridges.md](ch8/bridges.md). Diagrams: [ch8/bridges.html](ch8/bridges.html). Prior art: [ch8/git-research.md](ch8/git-research.md).
- **First:** `html::`: push renders a document into a folder; pull brings the reviewers' comments back as files. Comments become findings.
- **Next:** `session::`: push a task branch to start a cloud worker; fetch its branch and report. GitHub carries the commits.
- obs's adapters (obs-html and others) as remotes, so SE and obs share one HTML bridge.
- `person::`: questions and decisions for the person go out as a branch; the answers come back as commits.
- `polarion::`, `jira::`: requirements, designs, tests and trace links as work items; approvals and comments come back.
- `word::`: a `.docx` through pandoc; comments and tracked changes come back as comment files and a branch of edits.
- `os-windows::`, `os-macos::`: push a commit to a test machine; the results come back as notes by tree.
- `release::`: one push publishes the release, the Vale package and the marketplace entry.
- `se::`: a project pulls SE's newest process and templates and merges them with its own changes.
- `judge::`: a judged test's output goes out; the verdict comes back as a note.
- `harness::`: Claude Code and Copilot session records come in through one bridge per harness (E9).

## Git as a tool (10 Dec)
Notes: [ch8/git-research.md](ch8/git-research.md), section "Proposal".
- A Git remote in memory (the faithful spike) as the fake for tests and outside services.
- Release source, installer lockfile and repair, worker claims, release records as tags and notes: one change request.
- Drop git-cliff; ship the prose rules as a Vale package.
- Measure a test-result cache keyed by tree before deciding.
- Spike: SE as a Claude Code plugin from a marketplace.

## Open work
- SE's code folders (12 plus 3 files) break the rule of 5 ([ch8/chapter8.md](ch8/chapter8.md)).
- Which repository decides the mode of a call ([ch8/review-cr9.md](ch8/review-cr9.md) finding 2; open point 5 of chapter 8).
