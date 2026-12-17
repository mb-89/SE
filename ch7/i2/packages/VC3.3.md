---
id: VC3.3
title: Repository and issues kept apart
group: VC3
kind: tool
serves: [IF6.c, IF6.e]
in: [VC3.1]
do: "Check that the repository reads without the issues."
out: reference check
where: [se/internal/checks/issuerefs/]
test: "a repository document that needs an issue to make sense is a warning"
estimate_min: 75
---
# VC3.3 Repository and issues kept apart

Outcome: the person and agents can trust that every document in the repository can be read and understood with
no access to the issues; a document that leans on an issue for its meaning shows up as a warning.

## For the person

1. A new check reads every Markdown file of the repository and warns where a sentence needs an issue to make
   sense. The issues are a view of the plan (IF6.b); the repository must stand alone, also with no remote.
2. "Needs an issue" means one of two things: the sentence sends the reader to the issue ("see #12", "as discussed
   in #12", "details in <issue link>"), or the sentence says nothing once the reference is taken out (a bare
   "#12", a table cell with only a link).
3. A reference beside a full statement is fine: "Values now live in memory (#2649)." The reference is a pointer,
   not the content.
4. Severity is warning: it never blocks a dev push, only a release push (CK1.2's rules). Rejected: error, because
   the rule is a text heuristic and will have false hits.
5. Risk: false hits on `#` followed by digits that are no issue ("step #3"). The remedy text says how to write it
   without `#`.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | An issue reference is: `#<digits>` not after a letter or digit, `<owner>/<repo>#<digits>`, `GH-<digits>`, or a URL of the forge with `/issues/<n>` or `/pull/<n>`. Code spans, fenced code and front matter are skipped. | What GitHub turns into an issue link, and the URL forms. Code is quoted, not prose. | Only URLs: misses the common `#12`. |
| R2 | Rule `issuerefs.defers`: a reference right after a deferral phrase (`see`, `cf.`, `per`, `as in`, `as discussed in`, `details in`, `described in`, `from`, `tracked in`), within the same sentence. | The sentence sends the reader away for its content. A short fixed list, in English (prose is ASD-STE100). | A language model judge: not in a check (no network in a check). |
| R3 | Rule `issuerefs.bare`: a sentence, list item or table cell with fewer than three words once its references are removed. | Nothing is left to read without the issue. | A word count over the whole paragraph: misses a bare list item. |
| R4 | Both rules are warnings with the four parts: cause (the sentence and the reference), expectation ("the repository reads without the issues", IF6), remedy ("say what the issue says in the sentence; keep the reference only as a pointer"), link `se help issuerefs`. One finding per sentence, id `<rule>@<path>:<line>`. | CK1.1's shape (Q5). | |
| R5 | Scope: tracked Markdown files of the working tree, through the files port. Excluded: none by name. A file that wants a reference can rephrase. | DEC-U52: no list of old exceptions. | An exclude list for changelogs: a list that only grows. |
| R6 | The package `checks/issuerefs` gives `Check(path string, data []byte) []msg.Finding`; the checks element runs it with the other rules on changed files and writes `findings/checks` (CK1.5's path once built). | Like `brokenLinks`: a pure function per file. | A separate command: one more thing to run. |
| R7 | The check reads no issue and calls no forge. | IF6.c: it works with no remote and no token. | Check that the issue exists: needs the network. |

## Interfaces

- **Checks → issuerefs (new Go call).** Who: the checks element, on the files of a push or a full run. Through:
  `issuerefs.Check(path, data) []msg.Finding`.
- **Checks → hub (unchanged).** Through: the value `findings/checks`, message `finding` with rules
  `issuerefs.defers` and `issuerefs.bare`, severity `warning`.
- **Person or agent.** Through: `se findings` and the status band, as for every finding; `se help issuerefs`
  explains the rule.

## Tests

In memory, files as byte slices.

- I-T1 `a repository document that needs an issue to make sense is a warning` (card): "See #12 for the rule." gives
  one `issuerefs.defers` warning at its line.
- I-T2 `a bare reference is a warning`: a list item "- #12" and a table cell with only an issue URL give
  `issuerefs.bare`.
- I-T3 `a reference beside a statement passes`: "Values live in memory (#2649)." gives none.
- I-T4 `code is skipped`: `#12` in a code span, a fenced block and front matter gives none.
- I-T5 `no issue: no finding`: "step 3" and a heading anchor link `[x](#setup)` give none.
- I-T6 `each finding has four parts` (Q5): `Check()` of `msg.Finding` passes.
- I-T7 `no network`: the check runs with no forge port at all.
- Inspection (IF6, verification row): run on this repository; the count and three samples go in the design output.

## Open

1. **This repository has many issue references** in `ch7/` (for example "(#2651)" in reports). Most sit beside a
   statement and pass; the others will show as warnings in the first run. I report the count; fixing them is not
   this package's work.
