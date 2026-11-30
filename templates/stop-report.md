---
# The message an integrator sends SE where a landing or a step stopped (src/agents/integrator.md,
# Escalate and improve): a report of what stopped, what was undone and the next step, never a
# request for a decision that belongs to the person. SE reads its fields with `work_tickets.py
# message read stop-report`. Its schema is generated into scripts/interfaces/.
# components/template's package doc owns this note's format.
name: stop-report
version: 1.0.0
kind: interface
reader: fleet
says: "A stop's report to SE: the issue, the step that stopped, the cause, what was undone, the next step and what is needed."
tags: ["message", "stop", "report"]
message: "stopped #{issue} at {step}: {cause}\nUndone: {undone}\nNext: {next}\nNeeds: {needs}"
applies:
  actions: ["message.send"]
  marker_pattern: "stopped #[0-9]+ at .+: .+"
rules:
  required: refuse
fields:
  - name: issue
    kind: line
    required: true
    says: "The number of the work issue whose step stopped, digits alone."
  - name: step
    kind: line
    required: true
    says: "The step that stopped, as its command names it, such as `integrate` or the suite."
  - name: cause
    kind: line
    required: true
    says: "Why it stopped, in one line: the refusal or the failure as the step stated it."
  - name: undone
    kind: line
    required: true
    none_ok: true
    says: "What the integrator undid so nothing is left half done, or None."
  - name: next
    kind: line
    required: true
    says: "The next step and who takes it: the integrator itself, the worker on its pull request, or SE."
  - name: needs
    kind: line
    required: true
    none_ok: true
    says: "What the integrator needs from SE, with the issue or pull request it is on, or None; a decision that belongs to the person is named as the person's, for SE to bring to them."
example:
  fields:
    issue: "12"
    step: integrate
    cause: "the suite failed: tests/test_x.py::test_y"
    undone: "the merge commit, reset before the push"
    next: "the worker fixes the test on its pull request"
    needs: None
---
