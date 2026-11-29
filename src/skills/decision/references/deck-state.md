---
obs: {bless: pending}
---

# Whether a deck still listens

## Current situation

Today a published deck looks the same from its first publish to long after its answers were
recorded. SE watches each deck it publishes for the person's Send, and a host lets one session
watch only a few pages at once. Whatever is decided here applies to every page that collects
answers, not to one deck.

## The problem

The person cannot tell a deck that still listens from one already decided, and decided decks keep
their watches until the host's limit is reached. In the person's words: "a decision deck should
just show that it's not watched anymore".

## What others do

- **Closed issues and pull requests**: a tracker marks each one open or closed, and a closed one
  says so above its thread. For example, a GitHub issue shows a "Closed" badge and its comment box
  says that the conversation is closed.
- **Survey tools**: a form is open until its owner closes it, and a closed form says that it no
  longer accepts answers. For example, a Google Form shows "This form is no longer accepting
  responses".
- **Mailing lists**: an archived list keeps its messages readable and refuses new posts. For
  example, a list's archive page reads "This list is archived".

```pugh
context: a person who answers SE's decision decks
concern: how a deck shows whether its answers still reach anyone
criteria:
  - {key: honest, label: The person knows whether Send reaches anyone, weight: 3, better: higher, kind: judged}
  - {key: watches, label: Decided decks hold no watch, weight: 2, better: higher, kind: judged}
  - {key: record, label: The answers stay readable, weight: 2, better: higher, kind: judged}
datum: {prefer: [same]}
candidates:
  - key: state
    label: An open or closed deck
    short: Stated
    what: The deck carries its state; every page shows it, and a closed deck shows its recorded answers and sends nothing.
    marks:
      honest: {mark: 1, because: every page says whether Send reaches anyone}
      watches: {mark: 1, because: SE stops watching a deck once it closes it}
      record: {mark: 0, because: the recorded answers stay on the pages as today}
    wins: The person sees at a glance which decks wait for them; decided decks free their watches.
    losses: SE republishes each deck once more when it is done.
    success: No closed deck holds a watch, and no answer is sent from a closed deck.
  - key: same
    label: Every deck looks the same (keep what we have)
    short: Same
    what: A deck looks the same before and after its answers are recorded.
    marks: {honest: 0, watches: 0, record: 0}
    wins: Nothing to build or republish.
    losses: The person cannot tell a decided deck from an open one; watches run out.
    success: The person never sends answers to a deck nobody watches.
  - key: delete
    label: Delete a decided deck
    short: Deleted
    what: SE deletes a deck once its decisions are recorded.
    marks:
      honest: {mark: 1, because: no page is left that could take answers}
      watches: {mark: 1, because: a deleted deck holds no watch}
      record: {mark: -1, because: the answered page and its link are gone}
    wins: No decided deck is left to confuse anyone.
    losses: The person loses the page with their answers, and every link to it breaks.
    success: Every recorded decision is kept elsewhere before its deck goes.
checklist:
  - item: Class or case
    answer: A case of how any page that collects answers shows that it still collects them; decided for every deck.
    pass: true
  - item: Is the problem real
    answer: The person's words and the decks that stayed watched after their answers were recorded until the host's limit was reached; trackers, survey tools and mailing lists each close what is done, so the problem is a known one.
    pass: true
  - item: Keep what we have
    answer: B is what we have, so it is the datum, and every option is marked against it.
    pass: true
  - item: A named loser
    answer: B loses on honesty and on watches; C loses the record and every link to the deck.
    pass: true
  - item: Fair criteria
    answer: Each criterion names its benefit once; honesty is what the person sees, watches what the host spends, and the record what stays readable; weights were set before the marks.
    pass: true
  - item: Right before cheap
    answer: No criterion weighs the cost to build A, a state in the deck's data and one republish, since that effort is ordinary work; A wins on honesty and watches.
    pass: true
  - item: What if
    answer: B wins only where a host gives unlimited watches and the person never opens an old deck; C beats A only where the record counts for nothing, so C has no world of its own.
    pass: true
  - item: Undo cost
    answer: Easy to reverse; a closed deck is rebuilt open with one command.
    pass: true
  - item: Consistency
    answer: C contradicts "the skill's output is the answered artifact", the decision's record; A keeps it.
    pass: false
    options: [C]
```
