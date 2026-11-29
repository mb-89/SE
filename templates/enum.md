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
    - pattern: "```base"
      says: "the query: an Obsidian Bases block, core Obsidian with no plugin, as the person asked on 29 Nov"
    - pattern: "\\s*- file\\.hasLink\\(this\\.file\\)"
      says: "its filter: the entry notes that link this note, so it names none of them and nobody keeps a list by hand"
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
````
