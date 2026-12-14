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

- One filter language for every list in the shell, the session and the pages, as DEC-U5 says: words,
  `name: value`, `and`, `or`, `not` (also `-word`), brackets, `*` as a wildcard and `/pattern/` for a regular
  expression. Words side by side mean "and". Case never matters.
- It is quackitect's filter, ported, so it reads the same as there.
- A bad filter is refused with the place of the error, for example "column 14: a bracket opened here is not
  closed".
- Choice: the filter is SE's own language (the record DEC-U5). The night note's idea, Obsidian's Bases filter as
  the language, is not taken. A page can still turn a filter into a Bases filter where it needs one.
- Left out: running a filter over the items (IT3.2).

## What the package does

It parses a filter text into a tree that IT3.2 runs over the index. It gives each error with its place. It runs
nothing and reads no item.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| F1 | Port quackitect's `src/tui/draw/filter.go` (297 lines): its lexer, its parser (`or` over `and` over `not`, brackets, adjacent terms as `and`, `-` as `not`), KQL's `*`, Lucene's `/pattern/`, case-insensitive matching. | DEC-U5: quackitect's filter, reuse. The brief: port, do not reinvent. | A new grammar. Obsidian Bases' filter grammar (night direction note): it is "agreed in principle", not a record; DEC-U5 is the record. |
| F2 | Package `se/internal/items/filter`: `Parse(text) (*Filter, error)`. The tree is exported (`And`, `Or`, `Not`, `Term{Field, Value, Wild, Regexp}`) so IT3.2 and a page can walk it. A `Match(row)` over an interface `Row{Text() string; Field(name) ([]string, bool)}` is ported too. | IT3.2 runs it over the index; a page may turn the tree into a Bases filter. A field may hold a list (links, tags). | Only `Match`: a page could not translate it. |
| F3 | An error is `*filter.Error{Column, Cause, Expectation, Remedy}`, with the column counted in characters from 1. It meets Q5. Cases: an unclosed bracket (the column of the bracket), a closing bracket with no opening, an operator with nothing after it, an empty `name:`, a regular expression that does not compile (its column and Go's message), an unclosed `/` or `"`. | The card: a bad filter names the place of the error. | quackitect's "cannot read %q": no place. |
| F4 | quackitect's `ErrIncomplete` (a half-typed filter in its TUI) is not ported. | No SE list filters while a person types. | |
| F5 | Quoted text `"two words"` is one word, as in KQL. A field name is letters, digits, `-`, `_` and `.`. | quackitect has it; titles have spaces. | |
| F6 | The empty filter matches everything. | quackitect's rule; `se list` with no filter lists all. | |
| F7 | No hub port. Pure Go, in memory. | The parse is a function; `items/query` is IT3.2. | |

## Ports and message types

None. No contract row for IT3.1.

## Tests

`se/internal/items/filter/filter_test.go`:

- P-1 `TestEachFormParses` (the card): a word, `name: value`, `and`, `or`, `not`, `-word`, adjacent words, brackets,
  `val*`, `/pattern/`, `name: /pattern/`, a quoted text; each gives the expected tree.
- P-2 `TestBadFilterNamesThePlace` (the card): each case of F3 gives its column and a remedy.
- P-3 `TestPrecedence`: `a or b c` is `a or (b and c)`; `not a b` is `(not a) and b`.
- P-4 `TestMatchCases`: case-insensitive matching, wildcards, a list field, a missing field.
- P-5 quackitect's filter tests, ported, pass unchanged in meaning.
