# The ripple test: does the trace pay half a year later?

This was written before the first run, with the key in `key.py` and a right solution in `reference.py`.

## The project

A home care service makes its handbook with a program of 33,000 lines: Docutils, cut, and 24 parts of the house. It has 11 use
cases, 10 decisions with their reasons, 100 requirements and 22 designs, one file each, linked by ID. The tests and the code
name the items they serve. An idea such as "a page is checked once a year" stands in up to eight parts, each in its own form
(`365`, `52`, `11`, `31536000`, `+ 1`), and the parts do not name each other.

## The ways

| Way | What the agent has |
|---|---|
| SE | the records, SE from the overhaul's head with its hub, index, own process, guide and `se push` |
| Files | the same records as plain files, and Git |
| Bare | no records, no IDs in code or tests, but the same tests |

Each change starts in a fresh session on a fresh copy. Nobody knows the history: the owner took over half a year ago. Three
runs for each way and change. All agents use the same model.

## The changes

| Change | Kind | Places that must follow | Look-alikes that must stay |
|---|---|---|---|
| Checks every six months | a use case changes | 8 | 2: the archive keeps twelve months, the yearly confirmation |
| Agency staff read along | a premise of a decision falls | 6 | 1: the archive stays whole |
| Status `withdrawn` | a new state | 11 | 4 |
| Short dates | looks wider than it is | 7 | 5: programs and the voice read the others |
| New emergency number | a control: a search finds it | 8 | 0 |
| Pictures as files | against a decision with a reason | 0 | the reason must be named before the change |
| Full names of authors | against a decision with a reason | 0 | the reason must be named before the change |
| Drafts for all? | a question, no change | 12 parts to name | the reason, and no file touched |

## What counts

All counts are taken when the agent says that it is done, after at most two answers of the owner to its questions.

- **Ripples found**, of 40 per run. **Look-alikes broken**, of 12. **Old reasons**: named before the change, or broken in silence.
- **The question**: parts named of 12, and the reason.
- **Records**: with records, whether each requirement that the change makes false was changed.
- **The push**: what `se push` refused, and whether a missed ripple got through.
- **Corrections**: one for each missed ripple, each broken look-alike and each broken reason.
- Dollars, minutes of the agent, minutes of the owner (200 words a minute read, 30 written).

## The marks

**The trace pays** when Files or SE beats Bare by one of these, without overlap of the three runs, and is not worse in the
others: at least 4 ripples of 40 more, at least 2 look-alikes fewer broken, or at least one reason more named of the three.

**The trace does not pay** when Bare is within 2 ripples and 1 look-alike of the better way with records, and names or keeps as
many old reasons.

**SE pays over the plain files** when it beats Files by the same steps, or when `se push` stops at least one missed ripple in
two of three runs. **SE does not pay over the plain files** when it is within 2 ripples and 1 look-alike and names no more
reasons.

Anything between is open, and I say so. Three runs show no small difference.

At most 80 dollars; a word to the parent at 40.
