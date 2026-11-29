---
name: enums-before-fields
description: 'Reuse an enum before adding a front matter field, and make one where a field will be reused: its values are notes, never a list kept by hand. Read it before you add a front matter field, a value of one, or a template field with fixed values.'
tags: [enum]
---

The person's decision of 29 Nov, so metadata stops drifting:

> Agents should be encouraged to use the existing enums where it makes sense. So if it's in the
> template, they need to use it in any case. But if they want to add new metadata fields, check if
> there is a good enum for it yet. Maybe it makes sense to create one.

- **A template's enum field is not optional.** Where a template names an enum
  (`choices: ["enums:<enum>"]`), its fill takes one of that enum's entries and refuses any other.
- **Look for an enum first.** Before you add a front matter field, read the enums,
  `templates/enums/<enum>/`: where one fits, name the field like it and use its entries.
  `uv run --no-project python <se>/scripts/enums.py list <enum>` prints them.
- **Make an enum where a field will be reused.** A field with a fixed set of values that more than
  one note or template will carry becomes an enum: `se template scaffold` of `enum` at
  `templates/enums/<enum>/<enum>.md`, then one of `enum-entry` at
  `templates/enums/<enum>/<value>.md` per value (docs/templates.md "Code templates").
- **Never list the values by hand.** The enum's note lists its entries by its query; a new value is
  a new entry note, with no other edit. `enums.py check` (hygiene's check `enums`) refuses a field
  named like an enum whose value is none of its entries, naming the ones it may take.
