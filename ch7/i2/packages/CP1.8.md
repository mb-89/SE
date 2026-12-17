---
id: CP1.8
title: Board says bless for a design output
group: CP1
kind: fix
serves: [DEC-U89]
in: [CP1.7]
where: [board-export/work.md]
estimate_min: 15
---
# CP1.8 Board says bless for a design output

Outcome: the board uses the cockpit's word for the person's yes: the person blesses. A reader of the board meets no
second word for the same act.

Bottom line: three places in `board-export/work.md` say "accept" for the person's yes. They become "bless". The
other eighteen uses of "accept" mean something else (a test kind, a risk status, "acceptable") and stay.

## For the person

1. **The three changes:**
   - F22 e: "when a person accepts a proposed tool" becomes "when a person blesses a proposed tool".
   - Chapter 7, line 7.3: "a review accepts the output, and SE merges it" becomes "the person blesses the output, and SE merges it".
   - Step model 7.3, "Why the step pays": "the person accepts what touches the product" becomes "the person
     blesses what touches the product".
2. **What stays, and why:** "acceptance test" (a kind of test, ch6), "Accepted" as the status of a risk, debt or
   assumption in the RAID table (a decision about a risk, not a yes to an item), and "acceptable cost". Rejected:
   change every "accept"; it would rename the acceptance tests of chapter 6, which the brief does not allow.
3. **7.3's "a review":** today the person blesses, or the integrator under the person's delegation. "The person
   blesses" names who owns the act; the delegation is the person's.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| W1 | Change "accept" only where it is the person's yes to an item: F22 e, the 7.3 line of chapter 7, and step model 7.3's "Why the step pays". | DEC-U89: one word for yes, bless. The card: "no accept for the person's yes". | Change all 21: renames test kinds and RAID states. |
| W2 | Keep every other text of the file unchanged, the line breaks included. | The card: "Keep every other text". | A wider edit of the steps. |

## Interfaces

None: one Markdown file, read by people and agents.

## Tests

- T1 (card): `grep -n "accept" board-export/work.md` shows no use for the person's yes. A small check in
  `tools/test_cards.py` lists the allowed uses ("acceptance test", "accepted" in the RAID status, "acceptable") and
  fails on any other.
- T2: `git diff --stat` shows three changed lines in `board-export/work.md` and no other file except the check.

## Open

- None.

## Red

`python3 -m unittest tools.test_cards.BoardWords` on the old board: it fails on lines 344, 482 and 910
("accepts", three times).

## Design output

### For the person

1. The board says "bless" in the three places where it meant the person's yes: F22 e, the 7.3 line of chapter 7,
   and step model 7.3's "Why the step pays".
2. "acceptance test", "accepted" (risks, debts, assumptions, decisions) and "acceptable" stay.
3. A check in `tools/test_cards.py` fails on any other form of "accept" in the board.

### What was built

- `board-export/work.md`: three lines, as W1 says. No other text changed.
- `tools/test_cards.py`: `BoardWords.test_no_accept_for_the_persons_yes`. It allows the words "acceptance",
  "accepted" and "acceptable", and fails on "accept", "accepts" or any other form.

### Differences from the design input

- The check allows "accepted" in every place, not only in the RAID status column. "Accepted" also stands in the
  "Why" of decisions (DEC19, DEC21, DEC22) and in risk text ("accepted while no Windows machine…"). Each is a
  decision about a risk or a proposal, not the person's yes to an item.

### Findings

- None.

### Decided without a person

- The check works on word forms, not on table columns. That is simpler, and it catches a new "accepts" anywhere.

### Time

estimate_min: 15 (my guess at design time). I did not measure the time.
