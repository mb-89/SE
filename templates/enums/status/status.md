---
type: enum
name: status
description: "Where a tracked item stands."
---

# status

Where a tracked item stands.

Its values are the entry notes beside this one; a front matter field named `status` takes one of
them (scripts/enums.py).

```dataview
TABLE description AS "What it means"
FROM "templates/enums"
WHERE type = "enum-entry" AND enum = this.file.link
SORT file.name
```
