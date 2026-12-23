# Requirements that no test of SE names

For the walk-over of the requirements. Each sentence in quotes is a proposal. No requirement is changed.

## Streams: F58

The flow tool has all three parts, on `provisional/dev` of se-flow (849726b), not blessed yet. Its file `test/streams.test.js` has a test for each part:

- a: an issue that waits for a gate, or for another iteration, is refused.
- b: a stream ends after its issues left times their measured time, with a deadline and without one. The command writes nothing.
- c: a fast stream waits at a sync point. There, an issue stands after the one of the other stream that it waits for.

So the requirement can be tested as it is written. The trace of SE still says "no test", for it reads no other repository. No new sentence is needed. The person decides one thing: how the trace of SE counts a test that lives in se-flow.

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

No rewrite target names a package now, and the count script of the requirement is a text in a research note. So nothing says when this is broken. A test can check two sentences:

- "No package holds more production lines than its number in the list of the counts. Whoever needs more raises the number in the same change, with the reason."
  - Test: the count of each package against the list. The script `prelim/overhaul-2/count.py` on `provisional/overhaul-2` can make that list.
- "A change that removes a test names it, with the reason."
  - Test: a change that takes a test away without a word is refused.
