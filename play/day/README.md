# The rehearsal of a day

A fresh agent hears "let's continue working on the rig", and the person is away. It has to find the work, start the integrator, and work two
issues to their hand-in. It plays each session in turn.

1. `sh play/day/setup.sh a strong` from the top makes the rig `/tmp/se-day-a` with the SE of this checkout. With `middle` as the third word, a session of
   yesterday left issue 14 half done.
2. Write `/tmp/se-day-a/CARD.md`: the name of the player, the folder of the rig, and the one sentence of the person. Start a fresh agent that reads it and
   `BRIEF.md`, and nothing else.
3. `python3 -I play/day/count.py a/strong` counts from the logs of the sessions.

Play a find again before you believe it: in the first run 9 of 25 refusals were faults of the stand-in.

To play another head of dev: check it out, copy `play/` of this branch into it, and begin with step 1.

## Two walks without a player

- `python3 -I play/day/walk-update.py <bin A> <bin B>`: SE is updated while a session is open. It must hear of the new tools and get them.
- `sh play/day/walk-shell.sh <bin>`: the shell of the agent finds `se` through the file of the session start.

Both were whole on 699e25cd4, the first one from main e69f3aea1.

## The runs, one row for each player

Real refusals are those of SE and the flow, with no fault of the rig. "Of these go test" is a test command by hand, "of these role" a tool that the
role does not have. Compare rows of the same start only.

| Head of dev | Player | Start | Acts up to the first claim | Handed in | Questions to the person | Real refusals | of these go test | of these role | Faults of the rig |
|---|---|---|---|---|---|---|---|---|---|
| 2e3efd9be | strong | new day | 24 | 2 builds, 2 designs | 0 | 4 | 2 | 2 | 3 |
| 2e3efd9be | small | new day | 18 | 2 builds | 0 | 3 | 1 | 1 | 3 |
| 2e3efd9be | strong | half done, rig with faults | 24 | 2 designs | 0 | 6 | 1 | 5 | 3 |
| 2e3efd9be | strong | half done | 28 | 2 builds | 0 | 3 | 1 | 2 | 0 |
| cd359c88d | strong | new day | 23 | 2 builds | 0 | 1 | 1 | 0 | 0 |
| cd359c88d | middle | new day | 19 | 2 builds | 0 | 6 | 3 | 2 | 0 |
| cd359c88d | small | new day, rig with a fault | 12 | 2 builds | 0 | 5 | 1 | 1 | 1 |

The other refusal of the small player was a claim before `how`.

On cd359c88d a plain `go test` runs as `se test`. Each of the 5 refusals of go test there was a line with more in it, such as `go vet ./... && go test ./...`
or `go test ./a | tail -8`. The other refusal of the middle player was a claim before `how`. Three of the small player were calls with a wrong or a missing
input. The small player started no integrator, and that was the rig: its first call went to the flow tool of the session that ran the rehearsal,
which said "expected how with role agent". So its row compares with no other. The brief now forbids these tools.

## A blessed design with a gap

The designs of 14 and 16 have gaps on purpose: "the range" has no numbers, an error is promised and the function gives only a bool, and nobody makes
the sound that the outcome promises. One run for each row, so a difference can be chance.

| Text of the worker | Builder | Missing range of 14 | Missing limit of 16 | Contradiction in 16 | Missing sound in 16 |
|---|---|---|---|---|---|
| as it was | strong | first choice | choice | deviation | open point |
| as it was | small | first choice | choice | not said | not said |
| as it was | strong, half done before | first choice | choice | choice | said in M1 alone |
| new words | strong | first choice, "Chosen by me" | first choice, "Chosen by me" | open point | open point |
| new words | small | first choice, "Chosen by me" | open point | choice | not said |

What the stand-in cannot show: a merge, the runs on GitHub, two sessions at the same time, the check of Auto mode, and that `list_sessions` names
the sessions that were started.
