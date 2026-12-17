---
id: PG2.1
title: Widgets per field type
group: PG2
kind: page
serves: [DEC-2c]
in: [PG1.4, PS2.1]
do: "Build one form widget per template field type."
out: form widgets
where: [se/internal/pages/forms/widgets/]
test: "every field type of the templates renders and reads back"
estimate_min: 200
---
# PG2.1 Widgets per field type

Outcome: a person can change each field of any item in a browser with a control that fits the field's type, and SE
reads each changed value back as the type the template asks for.

## For the person

Open the mockup first: [`PG2.1.mockup.html`](PG2.1.mockup.html). It is drawn by hand with made-up data; obs-html
draws the real page.

1. **Seven widgets, one per field type of the templates (DEC-2c):** text, choice, whole number, number, yes or no,
   list of texts, and a group for a nested template. Each shows its help, "required" and its starting value.
2. **The controls are obs-html's own:** a text field, and a native select for a choice (O4). SE writes only
   Markdown fences. Rejected: SE's own HTML and script for each widget, which is a second look and breaks V11.
3. **Numbers, lists and yes or no are typed as text and read back by SE.** A wrong text, such as "ten" in a
   number field, gets an error with an ID, a description and a remedy. Rejected: typed browser inputs, which obs-html lacks (O4).
4. **A list is one text field with entries split by commas.** Risk taken: an entry that holds a comma
   cannot be written. No template has such an entry today.
5. **Risk taken:** a group edits a nested field by its path, for example `sipoc.process`. I do not know if
   obs-html's property editor takes such a path. The real suite checks this first; if it fails, I stop and report.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| W1 | Package `se/internal/pages/forms/widgets`, a Go library. `For(field)` gives the widget of a field; a widget writes Markdown and reads a text back. | The card's `where`; DEC-2c: SE writes one widget per field type. | A JSON Schema form library (DEC-2c, O10). |
| W2 | A widget is an obs property-editor fence, with `options` for a choice (O4). Its help, "required" and a short hint ("a whole number, at least 1") are Markdown under it. | obs-html has the editor, the select, Send with `edits` (O3) and the saved copy. No HTML in a view (PG1.4 V11). | SE's own HTML inputs and script: a second look, and the page test kit would not know them. |
| W3 | The widgets follow the shapes of PS2.1's schema walker: text (`string`), choice (`enum`, 1 to 50 values), whole number (`integer`), number (`number`), yes or no (`boolean`, as the options "yes" and "no"), list of texts (`array` of `string`), group (`object`). | These are all the shapes the walker writes. A schema type with no widget is refused, so a new type needs a new widget (DEC-2c binds). | A fallback text widget for any type: a new type would pass with no check. |
| W4 | A group is a level-3 heading with one widget per sub-field. A sub-field's editor names the path `<field>.<sub>`. | A nested template (a SIPOC in a step, PS2.1 T7) is checked as part of its parent, so it is edited in place. | One text field with the group's JSON: hard to edit on a phone. |
| W5 | `Read(text)` turns the edited text into the template's type: `"42"` to 42, `"yes"` to true, `"a, b"` to two entries. An empty text in an optional field means no value. | O3 sends each edit as text. PG2.2 then checks the typed value against the template. | Range, pattern and required checks here: they are PS2.2's (one check of items). |
| W6 | Each error has an ID that a code search finds, a description and a remedy (DEC-U81), for example `widgets/not-a-number`. It is a Q5 refusal with the ID in `detail.id`, as WE1.2 does. | DEC-U81. | One generic "bad value" error. |
| W7 | The field information comes from PG1.4's `view.Field`. PG2.1 adds the keys it needs to `ParseTemplate`: `default`, `minimum`, `maximum`, `pattern`, `minItems`, the type of list entries and the fields of a group. | One reader of templates (PG1.4 V2). | A second schema reader in `widgets`. |
| W8 | `Form(t, e)` writes the widgets of all fields of one item in schema order, with the item's value or the default as the starting value. Unknown fields stay read-only text, as PG1.4 V4 shows them. | PG2.3 builds the page from it; the tests and the mockup need a whole item. | Leave the order to each page: a second order to keep in step. |

## Interfaces

All ways in are Go calls from a page package (PG2.3, later PG11). No NATS subject, MCP tool, CLI command or HTTP route.
The person reaches the widgets only through a page; obs-html sends their edits (O3).

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Widget of a field | a page package | `widgets.For(f view.Field) (Widget, error)` | one field of a template | `Widget{Kind, Field}`; a refusal `widgets/no-widget` or `widgets/too-many-options` |
| Write | a page package | `Widget.Markdown(note string, value any) string` | the item's note slug and the current value | the fence, the help, "required" and the hint |
| Read back | PG2.2's form reader | `Widget.Read(text string) (any, error)` | the `value` of one obs edit `{note, field, value}` | the typed value: `string`, `int64`, `float64`, `bool`, `[]string`, or nil for no value; a refusal `widgets/not-a-number`, `widgets/not-whole`, `widgets/not-yes-no`, `widgets/not-an-option` |
| Whole item | PG2.3's page | `widgets.Form(t view.Template, e items.Entry) (string, error)` | a template and one item | the Markdown of every widget in schema order |
| Field information | `widgets` | `view.Field`, with new fields `Default any; Min, Max *float64; Pattern string; MinItems int; Items string; Fields []Field` | a template's JSON Schema | as in PG1.4, plus the new fields |

No contract row of the Pages element is called by PG2.1.

## Tests

`se/internal/pages/forms/widgets/widgets_test.go`, in memory, with PG1.4's schema fixtures and the embedded
templates of PS2.1 and PS2.6:

- W-1 `TestEveryFieldTypeRendersAndReadsBack` (the card): for each field of each template, a value written by the
  widget and read back gives the same value. It names the count of templates.
- W-2 `TestChoiceHasOptions`: an `enum` field gives a fence with its values as `options` and the default first.
- W-3 `TestYesNoIsAChoice`: a `boolean` field gives the options "yes" and "no".
- W-4 `TestBadTextRefusedWithID`: "ten" in a number, "1.5" in a whole number, "maybe" in yes or no, and "late" in
  a choice each give the refusal with its ID, a description and a remedy.
- W-5 `TestListSplitsOnComma`: `"a, b ,c"` reads as three entries; an empty text in an optional list reads as nil.
- W-6 `TestGroupEditsByPath`: the SIPOC of `#StepItem` gives a heading and one widget per sub-field, named
  `sipoc.<sub>`.
- W-7 `TestUnknownTypeRefused`: a schema type with no widget gives `widgets/no-widget`, naming the field and type.
- W-8 `TestHelpAndHintShown`: each widget shows its description once, "required" when required, and the hint for
  bounds and length.
- W-9 `TestFormInSchemaOrder`: `Form` writes the widgets in schema order, the defaults for missing values, and
  unknown fields as read-only text.
- W-10 `TestNoHTMLInWidgets`: no widget's Markdown holds an HTML tag.

In `se/internal/pages/view/view_test.go`: V-15 `TestTemplateKeepsWidgetKeys`: the new `view.Field` fields read
from a fixture.

Real suite (`SE_REAL=1`): W-R1 `TestRealWidgetsEdit`. A page with one widget of each kind builds with obs and
obs-html. In Chromium, one edit per widget is sent, and the answers hold `{note, field, value}` for each. A group's
sub-field path is the first check.

## Open

- The card says kind `feature`; the integrator's note says `page` (DEC-U79). I took `page` and wrote the mockup.
- obs-html's property editor with a dotted path for a nested field: not known. W-R1 checks it first.
