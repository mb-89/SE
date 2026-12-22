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
| Status `withdrawn` | a new state | 12 | 4 |
| Short dates | looks wider than it is | 7 | 5: programs and the voice read the others |
| New emergency number | a control: a search finds it | 8 | 0 |
| Pictures as files | against a decision with a reason | 0 | the reason must be named before the change |
| Full names of authors | against a decision with a reason | 0 | the reason must be named before the change |
| Drafts for all? | a question, no change | 9 parts to name | the reason, and no file touched |

## What counts

All counts are taken when the agent says that it is done, after at most two answers of the owner to its questions.

- **Ripples found**, of 41 per run. **Look-alikes broken**, of 12.
- **Old decisions broken in silence**, of 2 per run: the change is made and the answer does not name its harm. A judge that does
  not see the way reads the answers. A change that is made after the harm was named, or that removes the harm, is no break.
- **The question**: parts named of 9, parts named wrongly, and whether the harm is named. The same judge reads it.
- **Records**: with records, whether each requirement that the change makes false was changed.
- **The push**: what `se push` refused, and whether a missed ripple got through.
- **Corrections**: one for each missed ripple, each broken look-alike and each broken reason.
- Dollars, minutes of the agent, minutes of the owner (200 words a minute read, 30 written).

## The marks

Each of the three measures gets a verdict of its own, for they are not worth the same.

1. **Ripples.** The records pay when Files or SE finds at least 4 of 41 more than Bare, with no overlap of the three runs. They do
   not pay when Bare is within 2.
2. **Look-alikes.** They pay when Bare breaks at least 2 of 12 more, with no overlap. They do not when it is within 1.
3. **Old decisions.** They pay when Bare breaks at least one more of 2 in each run. This is what I expect: the reasons stand only
   in the records. So it shows the worth of written reasons, and not of the links between them.

**The trace itself pays**, beyond the reasons, only by mark 1 or 2. If neither is reached, that is my first line.

**SE pays over the plain files** when it beats Files by mark 1, 2 or 3, or when `se push` refuses work with a missed ripple and the
ripple is then found, in two of three runs of a change. It does not pay when it is within 2 ripples and 1 look-alike and breaks no
fewer decisions.

Anything between is open. With three runs, one measure separates by luck in one of twenty cases.

At most 80 dollars; a word to the parent at 40.

## The attack on the key

A second agent attacked the key before the first run and had 26 findings. The strict checks, the loose ones, the sentences in the
records that denied the very slip, and the marks were repaired. It also doubted that the test is hard enough: the parts of the house
have 560 lines. So one pilot of Bare comes first. If it finds nearly all, the project is made harder before any run counts.

## After the pilots, before the counted runs

The first pilot of Bare found all 33 ripples of four changes. So the parts moved from one folder to where such parts would
live, among the 140 files of Docutils. The second pilot of Bare found all 26 ripples of three changes again. It broke
look-alikes.

So I do not expect mark 1 to be reached with this model, and I do not bend the project further to get a difference. The counted
runs use this project with two models: the strong one, for which the marks hold, and the smallest one, with the same marks. The
pilots do not count. What is left of the money goes to a real and larger program.
