---
id: IT3.1
title: Filter parser
group: IT3
serves: [IF4.e]
in: []
where: [se/internal/items/filter/]
---
# IT3.1 Filter parser

For the person:

- Why not Bases, what do we lose: nothing that matters. Bases is now SE's one filter language. Each DEC-U5 form
  has a Bases form (spike: `ch5/i2/spikes/filter-bases/README.md`). Your `.base` filters parse in SE.
- The search box still takes the short form: words, `name: value`, `and`, `or`, `not`, `-word`, brackets, `*`
  and `/pattern/`, case ignored. SE translates it to Bases and stores only Bases. The box also takes a Bases
  expression as it is.
- The risk taken: Bases cannot read a note body or follow links over more than one step. A plain word and SE's
  computed fields (`se.text`, `se.downstream`) work in SE, but match nothing in Obsidian. Obsidian shows no error.
- A bad filter is refused with its place, for example "column 4: this bracket is not closed".
- This changes the record DEC-U5: the language is Bases; quackitect's filter becomes the short form of the box.
- Left out: running a filter over the items (IT3.2), and the meaning of `se.` fields (IT3.2).

## Design output

Done. Built as the design input says, with one addition (a fuzz test) and one fix it found.

For the person:

- Why not Bases, what do we lose: nothing that matters. SE now reads and stores Bases filters only. The search box
  still takes the short words of DEC-U5 and turns them into Bases.
- What you see: `status: done` in a box is stored as
  `file.hasProperty("status") && status.toString().lower().contains("done")`. `priority >= 2` is taken as it is.
- The risk taken: plain words and SE's computed fields (`se.text`, `se.downstream`) match nothing in Obsidian.
  Obsidian's reaction to a missing `se` property is not checked (no Obsidian here).
- DEC-U5 needs a new text: "the language is Bases; quackitect's filter is the short form of the box".

### What was built, and where

- `se/internal/items/filter/`: `filter.go` (the tree, `Error`, `String`), `bases.go` (the Bases lexer, parser
  and function check), `short.go` (the short form, ported from quackitect), `box.go` (`Box`), `yaml.go`
  (`ParseYAML`, `FromYAML`). 1,207 lines of code, 372 lines of tests, 92% of statements covered.
- `filter.Compile(pattern, flags)` is exported too: IT3.2 needs it to run a `Regexp` node with its flags.

### How it differs from the design input

- P-10 `FuzzReaders` was added: no text makes a reader panic, and each tree that reads prints a statement that
  reads back to the same print. Its first run found a panic on `f(` in the short form (a bracket with nothing
  after it). Fixed, and a P-2 case added. Then 3 runs of 60 seconds each found nothing.
- The test of SE's "no global state" rule (`cmd/se`) refused package-level maps. The operator strengths and the
  function lists are now functions and constants.

### Findings for later packages

- IT3.2 must give `se.text` (id, fields and body, in lower case, as `Index.Search` reads them) and the trace
  fields under `se.` (`se.downstream`, `se.upstream`). It must run the Bases functions that the tree can hold:
  `filter.check` lists them.
- IT3.2: Bases compares with case, and a missing property is null. The short form avoids both with `.lower()` and
  `file.hasProperty`; a hand-written Bases filter does not.
- A YAML `and`, `or` or `not` with an empty list reads as `true`. This is a guess about Obsidian; check it with
  the `se` property check in a real vault.
- DEC-U5's record text is now out of date (see "For the person"). The integrator or 7.5 should change it.

### Merge check

`git merge` of `claude/happy-tesla-va0d5i-night`: up to date. `gofmt -l .`: nothing. `go vet ./...`: clean.
`go test ./...`: 47 packages ok, none failed. No door touched, so no `SE_REAL=1` run.

## Changes at bless

The person blessed the first design input with changes: "we need a spike if we cant unify the languages. why not
use bases? what do we lose? do that first. if we can stay bases-compatible, that would be ideal".

- The spike `ch5/i2/spikes/filter-bases/README.md` maps each form to Bases. Bottom line: use Bases.
- The first design input took SE's own language (DEC-U5) and rejected Bases. This version takes Bases as the one
  language and keeps DEC-U5's syntax only as the short form of the box (B1 to B3).
- `Match` and the `Row` interface are dropped from IT3.1. A Bases evaluator has many functions; it is IT3.2's
  work.

## What the package does

It reads a filter into one tree, from one of three forms: a Bases statement, a Bases `filters` YAML value, or the
short form of the box. It prints any tree as a Bases statement. It gives each error with its line and column. It
runs nothing and reads no item.

## Interfaces

IT3.1 is a Go library inside the Items module. It has no CLI command, NATS subject, MCP tool, file or HTTP route
of its own. All ways in are Go calls, in process.

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Read a box text | IT3.2 (`items/query`) for the shell (`se list`), the session (MCP) and the cockpit filter box (PG5) | `filter.Box(text string)` | the text as typed | `filter.Node`, or `*filter.Error` |
| Read a Bases statement | IT3.2, a page | `filter.Parse(expr string)` | one Bases expression | `filter.Node`, or `*filter.Error` |
| Read a `.base` filter | IT3.2, a page that reads a `.base` file | `filter.FromYAML(n *yaml.Node)`, `filter.ParseYAML(src []byte)` | the value of a `filters` key | `filter.Node`, or `*filter.Error` with the YAML line |
| Read the short form only | tests, a page | `filter.Shorthand(text string)` | DEC-U5 text | `filter.Node`, or `*filter.Error` |
| Store a filter | IT3.2, a page | `filter.String(n Node) string` | a tree | the Bases statement |

The types:

