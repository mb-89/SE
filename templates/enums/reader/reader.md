---
type: enum
name: reader
description: "Who reads what a template shapes."
---

# reader

Who reads what a template shapes.

Its values are the entry notes beside this one; a front matter field named `reader` takes one of
them (scripts/enums.py).

```dataview
TABLE description AS "What it means"
FROM "templates/enums"
WHERE type = "enum-entry" AND enum = this.file.link
SORT file.name
```
