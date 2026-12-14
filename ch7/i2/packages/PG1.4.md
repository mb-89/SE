---
id: PG1.4
title: One style, view and form
group: PG1
serves: [IF4.c, F44.c]
in: [PG1.1]
where: [se/internal/pages/view/]
estimate_min: 170
---
# PG1.4 One style, view and form

Outcome: any item of any template can be read on a phone as its own page, inside another page, or as a table row
that opens in place, always with its bottom line first.

## For the person

Open the sketch of the three modes, at phone width: https://claude.ai/artifact/CDExBiTpYQpRjoAcAh7sQs (the same file
is [`PG1.4/modes.html`](PG1.4/modes.html)). It is drawn by hand; obs-html draws the real pages in the generic style.

1. **Answer to your note:** the design now starts from three modes per template. Each item has ONE content, made
   from its template: the bottom line first, then the fields with their help, then the item's own text. The three
   modes only frame that same content; none has a layout of its own.
2. **Mode 1, a page:** one item is a page of its own, with one tab. Like every page (DEC-U54), SE serves it
   first. Its file form is its snapshot, and that snapshot holds the item's whole content, as a document's does.
3. **Mode 2, in the flow of another page:** the host page shows the item's bottom line and a link "Open the full
   item". The full content opens in a floating window and the host page stays. The bottom line in the host is
   obs's embed of the item's own block, not a copy, so a comment on it lands on the item.
4. **Mode 3, a row in a table:** the table chooses its columns from the items' front matter: the title first, then at
   most 3 fields, so a row fits a phone. A tap on a row opens the full content directly under it, as a cockpit
   row opens its ticket. Rejected: every field as a column (the first version), which does not fit 412 px.
5. **Review (DEC-U55):** PG1.4 does not build the review sidebar. It leaves the seam: in every mode a comment lands
   on the item's own note, and an item page is marked as a document, so it opens in the document view.
6. **Risk taken:** for mode 3 the item notes must stay out of the page's contents, else obs-html navigates instead of
   opening the row in place. PG1.4 adds this to PG1.1's frame. That obs takes such notes into the page is checked
   by the real suite first; if it fails, I stop and report.

## Bottom line

PG1.4 is a Go library. It turns a template and its items into one content per item, and puts that content into a
page in one of three modes: a page of its own, a part of another page, or a table row that opens in place. It
writes Markdown and obs fences only; PG1.1's frame and obs-html make the HTML in the one style. It does not serve
and does not make snapshots (DEC-U54): it gives the served page its content and says what a snapshot of it holds.

## The three modes and the cockpit

The cockpit (CP1) already shows BLUF with progressive disclosure twice. A row shows a number, a title and a state;
a tap opens the ticket under the row. The ticket shows "For the person" and "Bottom line" open and folds every
other section. PG1.4 reuses both ideas, with what obs and obs-html already have:

| Cockpit | PG1.4 | obs and obs-html feature |
|---|---|---|
| a row with a few values | mode 3: a row with the title and up to 3 chosen fields | a `base` fence table view, columns in `order` |
| the ticket opens under the row | the full content opens under the row | the detail row of a note outside the contents (generic tables), with `obsHtml.detailFields` |
| "Bottom line" open first | the content starts with a `> [!bluf]` callout | obs Bottom lines: drawn under the title; its lead goes up to the parent page |
| other sections folded | fields and text under level-2 headings | each heading below the title has a collapse control |

## What the package does

- `Content` makes the one content of an item from its template: the bottom line, the fields and the item's text.
- `Page` gives a `frame.Page` with the item as its only view (mode 1).
- `Embed` gives a Markdown part for a host note, and the item's note for the host's vault (mode 2).
- `Table` gives a Markdown part with a `base` fence, and the item notes for the host's vault (mode 3).

