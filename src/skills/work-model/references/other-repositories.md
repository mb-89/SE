# Other repositories

Work for other repositories, and how SE stays neutral to where it lives. Part of the [work model](../SKILL.md).

## Outside issues

An outside issue reaches a repository from outside the fleet: from the person's other side or any
other source. It arrives unlabelled and nothing is asked of whoever files it; the fleet tells its
own issues apart instead, and SE labels it once it routes it ([Issues](../SKILL.md#issues)):

- Every issue the fleet files carries the hidden marker `<!-- se:fleet -->` in its body: the issue
  templates hold it, and `file` and `backlog file` add it. An issue labelled `field-report` (one of
  the old field-report issues) counts as marked.
- `se.toml` `[outside]` names each repository SE watches with its cut-off, the last issue number
  that existed before the marker (`"<host>/<owner>/<repo>" = <number>`); issues up to it are known,
  never outside issues.
- An outside issue is handled once its body or one of its comments carries `<!-- se:handled -->`,
  so the record lives on the issue itself.
- Routing one (`work_tickets.py route`) is one edit: its title becomes its name, given or
  derived from the first five words of its title, and it gets the work labels.
  - Its body, unchanged above, gets the handled marker and one section headed Routing: a
    `Routed from:` line with the original title, then the
    [work.md](../../../../.github/ISSUE_TEMPLATE/work.md) sections it lacks, one heading level down,
    with a Package kind naming `route --type` where they have none.
  - Every reader of the issue's sections reads these as its own; `field-report --check` enforces
    the numbered requirements there, named "Routing".
- `work_tickets.py intake --outside` lists the open, unmarked, unhandled issues above each
  cut-off, read in one query. What SE does with each is its
  [outside-issue routine](../../../agents/se.md#outside-issues).

## Neutral by construction

The owner: "Whatever we do, it needs to be neutral when we build it."

- No tracked file names where its repository is hosted: not its host, its owner or its path.
  Links to outside documentation are fine.
- Where a file needs its repository's location, it derives it from the checkout's origin when it
  runs or builds.
- A change is neutral when it is written, so no later pass has to neutralize it.
- A workflow is no exception, though the host reads its `uses:` lines literally: it calls what it
  needs as a local copy ([Neutral workflows](#neutral-workflows)).
- A checkout may have more than one remote, and changes move between them by one rule
  ([More than one remote](#more-than-one-remote)).

## More than one remote

The owner: "If we figure this out once, I feel like we can apply this everywhere, including Kern."

The rule holds for SE, obs and kern alike, and for every repository that uses SE as a module:

- **Where remotes live**: a checkout may have more than one remote. The remotes live only in that
  checkout's own git configuration (and a machine's `[mirrors]`, [Mirrors](project.md#mirrors)), never in a
  tracked file.
- **What no remote shows**: nothing about another remote is ever committed, tagged or filed: no
  name of its host, owner or repository, no tag named for it, no issue or comment text about it.
  Each remote sees one neutral tree, as if it were the only one.
- **How modules and plugins are named**: by a relative address (`../obs.git`), resolved against the
  checkout's origin, or by name (`<plugin>@<marketplace>`), never by a host's absolute address
  ([docs/modules.md "Modules"](../../../../docs/modules.md#modules)).
- **How a change lands**: every change lands through SE's landing step, `work_tickets.py
  integrate` ([docs/settings.md "Landing on main"](../../../../docs/settings.md#landing-on-main)), never a host's merge
  button, whose commit carries the host's account identity.
- **Which line a module follows**: every checkout follows one line of each module, the module's
  `main` (obs `main`); a pin is a commit on that line, and every remote's tree pins the same.

The checks that hold it:

| Part of the rule | Check |
|---|---|
| History held only by another remote is never pushed | `work_tickets.py push`, and every command that pushes through it, pushes only a local branch and refuses one carrying commits another remote holds but origin does not; a local tag proves nothing ([docs/settings.md "Project settings"](../../../../docs/settings.md#project-settings), `tests/test_push_guard.py`) |
| A work branch goes only to the remote the workflow intends | `work_tickets.py push`, and `deliver` through it, publishes a work branch only where origin's repository name is the one its work issue is for, by its `repo:` label, or where its checked field report declares an authorized fix without an issue ([docs/fleet.md "Work publication"](../../../../docs/fleet.md#work-publication), `tests/test_push_guard.py`) |
| Relative addresses resolve against the checkout's origin | `<se>/scripts/se_home.py` (`module_url`), through a clean sync too ([docs/modules.md "Modules"](../../../../docs/modules.md#modules), `tests/test_se_home.py`, `tests/test_se_modules.py`) |
| The private-term scan runs on every push to any remote | the pre-push hook (`.githooks/pre-push`) runs se's public check (`se public-check`) on every push whatever its remote; `integrate` runs the project check before each public mirror push ([Mirrors](project.md#mirrors)); CI's `check` on the host ([AGENTS.md "Public safety"](../../../../AGENTS.md#public-safety)) |
| No tracked line names the home | `se hygiene`'s check `neutral-home` (`<se>/components/checks`) ([AGENTS.md "Neutral home"](../../../../AGENTS.md#neutral-home)), and each source's local list for every other remote's names |
| No issue or comment text names another remote | a filing's template check (`<se>/scripts/work_tickets.py` `template_findings`) refuses each private term in the title and body, at the filing commands and the template gate ([docs/templating.md "Templates"](../../../../docs/templating.md#templates)) |
| Trees compare equal apart from lock files | `<se>/scripts/work_tickets.py parity` names every path two commits' trees differ in apart from `se.lock` and `uv.lock` at any depth ([docs/fleet.md "Source parity"](../../../../docs/fleet.md#source-parity), `tests/test_parity.py`) |
| Every change lands through SE's landing step | with `[integrate] landing = "fast-forward"`, the public check's identity gate refuses a commit the host made, so a merge-button commit turns `check` red ([AGENTS.md "Public safety"](../../../../AGENTS.md#public-safety)) |
| A generic commit identity on every remote | the commit gates of the hooks and of `check` ([pub-002](rules.md#pub-002-a-generic-commit-identity)) |

Not picked: separate repositories merged by hand, the fallback if a guard ever misses.

## Neutral workflows

A project calls the workflows SE ships as its own plain local copies, `uses: ./.github/...`,
which SE copies into it once ([Workflows](../../../../docs/running.md#workflows)); from then on
the project owns each copy and edits it like any other file, and no SE command regenerates or
checks it. No copy calls SE at run time, so no tracked line names SE's owner or ties the project
to SE's version.

The alternatives weighed:

- **Calls of SE's own files** (`uses: <owner>/SE/...@<tag>`), the form before: one host's owner in
  every project's tree, wrong on a second remote. Refused: it breaks the rule above.
- **A call built at run time**: the host reads `uses:` literally, so no expression or origin can
  name the repository, and a reusable workflow cannot be called from a checked-out path.
- **SE as a submodule**: a reusable workflow must live in the calling repository's own
  `.github/workflows`, so the submodule's cannot be called; its URL would name the owner too.
- **Generated copies regenerated at the project's SE pin**, the form until SE#1768: they tied the
  project to SE's version, and a project holds no SE pin (docs/method.md "The workflows").
- **Plain copies made once**, chosen: the project owns them; a later change to SE's file reaches it
  only as a change the project takes, like any outside fix.
