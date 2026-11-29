---
type: enum
name: kind
description: "What a template is, which decides how the engine reads it."
---

# kind

What a template is, which decides how the engine reads it.

Its values are the entry notes beside this one; a front matter field named `kind` takes one of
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
