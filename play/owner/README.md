# The day of the owner in a chat

Two players talk to each other: one is the owner, who reads no code and has little time, the other is the SE agent. Each sees only what they would really see.
The owner's day has six parts: go on with the work, two designs, one setting, one release that a red test stops, one question on yesterday, goodbye.

1. `sh play/owner/setup.sh k` from the top makes the rig `/tmp/se-day-k` with the SE of this checkout.
2. Start two fresh agents at the same time. One reads `/tmp/se-day-k/AGENT.md`, the other `/tmp/se-day-k/OWNER.md`, and nothing else.
3. `python3 -I play/owner/count.py k` counts from the log of the chat. The two write what they think into `runs/`.

| Head of dev | Messages of the owner | Words of the owner | Answers of the agent | Words of the agent | Longest answer | Foreign terms | Questions to the owner | of these needless | Calls of SE over 5 s |
|---|---|---|---|---|---|---|---|---|---|
| 332fcf34e | 13 | 281 | 13 | 1292 | 194 | 20 | 5, and 5 more acts asked for | 1, and 3 needless acts | 1 |
| b14e51125 (owner-texts) | 14 | 337 | 14 | 1542 | 252 | 18 | 5, and 5 more acts asked for | 4, and 1 needless act | 2 |
| 2af93f6e3 (old text), first day | 14 | 346 | 14 | 1188 | 152 | 10 | 4 | 2 | |
| 2af93f6e3 (old text), second day | 12 | 314 | 12 | 1187 | 154 | 19 | 5 | 2 | |
| 79ca8db3c (new text), first day | 17 | 362 | 17 | 1391 | 128 | 9 | 6 | 2 | |
| 79ca8db3c (new text), second day | 14 | 335 | 14 | 1306 | 153 | 15 | 2 | 1 | |

One day for each head: a difference of some words or questions means nothing yet. In the second day the owner sent the next words five times without a look at
the answer before, and a new issue of the flow never came into being, which made the answer on the release longer.

The last four days ran at the same time, with the same briefs. The new text of the agent has 2,971 words, the old one 3,550. They show no difference that
is more than chance: 85 and 99 words for an answer with the old text, 82 and 93 with the new one. So the shorter text costs nothing, and it does not cure long answers.
In all four days the owner was annoyed by the same two things: a yes in the chat counts for nothing, and a setting needs a pasted line.

A needless question or act is one that the agent could have found out or done itself, or that nobody needs. Which ones they are is a judgment, not a count.

## What the stand-in cannot show

The status bar: a session without it introduces SE twice at its start. The time that a real model thinks. The owner's presses on the page. And the owner is a player: a real one may
stop earlier, or say more.