Forms are PG2.1 and later. They build on the same content and add editors to the fields.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| V1 | Package `se/internal/pages/view`, a Go library with four functions: `Content`, `Page`, `Embed`, `Table`. | The card's `where`. Each mode is a small frame around one content. | One renderer per mode: three looks of one item to keep in step. |
| V2 | The template comes in as the JSON Schema that PS2.1 writes (SP2: SE's own walker, with `description`). PG1.4 reads `title`, `description`, `properties` in their order, `type`, `enum`, `required`. A schema it cannot read is refused with Q5 (cause, expectation, remedy). Kept from the first version. | It decouples the view from CUE. SP2 showed that the schema keeps the help texts. PS2.1 is not built; the tests use schema fixtures in `testdata/`. | Read CUE here: a second reader of templates. |
| V3 | The items come in as `items.Entry` (IT1): `ID`, `Template`, `Fields`, `Body`. The caller reads them, for example with `items/get`. | One shape of an item in SE. | A view type of its own for items: a second shape to map. |
| V4 | One content per item, in this order: a `> [!bluf]` callout, with the block id `^lead`, then `## Fields` with each field of the template in schema order (value, then its help, "required", the allowed values of an `enum`), then `## Other fields` for front-matter fields that the template does not know, then the item's text. | BLUF with progressive disclosure, as the cockpit does. One content keeps the three modes the same. The help of a field has one home, the template (F44.c). | Fields as a two-column table: it does not reflow at 412 px. Hide unknown fields: data lost from sight. |
| V5 | The bottom line is the item's own `[!bluf]` callout when its text has one. Else it is the first paragraph of its text. Else it is the item's title alone. The callout is moved to the top; nothing is written twice. | SE's own rule: notes start with a bottom line. obs then lifts its lead to the parent page by itself. | A new schema keyword for lead fields: PS2.1 would have to make it, and SP2 did not probe it. |
| V6 | Mode 1: `Page` gives a `frame.Page` with one view, the item's note with its content, and the snapshot rule (V16). SE serves it (PG1.2); its file form is its snapshot. | One item, one page, one tab, with nothing new in the frame. | A page with a view per section: tabs for one item are too much. |
| V7 | Mode 2: `Embed` gives a Markdown part and one note. The part is a block embed of the item's bottom line, `![[<slug>#^lead]]`, and a link "Open the full item" to the item's note. The note goes into the host's vault outside the contents; obs-html opens such a link in a floating window and the host page stays. | The host page keeps its flow; the details are one tap away. obs-html shows a block embed in place, and a comment on it reaches the block where it lives (V17). | A copy of the bottom line or of the whole content in the host: a comment on it would land on the host, not the item. A whole-note embed `![[item]]`: obs-html draws it as a link only. Raw `<details>`: obs keeps no raw HTML (V11). |
| V8 | Mode 3: `Table` gives a `base` fence with one table view and the item notes. The host names the columns: the title is always first, then at most 3 front-matter fields. The view filters on `template` and on the host's items. `obsHtml.detailFields` lists the template's fields, so an opened row shows the fields and then the text: the same content as mode 1. A column that is not a front-matter field of the template is refused, and so is a fourth. | DEC-U45: a row must fit 412 px. The host knows which values matter in its list. Bases stays, so Obsidian opens the vault too. | Every field as a column (the first version): too wide on a phone. A Markdown table: no sort, no filter, no detail row. |
| V9 | The frame gets `View.Unlisted []Note`: notes in the vault that the manifest does not list. Modes 2 and 3 put the item notes there. | obs-html opens a row in place only for a note outside the contents; a listed note navigates away. A small addition to PG1.1, in its package, with a test there. | List the items as children (PG1.1 F3): a tap leaves the table. A hidden view per table: a tab that shows nothing. |
| V10 | The slug of an item note comes from its `ID`: lower case, each run of other characters a hyphen. Two items with the same slug are refused with both IDs. | PG1.1's slug rule; IDs such as `PG1.4` have dots and capitals. | The file path as slug: long, and it shows the repository layout. |
| V11 | No CSS, no snippet and no HTML in the view. The style is the frame's (PG1.1 F1, F4). | The card's "one style". So the page test kit's stage 1 checks (PG1.5) see obs-html's markup only, which they already know. | A view stylesheet: a second look. |
| V12 | A value of the wrong type shows as its text. The view checks nothing. Kept. | Checks against the template are PS2.2. A view that refuses would hide the item that needs a fix. | Refuse or mark the item. |
| V13 | The view is derived and never written into the repository. It lives in the frame's temporary vault. Kept. | F44.c: a committed derived file is refused. | Commit the rendered views. |
| V14 | "Every template renders" means in each of the three modes: the test walks every schema in `testdata/` and every template that the shipped process has (none today). It names the count and does not fail on zero shipped templates. | The brief: a test must not depend on which files other packages add. | A fixed list of templates: it goes stale. |
| V15 | No port, no message, no CLI command. The page packages call the library in their own process. | Only pages need it today, and it is pure code (DEC-U46: modules keep no state). | A hub service `views/render`: a round trip for a pure function. A CLI `se view`: nothing asks for it yet. |
| V16 | Served first (DEC-U54). PG1.4 makes no file of its own: each mode gives notes for the page that SE serves. Each mode also gives a snapshot rule, `Holds`: what the shared snapshot mechanism puts into the file. The default is `HoldsAll`: the whole content of each item shown, also the details of rows that are not open, so a row opens in a snapshot too. A host page may set `HoldsShown` (only what its rows and parts show) or `HoldsNone`. | DEC-U54: one mechanism, and each page decides what its snapshot holds. An item is a document of its template, so all of its content goes in, as for a document. | A file per item built by PG1.4 (the first version): against "served first". A rule of its own per mode: one default is simpler, and a host overrides it. |
| V17 | The seam for the review sidebar (DEC-U55). PG1.4 builds no sidebar and no comment store. It keeps two promises: the content of an item lives only in the item's own note, in every mode, so a comment always lands on that note (mode 3's detail row and mode 2's embed show the note, they do not copy it); and `ItemPage.Document` is true, so the page that serves it opens in the document view and the sidebar package knows it is a document. | The sidebar is shared mechanism on obs-html's comment system; per-document behaviour is decided later. obs-html already sends a comment in a detail row or an embed to the note where the block lives. | Build the sidebar here: not on the card, and decided later. A content copied into the host page (the first `Full` option): its comments would land on the wrong note. |

## Interfaces

All ways in are Go calls. Nothing goes over NATS, MCP, HTTP or a file. The caller is a page package (PG5 cockpit
frame, the queue and plan pages, PG2.3 form page, PG3.1 review copy), never a person or an agent directly.

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Template | a page package | `view.ParseTemplate(schema []byte) (Template, error)` | the JSON Schema of one template | `Template{Name, Title, Help string; Fields []Field}`, `Field{Name, Title, Help, Type string; Enum []string; Required bool}`; a Q5 refusal (`*io.Refused`) |
| Content | the three modes; a page package | `view.Content(t Template, e items.Entry) (frame.Note, error)` | a template and one item | the item's note: `Slug`, `Title`, `Fields` (the item's front matter), `Body` (the content of V4) |
| Mode 1 | a page package | `view.Page(t Template, e items.Entry) (ItemPage, error)` | a template and one item | `ItemPage{Page frame.Page; Holds Holds; Document bool}`: one view, the snapshot rule, and `Document` true (V17); the caller serves it (PG1.2) and gives `Holds` to the snapshot mechanism |
| Mode 2 | a page package that writes a host note | `view.Embed(t Template, e items.Entry) (Part, error)` | a template and one item | `Part{Markdown string; Notes []frame.Note; Holds Holds}`; the caller adds `Markdown` to the host note's `Body` and `Notes` to the host view's `Unlisted` |
| Mode 3 | a page package that writes a host note | `view.Table(t Template, es []items.Entry, columns []string) (Part, error)` | the items and up to 3 front-matter field names | `Part` as above; a refusal for an unknown or a fourth column |
| Snapshot rule | the snapshot mechanism (the package that builds it), through the page package | `view.Holds`: `HoldsAll` (default), `HoldsShown`, `HoldsNone`; a host sets `Part.Holds` or `ItemPage.Holds` to override | the notes the snapshot keeps: `Holds.Keep(p Part) []frame.Note` | the notes to put into the snapshot's vault |
| Frame | `frame.Vault` | `frame.View.Unlisted []frame.Note` (new field) | notes for the vault | the notes are written as files; the manifest does not list them; slugs are checked as for every note |

