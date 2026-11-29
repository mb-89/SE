---
type: enum
name: kind
description: "What a template is, which decides how the engine reads it."
---

# kind

What a template is, which decides how the engine reads it.

Its values are the entry notes beside this one; a front matter field named `kind` takes one of
them (scripts/enums.py).

```dataview
TABLE description AS "What it means"
FROM "templates/enums"
WHERE type = "enum-entry" AND enum = this.file.link
SORT file.name
```
