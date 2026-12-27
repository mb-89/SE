# What is open at the door for steps (#2985)

Bottom line: the door waits. The last reader, who played an honest person on a phone and a hasty agent, found 10 things; the limit was three. No finding ends a step on an old answer or on one for another step. Most cost an honest person a second answer, and one leaves them with a terminal only. None of the repairs below is built.

State: `58d3e4ed5` and the commit of this file. "Walk": seen on the installed program with the stand-in for the agent. "Chat": seen with the helper of `se/internal/settings/steps_test.go`, whose rows of the record are made up.

## An honest person gets stuck, or gets a wrong reason

| ID | How bad | Seen | What happens | The smallest repair |
| --- | --- | --- | --- | --- |
| H1 | serious | walk | SE's server is down when the agent brings the yes. SE says "sees no session here" and names only a terminal. | Say that the server did not run, and to run the same command again. |
| H2 | medium | walk | After a new start of the server the question names the project by its whole path, and by its short name one message later. So the next answer is refused too, with a wrong reason. | Compare the mark of the text, and not the name of the project. |
| H3 | medium | chat | A background notice waits after a good answer. SE asks the person again. | Tell the agent to run the same command again. |
| H4 | small | chat | A question mark in a quotation, in code or in an address counts as another question. | Count it only at the end of a sentence, outside of these. |
| H5 | small | chat | An error row of Claude Code or a command such as `/model` counts as other words of the person. The same when the agent speaks between the yes and the command. | Skip these rows. `se.md`: after the answer call `se` first. |
| H6 | small | chat | The hook did not bring the answer. SE says that nobody typed. | Say that SE did not hear it. |
| H7 | small | walk | An answer with line breaks or a backtick: the guard of the shell refuses the command. | `se.md` and the command form say: on one line, without $ and backticks. |

## A hasty agent ends a step wrongly

| ID | How bad | Seen | What happens | The smallest repair |
| --- | --- | --- | --- | --- |
| A1 | medium | chat | The agent asks something else with the question tool, or without a question mark. The answer to that ends the step. | Count a call of the question tool as another question. A sentence without a mark stays a limit. |
| A2 | medium | chat | The text changed, and the agent sends only the new question. The person says yes to a text that they did not see. | Ask that the message holds a part of the text, or say in the remedy to show it again. |
| A3 | small | chat | Two questions in one message, that of SE last. The answer to the first one ends the step. | `se.md`: ask nothing else in that message. |

## Known limits, not to be built here

- An agent decides whether the words mean yes. SE keeps them.
- A commit by hand with the trailer `SE-Step` brings a step in, as before this change. #2516 refuses such commits.
- An agent that forges a call of a hook and the record of the session gets through, as for the settings.

## What a next round has to know

- The idea to compare rows of the record is right for the text and its inputs: nothing old got through. What is hard is "the agent asked something else": each rule for it is too wide (H3 to H5) or too narrow (A1, A3).
- H1, H2 and A2 weigh most. H1 and H2 come each time when a cloud machine starts again.
- Not tried: a real agent, a real phone, a record of more than 4 MB, a compacted chat, Windows.