The card's contract rows for the Pages element's in-ports (`items/changed`, `work/packages` and the others in PG1.1)
are not called by PG1.4: the page packages that read them call it. I skip them and name them here.

## Tests

Normal suite, `se/internal/pages/view/view_test.go`, in memory, schema fixtures in `testdata/`:

- V-1 `TestEveryTemplateRendersInEachMode` (the card): each fixture (text, number, boolean, enum, list, date as text,
  nested object as text, required and optional) and each shipped template gives a content, a page, an embed and a
  table; `frame.Vault` takes each with no error.
- V-2 `TestBottomLineFirst`: the content starts with a `[!bluf]` callout. Its source is the item's callout, else its
  first paragraph, else its title; the callout is not written twice.
- V-3 `TestFieldsInTemplateOrderWithHelp`: the fields follow the schema order; each description, "required" and the
  enum values appear once.
- V-4 `TestUnknownFieldsShown`: a field the template lacks is under "Other fields" and stays in the front matter.
- V-5 `TestWrongTypeShownAsText`: a text in a number field renders, with no error.
- V-6 `TestBadSchemaRefused`: no `properties`, a `$ref` that names nothing, or a top level that is no object is
  refused with cause, expectation and remedy.
- V-7 `TestPageHasOneView`: mode 1 gives one view with the item's title and content.
- V-8 `TestEmbedIsBottomLineAndLink`: mode 2 gives the block embed `![[<slug>#^lead]]`, a link to the item's note and
  the note itself; the note's callout carries `^lead`.
