# Requirements that no test can check as they are written

For the walk-over of the requirements. Each sentence in quotes is a proposal. No requirement is changed.

## Streams: F58

SE makes no streams today. The packages of a version are issues, and the flow hands them out. Nothing of this requirement is built.

- In place of a and c: "Two issues that do not wait for each other can be in work at the same time. An issue that waits for others starts only when each of them is merged."
  - Test: the third of three issues waits for the other two. Those two can be claimed together. The third is refused until both are merged.
- In place of b: "SE shows for each version how many of its issues are left, and the day on which they end at the measured pace. It shows the deadline of the person beside it, if there is one."
  - Test: with a given history, the day is the one computed by hand. With no history, SE says that it does not know the day.

The other way: the requirement goes to the backlog until streams are wanted again.

## Teams calls: IF8

Part b has a test now. A mix that lacks one side, or gives it too loud or too low, fails.

Part a says "speech that people can understand". Only a person can judge that. A test can check this sentence beside it:

- "Each tone from 300 to 3,400 Hz comes out of the mix within 1 dB of what went in, as samples of 16 bits." That is the range of a telephone.
  - Test: tones of 300, 1,000 and 3,400 Hz go through the mix. This test is there already.

The demonstration in a real call stays.

## Three zones: Q1

"The same or better quality" and "clearly lower cost" hold no number, so no test can say when they are broken. The runs also cost money. A test can check the count and the rule, but not whether SE wins:

- "After each benchmark run, SE gives the tasks passed, the tokens and the acts of the person, with SE and without it. From them it names one zone."
  - Clear win: at least as many tasks passed, with 80 % of the tokens or less.
  - Clear failure: no more tasks passed, with 150 % of the tokens or more.
  - The middle: all else.
  - Test: records made by hand, one on each side of each limit, give the zone. No run is needed.

The two limits are a guess, for the person to set. Today the benchmark gives the tasks passed, the seconds and the tokens for both. It counts no acts of the person and names no zone.

## Lean code: Q22

No rewrite target names a package now, and the count script is a text in a research note. So nothing says when this is broken. A test can check two sentences:

- "No package holds more production lines than its number in the list of the counts. Whoever needs more raises the number in the same change, with the reason."
  - Test: the count of each package against the list.
- "A change that removes a test names it, with the reason."
  - Test: a change that takes a test away without a word is refused.
