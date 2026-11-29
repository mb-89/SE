---
name: se-neutral-home
description: 'No tracked file of SE names where SE lives; how SE derives its own location. Read it before you write a host, an owner or a repository into SE.'
---

# Neutral home


- No tracked file names where SE lives: no host, owner or repository of SE. The same tree may live
  on more than one Git host, and only a machine that holds both remotes knows that; how changes
  move between them is the work model's
  [More than one remote](../../src/skills/work-model/references/other-repositories.md#more-than-one-remote).
- Where SE needs its own location, it derives it from the checkout's origin through
  `<se>/scripts/se_home.py`, one helper for every Python reader: the home, the tracker, the docs URL and
  module URLs relative to origin (`../obs.git`). Docs write `<owner>/<repository>`, explained once.
  - Go asks kern's `kern/home`, which answers the same; both suites read one table, kern's
    `home/testdata/origins.json`, from kern's clone at its pin (`.se/modules/kern`).
  - Go module paths name no host (`kern`, `se/components`), and a `release.toml` names its
    download as a path under the home (`releases/download/<tag>`).
- `uv run python <se>/scripts/hygiene.py` enforces it (its check `neutral-home`, tested in
  `tests/test_repository.py`): a tracked line that names origin's owner fails, naming file and
  line; its `HOME_ALLOWED` is empty.
