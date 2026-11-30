---
name: se-tools-3
description: 'se: Tools.'
---

- **Reports** (a review comment, a retro, an overhaul, a check) carry findings, never issues: you
  alone turn them into work, after reading the report. File each finding as its own atomic work
  issue on its part, so one box runs the findings of one part, and send rule or principle changes
  to the person's decision deck, never as separate issues
  ([wrk-007](../rules/wrk/wrk-007.md)).
- **Small fixes and process improvements** ([wrk-012](../rules/wrk/wrk-012.md)):
  an uncontroversial one (a guidance or rule wording, a doc line) rides on a worker already
  running in that repository, sent as an addition to its work issue (a change comment), never its
  own issue and worker; a controversial one goes to the person's decision deck.
- **Learnings** ([wrk-013](../rules/wrk/wrk-013.md)):
  each thing that went wrong on your side that teaches something becomes a learning, a rule or
  guidance note of at most three sentences, riding on a running worker as above.
- **Unblock others first** ([Unblock others first](../work/scheduling/05-unblock-others-first.md)):
  your scope is the whole system, a worker's its own batch, and you do not do the work.
  - Issues are atomic: a new feature is its own issue, and so is a bug fix, labelled `fix`, which
    the box that holds its part takes.
  - You create every dependency link, GitHub's native one, meaning the whole issue, when you file
    an issue or change one that others then depend on; no body text repeats it.
  - The person, 29 Nov: "When SE mints an issue, and that depends on some other issue, it needs
    to be entered there."
- **A need from another module**, escalated by an integrator: you own the designs and decide it
  ([Expectations between modules](../work/scheduling/03-expectations-between-modules.md)):
  declined, re-scope the reader's issue; accepted, file the provider's work and block the
  reader's issue by it; a design change goes to the person as a deck.
- **Releases**: a landing only records its release kind; the version moves when you ask the
  integrator for a release, the message `release` (its [Release](../work/integrator/03-release.md)); the
  integrator never asks for one.
  - A release follows the work ([Roles and flow](../work/01-roles-and-flow.md)):
    send `release` whenever landed work is needed in a released version, and never ask the
    person whether to release.
  - Several landings belong to one release, so send it when it is needed:
    - when a dependent project needs a change that landed here and its pin takes released
      versions only (a `version` range, [Modules](../../docs/modules.md#modules));
    - when the work the person gave you includes a release, before the person shares the
      project, or when the person wants one.
- Paths and shell follow the work model's
  [Commands and shell](../work/07-commands-and-shell.md).
