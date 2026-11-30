---
# The prompt SE starts a project's integrator session with (src/agents/se.md, Sessions; the
# catch-up skill).
# `work_tickets.py message write <name>` fills it, and the session gate refuses a create_session
# call whose prompt is no filled session-prompt template, or names another repository than the
# call's source_url (components/template's package doc, The session gate). Its schema is generated into
# scripts/interfaces/. components/template's package doc owns this note's format.
name: integrator-prompt
version: 1.0.0
kind: interface
reader: fleet
says: "An integrator session's prompt: its agent file, the repository, the main checkout it owns, SE's session for escalations, and an optional scope."
tags: ["prompt", "session", "integrator", "project", "work", "delivery", "sessions", "scheduling", "worktrees", "other-repositories", "provides", "without-gh", "copilot"]
message: "Act as the integrator agent defined in {se}/agents/integrator.md (read it first, plus the project's AGENTS.md).\nRepository: {repository}\nMain checkout: {checkout}\nSE session for escalations: {report_to}\n{scope}\n{notes}"
applies:
  actions: ["session.create"]
  marker_pattern: "Act as the integrator agent defined in .+/agents/integrator\\.md \\(read it first, plus the project's AGENTS\\.md\\)\\."
rules:
  required: refuse
  choice: refuse
fields:
  - name: se
    kind: line
    required: true
    says: "The root of the SE checkout the agent file lives under, `<se>` in SE's texts; `work_tickets.py message write` fills it with its own SE's root where it is not given."
  - name: repository
    kind: line
    required: true
    says: "The repository the session starts with, `<owner>/<repository>`: the create_session call's source_url names the same one, so the session never starts without its checkout."
  - name: checkout
    kind: line
    required: true
    says: "The main checkout the integrator owns, its absolute path."
  - name: report_to
    kind: line
    required: true
    says: "SE's session, which the integrator's reports and escalations go to."
  - name: scope
    kind: rows
    row: "Scope: {item}"
    says: "Optional: one row per issue, pull request or path the session's scope holds beyond what the lines above name, such as an issue grouped with the work issue."
  - name: notes
    kind: rows
    row: "Note: {note}"
    says: "Optional: one row per line the starter adds for this session alone, such as the person's words for it with their date; the agent file and the work model own every rule, so a note repeats none."
example:
  fields:
    se: "~/.claude/skills/se"
    repository: "alice/project"
    checkout: "~/project"
    report_to: session_0123
    scope: []
    notes: []
---
