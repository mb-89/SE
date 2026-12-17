# Spike: Obsidian Bases as SE's one filter language

Spike for IT3.1 (filter parser), asked at the bless of its design input: "why not use bases? what do we lose?"

**Result: use Bases. SE loses no filter form. Each form of DEC-U5 has a Bases form or a clean Bases-compatible
extension.** The stored filter is a Bases filter. The search box keeps DEC-U5's short form (plain words, `name:
value`, `-word`, `*`, `/re/`), and SE translates it to a Bases expression. Two things do not render the same in
Obsidian: a plain word that matches the note body, and a field that SE computes (for example the trace's
`downstream`). Obsidian reads both as a missing property, so it shows fewer notes. It shows no error.

## What SE gains

- One syntax to learn and to store. A user's existing `.base` filters parse in SE.
- More than DEC-U5 had: comparisons (`priority >= 2`), dates (`file.mtime > now() - "1 week"`), tags and folders
  (`file.hasTag`, `file.inFolder`), links (`file.hasLink`), and list functions.
- A filter that SE stores in a page or a `.base` file also renders in Obsidian (obs direction note: "Bases queries
  stay").

## What SE loses

| # | Loss | Weight | Way out (all Bases-compatible) |
|---|---|---|---|
| L1 | The stored form is longer than DEC-U5's. `status: done` becomes `file.hasProperty("status") && status.toString().lower().contains("done")`. | Low | People type the short form in the box. Only the stored form is long. |
| L2 | Bases compares with case. DEC-U5 ignores case. | Low | The translation adds `.lower()` or the regex flag `i`. |
| L3 | No glob wildcard in Bases. | Low | `a*b` becomes the regular expression `/a.*b/i`. |
| L4 | Bases regular expressions are JavaScript. Go has RE2: no look-around, no back-reference. | Low | SE refuses such a pattern with its place and a remedy. Users' `.base` files rarely use them. |
| L5 | Bases cannot read the note body. A DEC-U5 word matches the id, the fields and the body (`Index.Search`). | Medium | A word becomes `se.text.contains("word")`. SE gives `se.text` (id, fields and body, lower case). Obsidian has no `se` property, so the word matches nothing there. |
| L6 | Bases has no transitive link query. The trace filter `downstream: CR-4` (DEC-U5) needs one. C11 forbids writing the derived value into front matter. | Medium | IT3.2 gives SE's computed fields under `se.` (`se.downstream`). Same effect in Obsidian as L5. |
| L7 | Bases plugin functions. | Low | SE refuses an unknown function with its place. |

L5 and L6 mean: "one filter, same items" (IF4.e) holds in the shell, the session and the cockpit. In Obsidian it
holds for every filter without `se.`.

## Mapping: each form IT3.1 needs, in Bases

The short form is what a person types. The Bases form is what SE stores and runs.

| Need (source) | Short form | Bases form |
|---|---|---|
| A word (DEC-U5, card) | `bands` | `se.text.contains("bands")` |
| A quoted text (quackitect) | `"two words"` | `se.text.contains("two words")` |
| `name: value` (DEC-U5, card) | `status: done` | `file.hasProperty("status") && status.toString().lower().contains("done")` |
| A field with a hyphen | `depends-on: x` | `file.hasProperty("depends-on") && note["depends-on"].toString().lower().contains("x")` |
| A file field | `file.folder: docs` | `file.folder.toString().lower().contains("docs")` |
| A computed field (trace, DEC-U5) | `se.downstream: CR-4` | `se.downstream.toString().lower().contains("cr-4")` (L6) |
| `and`, adjacent words (DEC-U5) | `a and b`, `a b` | `a && b`, or a YAML `and:` list |
| `or` (DEC-U5) | `a or b` | `a \|\| b`, or a YAML `or:` list |
| `not`, `-word` (DEC-U5) | `not a`, `-a` | `!a`, or a YAML `not:` list (none of them) |
| Brackets (DEC-U5) | `(a or b) c` | `(a \|\| b) && c` |
| Wildcard (KQL, DEC-U5) | `doors*` | `/doors.*/i.matches(se.text)` (L3) |
| Regular expression (Lucene, DEC-U5) | `text: /say\s+so/` | `file.hasProperty("text") && /say\s+so/i.matches(text.toString())` |
| Case ignored (card) | any | `.lower()` or flag `i` (L2) |
| Empty filter: all items (quackitect) | `` | `true` |
| Error with its place (card, Q5) | any | SE's own parser gives the line and column of both forms. Bases has no error format of its own to keep. |
| Tags, folders, links (cockpit, pages) | no short form | `file.hasTag("x")`, `file.inFolder("x")`, `file.hasLink("x")` |
| Comparisons, dates (cockpit views) | no short form | `priority >= 2`, `file.mtime > now() - "1 week"` |

The short form has no comparison. A person who needs one types the Bases form in the same box: the box takes
either. A text that parses as a Bases expression and uses an operator or a call is read as Bases. Else it is read
as the short form.

## The Bases filter forms (from the official syntax)

- A `filters` value is a string statement, or an object with one key `and`, `or` or `not`, each a list of
  statements or objects. `not` is true when none of its list is true. Global and view filters join with "and".
- A statement is an expression. Operators: `+ - * / %`, `== != > < >= <=`, `! && ||`, brackets.
- Values: strings in single or double quotes, numbers, `true`, `false`, lists `[1, 2]`, regular expressions
  `/abc/` with flags, indexes `x[0]`, `x["key"]`.
- Names: `note.x` or a bare `x` (a front matter property), `file.*` (name, path, folder, ext, size, ctime,
  mtime, tags, links, backlinks, embeds, properties), `formula.x`, `this`.
- Global functions: `date`, `duration`, `escapeHTML`, `file`, `html`, `if`, `image`, `icon`, `link`, `list`,
  `max`, `min`, `now`, `number`, `today`, `random`.
- Methods by type, for example `contains`, `containsAll`, `containsAny`, `startsWith`, `lower`, `isEmpty`,
  `hasTag`, `inFolder`, `hasLink`, `hasProperty`, `matches`, `filter`, `map`, `format`.

## Recommendation

Take Bases as THE filter language (one language, not two). Keep DEC-U5's short form only as a way to type into the
search box: SE translates it and stores Bases. Put SE's computed fields under `se.` so that they never collide with
a user's property. IT3.1 parses both forms into one tree and prints it as Bases. IT3.2 runs the tree.

This changes DEC-U5's "Change" line: the language is Bases; quackitect's filter is the short form of the box.

## Not verified

- The behaviour of Obsidian on a missing `se` property (we expect "no match", not an error). No Obsidian runs
  here. Check it once in a real vault.
- The `i` flag on a regular expression literal. The functions page shows the `g` flag and says that functions
  follow JavaScript, so `i` should work.

## Sources

- Bases syntax: https://help.obsidian.md/bases/syntax (source text:
  https://github.com/obsidianmd/obsidian-help/blob/master/en/Bases/Bases%20syntax.md)
- Bases functions: https://help.obsidian.md/bases/functions (source text:
  https://github.com/obsidianmd/obsidian-help/blob/master/en/Bases/Functions.md)
- quackitect's filter: `mb-89/quackitect`, `src/tui/draw/filter.go` and its tests in `src/tui/log/detail_test.go`.
- SE: DEC-U5 and C11 in `ch5/i2/records.md`; `ch7/i2/night1/direction.md`; `se/internal/items/index.go`
  (`Search`).