- V-9 `TestTableColumnsChosenByHost`: the `base` fence lists the title and the chosen fields in order, filters on the
  template and the items, and sets `detailFields` to the template's fields. An unknown column and a fourth column are
  refused.
- V-10 `TestSameContentInEveryMode`: the note of mode 1, the note of mode 2 and the notes of mode 3 have the same
  body.
- V-11 `TestSlugFromID`: `PG1.4` gives `pg1-4`; two IDs with one slug are refused, naming both.
- V-12 `TestNoHTMLInTheView`: no Markdown the view makes holds an HTML tag, a `<style>` or a snippet.
- V-13 `TestSnapshotHolds`: by default each mode keeps every item note, also of rows not open; `HoldsShown` keeps
  only the notes of the parts' links and none of the closed rows; `HoldsNone` keeps no item note; a host's override
  wins over the default.
- V-14 `TestContentLivesOnlyInTheItemNote` (the seam of V17): no host Markdown of mode 2 or 3 holds a line of an
  item's content; mode 1's `ItemPage.Document` is true.

In `se/internal/pages/frame/frame_test.go`:

- T15 `TestUnlistedNotesAreNotInTheContents`: an unlisted note is a file of the vault and not a line of the
  manifest; a bad slug in it is refused as in T4.

Real suite (`SE_REAL=1`, as PG1.1's T12), `se/internal/pages/view/real_test.go`:

- V-R1 `TestRealThreeModes`: one page with a mode 2 host and a mode 3 table, and one mode 1 page, build with obs and
  obs-html as the snapshot of each would (`frame.Build`, `HoldsAll`). Each opens offline in one file (`frame.Offline`). The obs Document holds each
  unlisted item note, and the mode 2 block embed resolves (obs refuses an embed whose block is missing).
  `obs-html --print-chapter` gives the bottom line of each item and each chosen column.

The page test kit (PG1.5) is not accepted yet, so these tests do not use its code. Once it is merged, the page
packages run it on pages that use the three modes; its stage 2 then checks that a row opens in place at 412 px.
