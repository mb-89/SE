---
# A researcher's one output, a document built and published as a deck, as the retro's is: the
# question, the sources read, the findings, the recommendation as a decision note with its `pugh`
# fence (templates/decision.md), and the work issue drafted where one follows. Learning (the
# research of 27 to 29 Nov): each report was right in substance, and none followed SE's document
# or decision shapes. `se render research-report build` (components/render/report) fills it, lays it
# out as an obs vault and builds it as a deck. components/template's package doc owns this note's format.
name: research-report
version: 1.0.0
kind: document
reader: owner
says: "A research report: the question, the sources read, the findings, the recommendation as a decision note, and the drafted work issue where one follows."
tags: ["research", "deck", "decision"]
applies:
  actions: ["deck.build"]
  marker: <!-- se:research-report -->
  order: 25
rules:
  required: refuse
fields:
  - name: title
    kind: line
    label: Title
    required: true
    says: "The report's title: the question's topic in a few words."
  - name: question
    kind: text
    required: true
    exact_heading: true
  - name: sources
    kind: list
    required: true
    exact_heading: true
  - name: findings
    kind: text
    required: true
    exact_heading: true
  - name: recommendation
    kind: text
    required: true
    exact_heading: true
  - name: work_issue
    kind: text
    required: true
    none_ok: true
    exact_heading: true
example:
  fields:
    title: "Hand-offs between agent sessions"
    question: "How do other fleets hand work between agent sessions?"
    sources:
      - "https://example.com/handoffs: one queue per role, each item a typed record"
      - "docs/fleet.md: SE's sessions send free text today"
    findings: "Every fleet read passes typed records, never free text; the reader parses fields."
    recommendation: "### Current situation\n\nSessions send free text.\n\n### The problem\n\nNo tool reads it.\n\n### What others do\n\nQueues pass typed records.\n\n```pugh\ncriteria:\n  - {key: read, label: A tool reads it, weight: 1, better: higher, kind: judged}\ndatum: {prefer: [free]}\ncandidates:\n  - {key: typed, label: Typed messages, what: One template per message., marks: {read: {mark: 1, because: a tool parses each field}}, wins: Read by tools., losses: Templates to keep., success: SE reads a landing by its fields.}\n  - {key: free, label: Free text, what: As today., marks: {read: 0}, wins: No work., losses: Read by hand., success: Nothing to check.}\n```"
    work_issue: None
---

## Question

<!-- question: The one question the session's prompt names, as asked, and what an answer must settle. -->

## Sources

<!-- sources: One item per source read: its link or repository path, and what it gave; a source read and found empty is listed too. -->

## Findings

<!-- findings: What the sources show, each finding with the sources it stands on; facts only, the judgment goes in the recommendation. -->

## Recommendation

<!-- recommendation: The recommendation as a note of the decision template (templates/decision.md), its headings one level down: `### Current situation`, `### The problem`, `### What others do`, then the options as obs's `pugh` fence, keeping what we have among them; scripts/research_report.py refuses any other shape. -->

## Work issue

<!-- work_issue: The work issue drafted where the recommendation calls for work: its title and its body as templates/work.md lays it out, for SE to file; None where none follows. -->
