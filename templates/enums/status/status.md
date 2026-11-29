---
type: enum
name: status
description: "Where a tracked item stands."
---

# status

Where a tracked item stands.

Its values are the entry notes beside this one; a front matter field named `status` takes one of
them (scripts/enums.py).

```base
filters:
  and:
    - 'type == "enum-entry"'
    - file.hasLink(this.file)
views:
  - type: table
    name: Entries
    order:
      - file.name
      - description
```
