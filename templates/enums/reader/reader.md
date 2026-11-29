---
type: enum
name: reader
description: "Who reads what a template shapes."
---

# reader

Who reads what a template shapes.

Its values are the entry notes beside this one; a front matter field named `reader` takes one of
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
