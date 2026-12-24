# Small changes in the parts for the agent

Each of them came with a shorter way to the same. **How they come back:** each names its commit, and each reverts alone.

| What is different | For whom | The harm that it prevented, and why nothing is lost | Commit |
|---|---|---|---|
| A tool that sends a text into a session (`SendMessage` and the like) is refused for a line with a command of SE. Now that holds also for a line that is the name of a field, and for one in front of broken JSON. With several such lines the refusal names the first in the text. Before, it was the first by the name of its field | an agent | An agent types a command as if it were the person. The rule got a little stricter, never weaker: each text that was refused is refused | the typed commands, the senders and the hook table |
| A line of a transcript with no time says `timestamp "" is no RFC 3339 time`, not `no timestamp` | nobody: no program shows it today | A bad line is named with its number and why. It still is | one way to run a rule in CUE |
| A client that sends the agent's connection a request gets the same answers. The table of the types of an input stands once | nobody | - | one way to run a rule in CUE |
| `learn.retro_every` counts only as a whole number for the bar | nobody: the settings refuse another one | - | the step context rule |

**Checked against the start:** 3,000 random inputs of the two rules in CUE, and 18,445 answers of the rest: the arguments and schemas of the tools, the messages of a client, the transcript, the hook's action,
the edit of a document, the senders, the feed of the bar and the files of the plugin. All are the same, but for the text of the transcript above.
