---
# An enum note: a front matter field's allowed values, defined once. Its folder,
# `templates/enums/<enum>/`, holds it as `<enum>.md` beside one enum-entry note per value; its query
# lists them, so nobody keeps a list by hand. `templates.py scaffold enum --path
# templates/enums/<enum>/<enum>.md --says <line>` writes one; scripts/enums.py checks every enum and
# every front matter field named like one. scripts/code_templates.py's docstring owns this note's
# format.
name: enum
version: 1.0.0
kind: code
reader: owner
says: "An enum note: type enum, its name and description, and the query that lists its entry notes by referring to itself."
tags: ["code", "enum"]
applies:
  actions: ["file.write"]
  paths: ["templates/enums/*/*.md"]
  marker_pattern: "type: enum"
adapter:
  lines:
    - pattern: "---"
      first: true
      says: "the front matter: the note opens with `---`, so Obsidian reads its properties"
    - pattern: "type: enum"
      says: "the type: `type: enum`"
    - pattern: "name: [a-z][a-z0-9-]*"
      says: "the name: `name: <enum>`, the front matter field it defines, its folder's name"
    - pattern: "description: \\S.*"
      says: "the description: `description: <what the field says>`, one line"
    - pattern: "WHERE type = \"enum-entry\" AND enum = this\\.file\\.link"
      says: "the query: its entries are the notes that name this note, read by the query the template gives, never a list kept by hand"
---

## {{name}}.md

````markdown
---
type: enum
name: {{name}}
description: "{{says}}"
---

# {{name}}

{{says}}

Its values are the entry notes beside this one; a front matter field named `{{name}}` takes one of
them (scripts/enums.py).

```dataview
TABLE description AS "What it means"
FROM "templates/enums"
WHERE type = "enum-entry" AND enum = this.file.link
SORT file.name
```
````
