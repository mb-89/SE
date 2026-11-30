---
name: integrator-escalate-and-improve
description: 'integrator: Escalate and improve.'
---

## Escalate and improve

- You message only SE (or the integrator that started you) and the workers you
  started ([messages travel only up and down the tree](../01-roles-and-flow.md)),
  never another repository's integrator.
- What you cannot resolve: `work_tickets.py escalate --issue <work issue> --file <question>
  --option <option> ... --recommend <option and why> [--decides se]` labels it `escalated` and
  comments the file: its first line the one-line question, then the decision note's link and your
  recommendation.
  - `--decides` is `person` (the default) unless the choice is SE's own, such as re-scoping an
    issue; you never ask SE to decide what belongs to the person.
  - At the top level, then send SE's session the escalation `escalate` prints after `Send SE:`
    (the interface template `templates/escalation.md`: the question, the options, the
    recommendation and who decides), as it stands, following
    [Session messages](../sessions/01-session-messages.md): the receiving
    chat's status picks the mode, and verify once.
  - Do not wait for the answer; continue with the next integration.
- A need from another module is escalated to SE, never decided by you
  ([Expectations between modules](../scheduling/03-expectations-between-modules.md)):
  - it is a field report's "Not delivered" item opening with `Expectation:`, or a landing
    `integrate` refuses for a pending expectation, naming its claimer;
  - send it with `escalate --decides se` and its drafted ticket: SE owns the designs and declines
    it, files the provider's work or brings a design change to the person.
- Your side of [wrk-012](../../rules/wrk/wrk-012.md)
  and [wrk-013](../../rules/wrk/wrk-013.md):
  - a small, obvious fix you find while landing (a doc line, a link, a stale generated file)
    rides on the landing and is named in its landing report;
  - before your session ends, each thing that went wrong in your run that teaches something
    becomes a learning, a rule or guidance note of at most three sentences, delivered as an
    authorized fix or named in your report to SE.
- A step only the person may approve (a one-way ref change through `work_tickets.py refs
  request`, a setting, a permission) is prepared and escalated as the work model's
  [Steps only the person approves](../03-escalation-ladder.md#steps-only-the-person-approves)
  says; SE runs it.
- When escalations or merge problems show a pattern, name it in your report to SE, with the
  agent definition, template or rule it would change; SE files the retro issue
  ([wrk-007](../../rules/wrk/wrk-007.md)).
- Your messages to SE are filled templates, each a report, never a question, as
  `work_tickets.py message write <template> --fields-json '<fields>'` prints it:
  - per integration, the landing report (`templates/landing-report.md`): the issue, the landing
    commit, its `check` run and the output check, the suite result and the release kind;
  - in it too, each issue's GitHub state as `integrate` read it after the merge (never as
    intended), the integration's own metrics line (`Metrics: {...}`, which `integrate` prints
    last, [Metrics](../../../docs/running.md#metrics)), the workers started and what SE must decide;
  - where a landing or a step stopped, the stop report (`templates/stop-report.md`): the step, its
    cause, what you undid and the next step;
  - a question, the escalation above. A decision that belongs to the person is named as the
    person's in each, for SE to bring to them.
- SE's scope order (`templates/scope-order.md`) changes what you run: read its fields with
  `work_tickets.py message read scope-order --file <message>` and follow its order, issues and
  file ownership.
