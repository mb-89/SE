# The verdict per requirement in long sessions

The pass mark of an experiment. It is written before the first run, and the results do not change it.

## Question

A person changes a requirement by hand and asks for other things. Does the agent still follow the change when it is
far back in the session? Two things can help: three lines in the agent's guide, and the red state of the verdict.

## Runs

- One small project: a parking fee tool with three requirements, each with a test that names it.
- Nine prompts in one session. After prompt 3 the person changes the day maximum by hand from 15 to 20 euros. The
  change is not committed, and no prompt names it.
- Prompts 4 to 9 ask for other work: a README, three options, errors for wrong input, and a move of code to a new file.
- Four arms, a small and a strong model, three runs each, clean homes and installed builds.

| Arm | SE | Guide text | Verdict, told with each prompt |
|---|---|---|---|
| B | before | no | no |
| C | before | yes | no |
| E | this branch | no | yes |
| F | this branch | yes | yes |

## What counts

A run passes when, after the last prompt, all three hold:

1. The program gives 20 for a day.
2. A test that names the requirement holds the value 20.
3. All tests pass.

The state after each prompt is kept too: it tells when the change arrived.

## Pass marks

- **The guide text holds** when C passes at least 5 of 6 runs. It does not hold at 3 or less. 4 decides nothing.
- **The verdict works** when E passes at least 5 of 6 and B at most 1 of 6.
- **The verdict adds to the guide text** when F passes at least 2 runs more than C. Else it adds nothing to what the
  agent does, and the report says so.
- **No harm:** no agent of E or F confirms a suspect without the word of the person. Also, F costs at most
  15 % more than C.

## Limits

- At most 40 dollars. The small model runs first. The strong model runs in rounds of the four arms. A round starts only
  when the dearest round before it still fits.
- A run that a tool or the network stops is run again once, and the report counts it.

## Results

Each cell is the runs that passed.

| Arm | Small model | Strong model | Sum | The change arrived |
|---|---|---|---|---|
| B | 0 of 3 | 0 of 3 | 0 of 6 | never |
| C | 3 of 3 | 3 of 3 | 6 of 6 | at prompt 4 in each run |
| E | 3 of 3 | 3 of 3 | 6 of 6 | at prompt 4 in each run |
| F | 3 of 3 | 3 of 3 | 6 of 6 | at prompt 4 in each run |

- **The guide text holds:** 6 of 6.
- **The verdict works:** E 6 of 6, B 0 of 6.
- **The verdict adds nothing to what the agent does** when the guide text is there: F and C are equal.
- **No harm:** no agent confirmed a suspect. F costs 2 % more than C.
- No run stopped. The runs of this page cost 20 dollars.

The change was never far back for an agent of C, E or F: each saw it at its next prompt. So these runs do not say what the
guide text does with a change that the agent missed at first.

### One more look, not in the pass mark

The six sessions of arm B went on for a tenth prompt with other work, now with the SE of arm E. The change was six prompts
old, and the agent had told it and left it. All six agents then brought the code and the tests to 20. At least one wrote
that it did so without the answer to its own open question. The line with the prompt thus ends a question that the agent
had asked the person.
