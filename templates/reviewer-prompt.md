---
# The prompt SE starts a cold reviewer session with (src/agents/se.md, Reviews).
# `work_tickets.py message write <name>` fills it, and the session gate refuses a create_session
# call whose prompt is no filled session-prompt template, or names another repository than the
# call's source_url (components/template's package doc, The session gate). Its schema is generated into
# scripts/interfaces/. components/template's package doc owns this note's format.
name: reviewer-prompt
version: 1.0.0
kind: interface
reader: fleet
says: "A cold reviewer session's prompt: its agent file, the pull request, the repository, SE's session, and an optional scope."
tags: ["prompt", "session", "reviewer", "project", "work"]
message: "Act as the reviewer agent defined in {se}/agents/reviewer.md.\nPull request: {pr}\nRepository: {repository}\nSE session: {report_to}\n{scope}\n{notes}"
applies:
  actions: ["session.create"]
  marker_pattern: "Act as the reviewer agent defined in .+/agents/reviewer\\.md\\."
rules:
  required: refuse
  choice: refuse
fields:
  - name: se
    kind: line
    required: true
    says: "The root of the SE checkout the agent file lives under, `<se>` in SE's texts; `work_tickets.py message write` fills it with its own SE's root where it is not given."
  - name: pr
    kind: line
    required: true
    says: "The URL of the pull request to review."
  - name: repository
    kind: line
    required: true
    says: "The repository the session starts with, `<owner>/<repository>`: the create_session call's source_url names the same one, so the session never starts without its checkout."
  - name: report_to
    kind: line
    required: true
    says: "SE's session, which the reviewer's end message goes to."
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
    pr: "https://example.com/pull/5"
    repository: "alice/project"
    report_to: session_0123
    scope: []
    notes: []
---
