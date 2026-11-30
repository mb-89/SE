---
# The prompt an integrator or SE starts a worker session with (src/agents/integrator.md,
# its start of a worker; the work model, Without gh).
# `work_tickets.py message write <name>` fills it, and the session gate refuses a create_session
# call whose prompt is no filled session-prompt template, or names another repository than the
# call's source_url (components/template's package doc, The session gate). Its schema is generated into
# scripts/interfaces/. components/template's package doc owns this note's format.
name: worker-prompt
version: 1.2.0
kind: interface
reader: fleet
says: "A worker session's prompt: its agent file, the work issue, the repository, its worktree or branch, the integrator session to notify, the person's request to push the work branch and open the pull request, a box's branch and poll, and an optional scope."
tags: ["prompt", "session", "worker", "project", "work", "delivery", "sessions", "scheduling", "worktrees", "other-repositories", "provides", "without-gh", "copilot"]
message: "Act as the worker agent defined in {se}/agents/worker.md (read it first, plus the project's AGENTS.md).\nWork issue: {issue}\nRepository: {repository}\n{place}\nIntegrator session to notify at delivery: {report_to}\nThe person asks this session to push its work branch and open its pull request, whose description is its field report, as the work model's delivery says.\n{box}\n{scope}\n{notes}"
applies:
  actions: ["session.create"]
  marker_pattern: "Act as the worker agent defined in .+/agents/worker\\.md \\(read it first, plus the project's AGENTS\\.md\\)\\."
rules:
  required: refuse
  choice: refuse
fields:
  - name: se
    kind: line
    required: true
    says: "The root of the SE checkout the agent file lives under, `<se>` in SE's texts; `work_tickets.py message write` fills it where it is not given: with a cloud session's, `~/.claude/skills/se`, where `place` is `branch`, else with its own SE's root."
  - name: issue
    kind: line
    required: true
    says: "The work issue's URL, or the explicit authorized-fix request that stands in for it."
  - name: repository
    kind: line
    required: true
    says: "The repository the session starts with, `<owner>/<repository>`: the create_session call's source_url names the same one, so the session never starts without its checkout."
  - name: place
    kind: case
    required: true
    cases:
      worktree: "Worktree: {checkout}"
      branch: "Branch: {checkout}"
    says: "worktree where the session works in a worktree its starter made (`work_tickets.py start`), branch where it is the session's outcome branch (the work model's Without gh)."
  - name: checkout
    kind: line
    required: true
    says: "The worktree's absolute path, or the branch's name: the work issue's title."
  - name: report_to
    kind: line
    required: true
    says: "The integrator session the worker sends its one delivery notice to."
  - name: box
    kind: rows
    row: "Box: {branch}, this session's one branch, which names its box: work the work issue, then each Scope issue, in that order, each delivered before the next; then run `se queue pull --box` with this branch and work each issue it claims the same way, until it says the box is done."
    says: "Optional: one row, the box's branch, where `se box start` started this session on a batch of issues (the work model's \"Atomic issues, batched boxes\")."
  - name: scope
    kind: rows
    row: "Scope: {item}"
    says: "Optional: one row per issue, pull request or path the session's scope holds beyond what the lines above name, such as each further issue of a box's batch, in its order."
  - name: notes
    kind: rows
    row: "Note: {note}"
    says: "Optional: one row per line the starter adds for this session alone, such as the person's words for it with their date; the agent file and the work model own every rule, so a note repeats none."
example:
  fields:
    se: "~/.claude/skills/se"
    issue: "https://example.com/issues/12"
    repository: "alice/project"
    place: branch
    checkout: templates-interfaces
    report_to: session_0123
    box:
      - branch: templates-interfaces
    scope:
      - item: "https://example.com/issues/13"
    notes: []
---
