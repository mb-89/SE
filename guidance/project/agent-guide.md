---
name: se-agent-guide
description: 'SE''s own repository at a glance: publishable, one owner per fact, no backwards compatibility, scripts ad hoc and components long-term. Read it before any change to SE.'
---

# Agent guide (se)

- This repository is common and open source; it must stay publishable
  ([pub-001](../rules/pub/pub-001.md)); its check is owned by
  [Public safety](public-safety.md).
- SPOT everywhere: one owner per fact; everything else links to it
  ([gen-002](../rules/gen/gen-002.md)).
- No backwards compatibility unless asked.
- Scripts are ad hoc, components are long-term
  ([gen-001](../rules/gen/gen-001.md)): an ad hoc solution
  stays untracked, a script in the scratch directory or an ad hoc Python component `se component add`
  scaffolds under `.se/components/`; what the whole system keeps is a tracked component under
  `components/`, with its declaration and tests ([docs/go-core.md](../../docs/go-core.md)).
  - Each tracked script under `<se>/scripts/` has its row and its fate in
    [docs/scripts-become-components.md](../../docs/scripts-become-components.md), which orders the
    ports; hygiene refuses one without a row.
