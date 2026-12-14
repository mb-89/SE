---
id: PG1.4
title: One style, view and form
group: PG1
serves: [IF4.c, F44.c]
in: [PG1.1]
where: [se/internal/pages/view/]
---
# PG1.4 One style, view and form

For the person:

- **What you see:** each kind of item (each template) is one tab. The tab shows a table: one row per item, one
  column per field, in the template's order. Under the table, each field's help text. A click on a row opens the
  item with all its fields.
- **The look** is PG1.1's, with nothing added: the style of obs-html-style-generic, light or dark as your system is.

## What the package does

It turns a template and its items into a view of PG1.1's frame. The view is Markdown with an obs Bases table, so
the same vault also opens in Obsidian (direction: Bases queries stay). Every page that lists items of a template
uses it. Forms are PG2.1 and later: they build on these views.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| V1 | Package `se/internal/pages/view`, `Render(Template, []Item) (frame.View, error)`. | The card's `where`. A view of PG1.1 is the one unit a page is made of. | A page per template: the pages decide which views they show. |
| V2 | The template comes in as the JSON Schema that PS2.1 writes (SP2: SE's own walker, with `description`). PG1.4 reads `title`, `description`, `properties` in their order, `type`, `enum`, `required`. A schema it cannot read is refused with Q5. | It decouples the view from CUE. SP2 showed the schema keeps the help texts. PS2.1 is not built; the tests use schema fixtures in `testdata/`. | Read CUE here: a second reader of templates. Wait for PS2.1: the card's `in` is PG1.1 only. |
| V3 | The view is one chapter note: the template's title as the tab, its description as the first paragraph, then a `base` fence with one table view. The table's columns are the template's fields in schema order. The rows are the view's item notes (PG1.1 F3), filtered by `template`. | Bases render in obs-html and in Obsidian (direction). A table fits any template. | Cards: they hide fields. A custom table in Markdown: Obsidian would not filter or sort it. |
| V4 | Below the table, a list: each field's name and its description, with "required" where the schema says so, and the allowed values of an `enum`. | The help of a field has one home, the template (F44.c); the view shows it, it does not copy it into the vault for keeps. | Help as column tooltips: Bases has no such option. |
| V5 | Each item is a child note whose front matter holds all its fields, also fields that the template does not know. The table shows only the template's fields. | The item note keeps everything (F44.c one home per item); the table shows the template's shape. Hiding a field silently is not allowed. | Drop unknown fields: data lost from sight. |
| V6 | A value of the wrong type shows as its text. The view checks nothing. | Checks against the template are PS2.2; a view that refuses would hide the item that needs fixing. | Refuse or mark the row: PS2.2's findings do that. |
| V7 | No CSS, no snippet, no HTML in the view. The style is the frame's (PG1.1 F1, F4). | The card's "one style". | A view stylesheet: a second look. |
| V8 | The view is derived and never written into the repository. It is built in the frame's temporary vault. | F44.c: a committed derived file is refused. | Commit the rendered views: derived files in Git. |
| V9 | "Every template renders": the test walks every schema in `testdata/` and every template schema the shipped process has (none today; PS2.1 and PS2.6 add them). The walk does not fail on zero shipped templates; it names the count. | The brief: a test must not depend on which files other packages add. The fixtures cover each field type. | A fixed list of templates: it goes stale. |

## Ports and message types

None. The view calls no port and sends no message. It returns a `frame.View` value. No contract row for PG1.4.

## Tests

`se/internal/pages/view/view_test.go` (in memory):

- V-1 `TestEveryTemplateRendersAsAView` (the card): each fixture schema (text, number, boolean, enum, list, date as
  text, nested object as text, required and optional) and each shipped template gives a view; the frame's `Vault`
  takes it with no error.
- V-2 `TestColumnsInSchemaOrder`: the `base` fence lists the fields in the schema's order and filters by template.
- V-3 `TestFieldHelpUnderTheTable`: each description, "required" and the enum values appear once.
- V-4 `TestItemNoteKeepsUnknownFields`: a field the template lacks stays in the note's front matter.
- V-5 `TestWrongTypeShownAsText`: a text in a number field renders, with no error.
- V-6 `TestBadSchemaRefused`: no `properties`, a `$ref` that names nothing, or a non-object top level is refused
  with Q5.
- V-7 `TestNoStyleInTheView`: the view's Markdown has no HTML tag, no `<style>` and no snippet.

Real suite (`SE_REAL=1`, as PG1.1's T12): a page with two template views builds with obs-html, opens offline in
one file, and `obs-html --print-chapter` gives each field name and each item.
