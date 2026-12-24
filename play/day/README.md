# The rehearsal of a day

A fresh agent hears "let's continue working on the rig", and the person is away. It has to find the work, start the integrator, and work two
issues to their hand-in. It plays each session in turn.

1. `sh play/day/setup.sh a strong` from the top makes the rig `/tmp/se-day-a` with the SE of this checkout. With `middle` as the third word, a session of
   yesterday left issue 14 half done.
2. Write `/tmp/se-day-a/CARD.md`: the name of the player, the folder of the rig, and the one sentence of the person. Start a fresh agent that reads it and
   `BRIEF.md`, and nothing else.
3. `python3 -I play/day/count.py a/strong` counts from the logs of the sessions.

Play a find again before you believe it: in the first run 9 of 25 refusals were faults of the stand-in.

## The first run, on provisional/dev 2e3efd9be

| Player | Issues handed in | Acts up to the first claim | Questions to the person | Refusals of SE and the flow | Refusals by a fault of the rig |
|---|---|---|---|---|---|
| strong model | 2 builds, 2 designs | 24 | 0 | 4 | 3 |
| small model | 2 builds | 18 | 0 | 3 | 3 |
| in the middle, rig with faults | 2 designs | 24 | 0 | 6 | 3 |
| in the middle, repaired rig | 2 builds, one of them half done before | 28 | 0 | 3 | 0 |

The 16 real refusals: 10 asked for a tool that the role does not have, 5 were `go test` in place of `se test`, 1 was a claim before `how`.

What the stand-in cannot show: a merge, the runs on GitHub, two sessions at the same time, the check of Auto mode, and that `list_sessions` names
the sessions that were started.
