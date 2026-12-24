# The story of an issue: what you see before you bless

> [!bluf]
> The first screen shows you the agent's own choices, and it never says what your yes does. The rules already ask for
> the story first (RULES.md, "The cockpit holds only what needs the person"). No check holds them, and the cockpit
> shows each choice of an agent by design.
>
> Change: each issue opens with four lines: **Today**, **After**, **Your yes**, **You decide**. Only a real decision
> stands below them. A hand-in without these lines is refused.
>
> **Your decision in the retro:** do the agent's own choices leave the first screen, one tap away? I recommend yes. The
> price: your remarks on such choices changed the plans of CK2.2 (#2524) and WQ5.6 (#2597). So a choice about what you
> see or do becomes a question to you.

## What is missing

Measured on the first screens of 15 issues, at the size of a phone:

| What you see | Measured |
| --- | --- |
| Points to answer | 66 |
| Points that their own issue marks as a decision | 4 |
| Points that are the agent's own choices | 51 |
| Screens that say what your yes does | 0 |
| Screens with the story above the points | 0; it stands below them, after up to 421 words |

In one morning you gave 13 answers on 9 issues. Six of them, on
4 issues, say "I do not understand" or "this is not for me".

- **Titles name a topic, not an effect:** "Tools first", "Test branch".
- **A point shows the question of the template, and no answer.** MOD1.11 (#2759) shows "Which tool did you wish for, and
  where does it belong?" with a Bless button.
- **An answer of yours is lost to view.** What you blessed stands there again, and the reply to your question is folded.
- **A hand-in that changes nothing comes to you by rule.** So did MOD1.9 (#2757). Your remark at its yes then sent it
  back to a worker, though it asked for no change.
- **Nobody looks whether the work is still wanted.** The installer of MOD1.11 was taken out of `provisional/dev` two days
  before you were asked about it: one `RUNME` replaces it.

## What the first screen says

| Line | Says | Who writes it |
| --- | --- | --- |
| Title | The effect, in words you use | the agent |
| Today | What is wrong for you now | the agent |
| After | What you get; "Planned" while there is no plan yet | the agent; it replaces the field `noticed` |
| Your yes | "An agent builds it, and you see the result", or "it goes into `main`" | the tool, from the state |
| You decide | Each question, my advice, and what follows from yes and from no; else "nothing more" | the agent |
| Since your answer | Each remark of yours, and what became of it | the agent |

For PS3.4 (#2511) you read today: "Tools first. 20% green, 80% yellow, 0% red. CH8: The test of tag pushes sets
`git.push-dev` to `off`." You would read this. The other four stand in `story-of-an-issue-texts.md`.

> **SE refuses an agent's push past the checks.**
>
> - **Today:** an agent can push straight to `main` with Git. SE only warns, and the push goes through unchecked.
> - **After:** SE refuses that push and tells the agent to use `se push`, which checks first. An agent may still push its
>   work branch, and your own pushes stay as they are. A project can turn it back into a warning.
> - **Your yes:** puts it into SE. Projects get it with the next release.
> - **You decide:** nothing more. The agent decided 4 details.

A point that does not belong to **After** has no place on the screen. That is how a point explains itself.

**Out of your sight, one tap away:**

- the percentages
- the agent's own choices, and what you blessed already
- the rows of the template and the field report
- points that wait for another issue

**Never sent to you:** a hand-in that changes nothing and has green checks. It closes by the rule.

## What holds it

The template and the page are in se-flow, so its session builds this. The checks run at the hand-in:

1. **Refused:** a missing line, or a sentence of more than 25 words.
2. **Refused:** a file, a test, a code name or an ID of a point in the four lines. A command that you type is allowed.
3. **Refused:** a question to you without advice, or without what follows from yes and from no.
4. **Refused:** a remark of your last answer that no line takes up.
5. **Retold:** a second agent looks at some designs today. It then also reads the first screen of each hand-in alone, and
   writes what changes for you and what your yes does. Where that differs from the issue, the worker
   gets it back. It also compares the work with the newest base, which would have caught MOD1.11.
6. **Kept:** a remark at your yes no longer takes the yes back. A question gets its answer; only a change goes back.

No program can check that the story is true or that a choice was rightly kept from you. Step 5 covers it in part, and
costs one short agent run for each hand-in.

## Played: before and after

Two fresh agents played you with the five screens of today, and two others with the new ones. The key was written first.

| What the reader could say | Today | New |
| --- | --- | --- |
| What changes for me | 8 of 10 | 10 of 10 |
| What my yes does | 0 of 10 | 10 of 10 |
| What the points are for, and which are mine | 5 of 10 | 10 of 10 |

Read this with care: I wrote the new texts and I judged the answers. An agent also reads better than a person in a hurry.
Both readers of today's screens found MOD1.11 the hardest.

Both readers of the new ones found CK2.2 the hardest, for it holds two changes, and its title named one. They also asked:

- Does the refusal of PS3.4 (#2511) also stop me?
- Must I bless PG2.1 (#2558) again?
- Is "After" in MOD1.11 done, or only planned?

The texts in `story-of-an-issue-texts.md` answer all of these. This last repair was not played again.

## Not checked

- Nothing of this is built. The new screens were read as text, not on the page of the cockpit.
- The 15 issues are the five named for this job and ten others, chosen by hand from 117 that wait.
- One point of WQ5.6 needs your eye most: when an agent may renew your yes. Both readers of today's screen took it as
  yours, and on the new screen it stands under "Since your answer".
