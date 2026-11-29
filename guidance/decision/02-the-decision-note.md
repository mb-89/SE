---
name: decision-the-decision-note
description: 'decision: The decision note.'
---

## The decision note

One Obsidian Markdown note per decision. Its reader must understand the problem before they see
any option, so every note answers, in this order: what is the situation today, what is wrong with
it, how others solve it, and which solutions there are.

- **Frontmatter:** `obs: {bless: pending}` when a person must bless the decision; no frontmatter
  when the note is only a record of a decision the agent took itself.
- **The heading:** `# <the decision>`, the question in a few words.
- **People:** name people only by their role, never by name; names are private data
  ([pub-008](../rules/pub/pub-008.md)).
- **`## Current situation`:** what exists today and who uses it, in plain technical English,
  with no stock first sentence: the note opens on the situation itself (`deck.py build` refuses a
  chapter that opens with one of its `STOCK_OPENINGS`). The person: "Just write the current
  situation in simple technical English. As goes for everything."
- **Plain technical English throughout:** every section says what it means in the words an
  engineer outside SE would use; a term of SE's own is explained where it first appears, or
  replaced.
- **`## The problem`:** what is wrong with it, and what shows it: a failure, a measurement, the
  person's words.
- **`## What others do`:** how the rest of the world solves the same problem: at least two outside
  tools, products or conventions, each with what it does and a concrete example the person can
  follow. The person asks for it in every design decision: "Again, check the outside world. Is
  there something similar like this already present? Can we reuse something?"
  - The section is factual. It names a tool only as an example, never as something the project
    uses; where the project does not use it, nothing implies that it does.
  - No option refers to the outside tools or says which of them it borrows from, the recommended
    one least of all: each option says what it is in its own words.
- **The `pugh` fence**, the matrix and its checklist. Its fields, marks and letters are obs's
  contract, owned by obs's capability note `spec/capabilities/pugh-decisions.md` and its input
  model's section "Pugh decision figures" in `spec/design_input/input-model.md`, both in obs, the
  repository beside SE's (`.se/modules/obs/` in a checkout that pins it). SE asks of it:
  - `context` and `concern`: the situation and the concern the decision answers, for its
    one-sentence summary, the verdict.
    - The verdict names only the chosen option: "In the context of …, facing …, we decided for
      A · Deck, to achieve …, accepting …", never the options left out, since deciding for one
      already decides against the rest.
    - obs's Pugh figure writes it; until obs follows, it still adds "and against" the others.
  - The criteria are weighted before any option is marked.
  - Effort to build or move is a criterion only where it is exceptional; ordinary work to build
    the better system is no criterion
    ([dec-006](../rules/dec/dec-006.md)).
  - "Keep what we have" is an option whenever something exists. The datum is what exists today
    wherever something exists, never an option not yet built; every other option is marked
    against it. Only where nothing exists is the datum the strongest rival
    ([dec-003](../rules/dec/dec-003.md)).
  - Every option says what it is and its own wins and losses.
  - No option's text names another option, by its key, short name or letter: each says only what
    it is, and the matrix alone compares them. The person: "Don't mention the ones that we didn't
    decide for. We only mention the ones we decide for."
  - Every option carries `success`, its success criterion
    ([dec-010](../rules/dec/dec-010.md)).
  - Every mark carries its reason, `{mark, because}`; the datum's marks, against itself, need none.
  - Every option carries `short`, its short name: one word where possible, at most five. The
    field is obs's, owned by obs's `spec/capabilities/pugh-decisions.md`.
  - `chosen` only where the decider prefers an option the matrix does not pick
    ([your own decisions](05-your-own-decisions.md)).
  - The checklist is [the checklist](04-the-checklist.md), one entry per item; an item about particular
    options names the letters of those it fails.

Nothing else goes before the fence: its options are the list of solutions the reader expands.
Any longer material goes in `##` sections after it, which obs shows as tabs.

`<se>/scripts/deck.py build` refuses a decision note without the three sections, in order, before
its fence, so the deck shows them above the options. It warns of an option without `success`, a
mark without `because`, or an option whose text names another's key or short name.

The aim is no failed item: a failed item's answer says what would fix it. The worked example is a
deck of two independent pages, [how decisions reach the person](../../docs/decision-deck.md) and
[whether a deck still listens](../../docs/deck-state.md), whose manifest lists one note each:

```markdown
---
title: Decisions
---

- [[decision-deck|How decisions reach the person]]
- [[deck-state|Whether a deck still listens]]
```

