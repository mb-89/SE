---
name: other-repositories-neutral-by-construction
description: 'other-repositories: Neutral by construction.'
---

## Neutral by construction

The owner: "Whatever we do, it needs to be neutral when we build it."

- No tracked file names where its repository is hosted: not its host, its owner or its path.
  Links to outside documentation are fine.
- Where a file needs its repository's location, it derives it from the checkout's origin when it
  runs or builds.
- A change is neutral when it is written, so no later pass has to neutralize it.
- A workflow is no exception, though the host reads its `uses:` lines literally: it calls what it
  needs as a local copy ([Neutral workflows](04-neutral-workflows.md)).
- A checkout may have more than one remote, and changes move between them by one rule
  ([More than one remote](03-more-than-one-remote.md)).
