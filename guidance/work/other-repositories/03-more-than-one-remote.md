---
name: other-repositories-more-than-one-remote
description: 'other-repositories: More than one remote.'
---

## More than one remote

The owner: "If we figure this out once, I feel like we can apply this everywhere, including Kern."

The rule holds for SE, obs and kern alike, and for every repository that uses SE as a module:

- **Where remotes live**: a checkout may have more than one remote. The remotes live only in that
  checkout's own git configuration (and a machine's `[mirrors]`, [Mirrors](../provides/01-what-the-project-provides.md#mirrors)), never in a
  tracked file.
- **What no remote shows**: nothing about another remote is ever committed, tagged or filed: no
  name of its host, owner or repository, no tag named for it, no issue or comment text about it.
  Each remote sees one neutral tree, as if it were the only one.
- **How modules and plugins are named**: by a relative address (`../obs.git`), resolved against the
  checkout's origin, or by name (`<plugin>@<marketplace>`), never by a host's absolute address
  ([docs/modules.md "Modules"](../../../docs/modules.md#modules)).
- **How a change lands**: every change lands through SE's landing step, `work_tickets.py
  integrate` ([docs/settings.md "Landing on main"](../../../docs/settings.md#landing-on-main)), never a host's merge
  button, whose commit carries the host's account identity.
- **Which line a module follows**: every checkout follows one line of each module, the module's
  `main` (obs `main`); a pin is a commit on that line, and every remote's tree pins the same.

The checks that hold it:

| Part of the rule | Check |
|---|---|
| History held only by another remote is never pushed | `work_tickets.py push`, and every command that pushes through it, pushes only a local branch and refuses one carrying commits another remote holds but origin does not; a local tag proves nothing ([docs/settings.md "Project settings"](../../../docs/settings.md#project-settings), `tests/test_push_guard.py`) |
| A work branch goes only to the remote the workflow intends | `work_tickets.py push`, and `deliver` through it, publishes a work branch only where origin's repository name is the one its work issue is for, by its `repo:` label, or where its checked field report declares an authorized fix without an issue ([docs/fleet.md "Work publication"](../../../docs/fleet.md#work-publication), `tests/test_push_guard.py`) |
| Relative addresses resolve against the checkout's origin | `<se>/scripts/se_home.py` (`module_url`), through a clean sync too ([docs/modules.md "Modules"](../../../docs/modules.md#modules), `tests/test_se_home.py`, `tests/test_se_modules.py`) |
| The private-term scan runs on every push to any remote | the pre-push hook (`.githooks/pre-push`) runs se's public check (`se public-check`) on every push whatever its remote; `integrate` runs the project check before each public mirror push ([Mirrors](../provides/01-what-the-project-provides.md#mirrors)); CI's `check` on the host ([guidance/project/public-safety.md](../../project/public-safety.md)) |
| No tracked line names the home | `se hygiene`'s check `neutral-home` (`<se>/components/checks`) ([guidance/project/neutral-home.md](../../project/neutral-home.md)), and each source's local list for every other remote's names |
| No issue or comment text names another remote | a filing's template check (`<se>/scripts/work_tickets.py` `template_findings`) refuses each private term in the title and body, at the filing commands and the template gate ([docs/templating.md "Templates"](../../../docs/templating.md#templates)) |
| Trees compare equal apart from lock files | `<se>/scripts/work_tickets.py parity` names every path two commits' trees differ in apart from `se.lock` and `uv.lock` at any depth ([docs/fleet.md "Source parity"](../../../docs/fleet.md#source-parity), `tests/test_parity.py`) |
| Every change lands through SE's landing step | with `[integrate] landing = "fast-forward"`, the public check's identity gate refuses a commit the host made, so a merge-button commit turns `check` red ([guidance/project/public-safety.md](../../project/public-safety.md)) |
| A generic commit identity on every remote | the commit gates of the hooks and of `check` ([pub-002](../../rules/pub/pub-002.md)) |

Not picked: separate repositories merged by hand, the fallback if a guard ever misses.
