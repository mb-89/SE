---
# One value of an enum, its own note beside the enum's note in `templates/enums/<enum>/`: it links
# its enum and carries the enum's property with its own name, so the enum's query lists it and
# Obsidian suggests it wherever the property is filled. `templates.py scaffold enum-entry --path
# templates/enums/<enum>/<value>.md --says <line>` writes one; scripts/enums.py checks it.
# scripts/code_templates.py's docstring owns this note's format.
name: enum-entry
version: 1.0.0
kind: code
reader: owner
says: "An enum's entry note: type enum-entry, the link to its enum, the enum's property set to its own name, and its description."
tags: ["code", "enum"]
applies:
  actions: ["file.write"]
  paths: ["templates/enums/*/*.md"]
  marker_pattern: "type: enum-entry"
adapter:
  lines:
    - pattern: "---"
      first: true
      says: "the front matter: the note opens with `---`, so Obsidian reads its properties"
    - pattern: "type: enum-entry"
      says: "the type: `type: enum-entry`"
    - pattern: "enum: \"\\[\\[[a-z][a-z0-9-]*\\]\\]\""
      says: "its enum: `enum: \"[[<enum>]]\"`, a link to the enum's note"
    - pattern: "[a-z][a-z0-9-]*: [a-z][a-z0-9-]*"
      says: "the enum's property set to its own name, `<enum>: <value>`, which Obsidian suggests wherever the property is filled"
    - pattern: "description: \\S.*"
      says: "the description: `description: <what the value means>`, one line"
---

## {{name}}.md

````markdown
---
type: enum-entry
enum: "[[{{folder}}]]"
{{folder}}: {{name}}
description: "{{says}}"
---

# {{name}}

{{says}}
````
