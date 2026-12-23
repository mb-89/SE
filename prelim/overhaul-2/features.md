# Which features go before the contests

**In one line:** 11 features go, and a part of a twelfth. That takes 35,600 of 298,000 lines out of SE: 12,400 of program (10 %), 16,800 of tests (11 %), and
6,400 of data. Nobody was seen using any of them. 14 stay.

Counted at `provisional/dev` 83fe70dd3. "Lines" are program + tests. **The proposal is mine, the word is the owner's.** Each feature goes in one commit of
its own, so each can come back alone.

**How far to trust "used":** I could read SE's own log on one machine (23 December), the commits since 8 December, and 490 issues. All of
them are of people who build SE. Nobody asked a user. So "not seen" is weak.

## Go, the easiest first

**1. The refusals of a program that is gone** (0 + 9,725)
A test table. It compares SE's answers with those of the old program.
Used: by one test. **Lost: nothing.**

**2. Scripts and records of the old plan** (2,444 + 307, and 6,055 of data)
What chapters 4 to 8 of the first build were worked out with.
Used: one check on GitHub still runs `ch6/i2/verify65.py`, and the trace reads some packages there. Both must change first.
Lost: the records stand in the history of Git only.

**3. Moving a project to a newer SE** (660 + 609)
`se new` brings an old project's documents and settings along.
Used: not seen. The owner: "We're not building machinery for stuff that is maybe used twice ever."
Lost: an agent ports old files. **The requirement Q6 still asks for it, so its words must change too.**

**4. Language server** (1,609 + 1,178)
Shows SE's findings inside an editor.
Used: not seen; built on 22 December. Its tests take 56 seconds.
Lost: whoever writes in an editor runs `se check`.

**5. Principles measured by command** (1,085 + 310)
Counts where the code breaks the design principles.
Used: not seen. The new analyzer for pure functions does the most useful part better.
Lost: in an overhaul an agent reads the code for the rest.

**6. Notes in an artifact** (550 + 591)
A second place to keep notes, on claude.ai.
Used: not seen; the notes lie on the machine.
Lost: a note does not travel to another machine by itself.

**7. Risks by command, `se raid`** (646 + 395)
Adds and closes an entry of the list of risks.
Used: not seen; three commits changed the risks, as files.
Lost: a risk is written into its file by hand, as now.

**8. Late ideas by command, `se change`** (793 + 341)
Takes an idea that comes late and says which reviews it opens again.
Used: 16 issues name it, no commit has such a request.
Lost: a late idea becomes a plain issue, and nobody works out what it touches. Story 3.2 loses its commands.

**9. Copy for review with comments** (2,230 + 1,694)
Sends a page to a colleague, who writes comments into it.
Used: not seen. The way back was never connected, so it does not work today.
Lost: a colleague without GitHub cannot comment. **Or finish it: the sweep says that the missing part is small.**

**10. Named values** (899 + 406)
A value is written once, and all documents take it from there.
Used: no file of this project has one.
Lost: a value that stands in several documents is changed by hand. A product with many numbers would miss it.

**11. Benchmark of SE** (1,457 + 1,229)
Runs the same task with and without SE and compares.
Used: once, by hand and outside of this program.
Lost: no numbers of its own on whether SE helps. Each overhaul asks for it (Q1, F55). **The one I am least sure of.**

**12. In part: the smaller review of a late change** (about 480 of program)
After a late change only the change is reviewed, not the whole chapter.
Used: not seen; the flow leads this project. The gate itself and the bless stay.
Lost: after a late change the whole chapter is read and blessed again.

`se config` beside `se cfg` is not on this list: `provisional/one-settings-command` does that already.

## Stay

| Feature | Lines | Why it stays |
|---|---|---|
| Forms and documents by template | 15,919 | The owner builds on it now. The biggest place to write shorter |
| Retro and overhaul | 11,406 | Asked for in this overhaul. Second biggest place |
| Call listener | 3,352 | Built on 23 December, nobody could try it yet. Ask again at the next overhaul |
| Small rules on code | 2,756 | They found faults in this work |
| Pages: frame and view | 2,658 | The forms need it |
| Gates | 2,394 | The gate and the bless |
| Check by breaking the code | 1,590 | It judges the contests, and it found missing tests today |
| Tool files | 1,353 | Built on 23 December, as above |
| Scripts of a session are kept | 1,050 | Used; one fault in it was found by using it |
| Prose rules | 1,043 | Used each day |
| Handover after a compaction | 1,036 | Used at each compaction |
| Editable mode | 978 | Built on 23 December, as above |
| Status bar | 960 | Seen in each session on a computer |
| Process view and documentation | 904 | Built on 23 December, as above |
| Showcase | 105 | The README names it, and it is small |

## The flow tool

Three go, 1,200 of its 49,000 lines. It is small already.

- **Streams and their deadline** (693): says when a stream ends. No deadline is set, and the new Statistics tells the day we arrive.
- **Documents on the page** (323): GitHub shows the same.
- **Estimates** (190): no time at a queue. Nobody compared them with what it took.

Eight stay. The biggest is the runs on API credits (6,029): 20 runs and 7 sweeps used it. **Two I cannot judge:** dictation (219) and swiping (179). Only
the owner knows whether they use them on the phone.

## How they go

1. One agent, one branch, one commit for each number above, in this order. With each: its commands, settings, help, tests, cases, rules and texts.
2. The words of a requirement or a story stay. The commit names each sentence that no longer holds. They come as one list to the owner.
3. A project that uses such a feature must hear it: `se` says for a command that is gone what to do in its place, in one line for all of them.
4. Taking one back is tried once for real, for number 6, before the branch is joined.
5. A full run on both systems at the end. Then the contests start on what is left.
