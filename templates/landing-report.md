---
# The message an integrator sends SE once a work issue has landed (src/agents/integrator.md,
# Procedure): a report, never a request for a decision that belongs to the person. SE reads its
# fields with `work_tickets.py message read landing-report`, never its prose. Its schema is
# generated into scripts/interfaces/. components/template's package doc owns this note's format.
name: landing-report
version: 1.0.0
kind: interface
reader: fleet
says: "A landing's report to SE: the issue, the landing commit, the check, the suite, the release kind, the issue's state, the metrics line, what was started, and what is left for SE."
tags: ["message", "landing", "report"]
message: "landed #{issue}: {commit}\nCheck: {check}\nSuite: {suite}\nRelease kind: {kind}\nIssue: {state}\n{metrics}\nStarted: {started}\nNeeds: {needs}"
applies:
  actions: ["message.send"]
  marker_pattern: "landed #[0-9]+: [0-9a-f]+"
rules:
  required: refuse
  choice: refuse
fields:
  - name: issue
    kind: line
    required: true
    says: "The number of the work issue that landed, digits alone."
  - name: commit
    kind: line
    required: true
    says: "The landing commit on the integration branch, its full sha."
  - name: check
    kind: line
    required: true
    says: "The landing pull request's `check` run, its conclusion and its link, and the output check's verdict."
  - name: suite
    kind: line
    required: true
    says: "The complete suite's verdict line at the landing commit."
  - name: metrics
    kind: line
    required: true
    says: "The integration's own metrics line as `integrate` prints it last, `Metrics: {...}`."
  - name: kind
    kind: choice
    required: true
    says: "patch, minor or major: the release kind the landing's merge states."
    choices:
      - work_tickets:RELEASE_ORDER
  - name: state
    kind: line
    required: true
    says: "The work issue's state after the landing: closed, or open with why."
  - name: started
    kind: line
    required: true
    none_ok: true
    says: "The issues whose workers the integrator started after the landing, `#<n>` each, or None."
  - name: needs
    kind: line
    required: true
    none_ok: true
    says: "What the integrator needs from SE, with the issue or pull request it is on, or None; a decision that belongs to the person is named as the person's, for SE to bring to them."
example:
  fields:
    issue: "12"
    commit: 0123456789abcdef0123456789abcdef01234567
    check: "success, https://example.com/actions/runs/1; outputs current"
    suite: "suite: 1520 passed in 412 s (budget 600 s)"
    kind: minor
    state: closed
    metrics: "Metrics: {\"seconds\": 412, \"gh_calls\": 31}"
    started: "#13, #14"
    needs: None
---