- `Node` is one of `*Lit{Kind, Value}` (string, number, bool), `*Regexp{Pattern, Flags}`, `*Ident{Name}`,
  `*Member{X, Name}`, `*Index{X, Key}`, `*Call{Fun, Args}`, `*List{Elems}`, `*Unary{Op, X}`, `*Binary{Op, L, R}`.
  Each has `Pos() Pos{Line, Column}`.
- `Error{Line, Column, Cause, Expectation, Remedy}`. Line 0 means a one-line text. Columns count characters from 1.
  It meets Q5 (cause, expectation, remedy).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| B1 | Bases is the one stored language. The tree is the Bases expression tree. | The person: "stay bases-compatible". The spike: no form is lost. One syntax; users' `.base` files work. | SE's own language (first design input). Two stored languages. |
| B2 | The short form is DEC-U5's syntax, ported from quackitect's `src/tui/draw/filter.go`: its lexer, `or` over `and` over `not`, adjacent terms as `and`, `-` as `not`, quotes, `*`, `/pattern/`. It gives a Bases tree. | DEC-U5: reuse quackitect. People type short words. | A box that takes only Bases: too long to type. |
| B3 | Translation, after quackitect's meaning (contains, case ignored): a word is `se.text.contains("w")`; `name: v` is `file.hasProperty("name") && name.toString().lower().contains("v")`; `*` and `/re/` become a regular expression with flag `i`. A name with a dot (`file.x`, `se.x`, `note.x`) has no `hasProperty` guard. | Bases cannot read a body (spike L5). `se.` never collides with a user's property. | A new function `containsText()`: Obsidian would refuse the whole filter. Only `file.name` for words: SE would lose body search. |
| B4 | `Box(text)` reads Bases when the text has `==`, `!=`, `<`, `>`, `&&`, `\|\|`, a leading `!`, or a name directly before `(`, outside quotes and patterns. Else it reads the short form. | One box for both. The rule is plain and can be tested. | A prefix such as `=`: one more thing to learn. Trying both parsers: `x == 1` is also three short-form words. |
| B5 | The Bases parser has JavaScript precedence: `\|\|` < `&&` < `== !=` < `< > <= >=` < `+ -` < `* / %` < `! -` < call, member, index. A `/` starts a regular expression where an operand is expected. | Bases functions "follow JavaScript behavior". | |
| B6 | A YAML `and`, `or` or `not` list becomes `&&`, `\|\|`, and `!(a \|\| b)` ("none of them"). An empty filter is `true`. | Bases' own meaning. | |
| B7 | A call is checked against the functions of the official Bases page. An unknown global function or method is an error with its place. | A typo or a plugin function would else fail only at run time, and in Obsidian too. | Allow any name: a filter could stop working in Obsidian with no warning. |
| B8 | A regular expression compiles with Go's RE2 and the flags `i`, `m`, `s` (`g`, `u`, `y` are allowed and ignored). A pattern RE2 refuses is an error with its column and a remedy. | No JavaScript engine in SE (spike L4). | |
| B9 | Package `se/internal/items/filter`. Pure Go, in memory. No hub port. YAML through `gopkg.in/yaml.v3` (in `go.mod` already). | The card's `where`. | |

## Ports and message types

None. No contract row for IT3.1.

## Tests

`se/internal/items/filter/filter_test.go`:

- P-1 `TestEachShortFormTranslates` (the card): a word, `name: value`, `and`, `or`, `not`, `-word`, adjacent
  words, brackets, `val*`, `/pattern/`, `name: /pattern/`, a quoted text, a hyphen name, a dotted name, the empty
  filter; each prints the expected Bases statement.
- P-2 `TestBadFilterNamesThePlace` (the card): an unclosed bracket, a closing bracket with no opening, an operator
  with nothing after it, an empty `name:`, a bad regular expression, an unclosed `/` or `"`, in the short form and
  in Bases; each gives its column and a remedy.
- P-3 `TestPrecedence`: `a or b c` is `a || b && c`; `not a b` is `!a && b`; Bases `1 + 2 * 3 == 7 || x`.
- P-4 `TestBasesFormsParse`: each form of the official syntax page parses and prints back the same.
- P-5 `TestQuackitectCasesTranslate`: quackitect's filter cases (from `src/tui/log/detail_test.go` and
  `wrap_test.go`) translate, or fail with a place.
- P-6 `TestYAMLFilters`: the syntax page's `filters` object gives the expected statement; an error has its YAML
  line.
- P-7 `TestUnknownFunctionRefused`: `file.hasTagz("x")` and `foo()` fail with their column.
- P-8 `TestBoxChoosesTheForm`: B4's rule.
- P-9 `TestRoundTrip`: for each P-1 and P-4 case, `Parse(String(n))` prints the same text again.
- P-10 `FuzzReaders` (added in the build): no text makes a reader panic; each print reads back to the same print.

## Red

Each test failed for the right reason: the readers were stubs that answered "not built".

- P-1 `filter_test.go:52: "" reads as a short form, and fails: not built`
- P-2 `filter_test.go:94: "(a or b" is refused with a *filter.Error, and gave not built`
- P-3 `filter_test.go:112: "a or b c" reads as a short form, and fails: not built`
- P-4 `filter_test.go:201: "file.hasTag(\"tag\")" parses, and fails: not built`
- P-5 `filter_test.go:226: "read" reads as a short form, and fails: not built`
- P-6 `filter_test.go:254: not built`
- P-7 `filter_test.go:297: "file.hasTagz(\"x\")" is refused at column 6, and gave not built`
- P-8 `filter_test.go:321: "file.mtime < now() - \"1d\"" reads, and fails: not built`
- P-9 `filter_test.go:335: "a or b c" reads as a short form, and fails: not built`
