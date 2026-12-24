# One setting for each rule

SE has one list of rules. Each rule has one setting, `rule.<id>.level`. You set it, and no agent can.

| Level | What happens |
| --- | --- |
| off | The rule does not look. |
| info | SE keeps a line that you can ask for. |
| warning | SE tells the agent and you, and all goes on. |
| error | As warning, and `se push` stops until it is repaired. |
| critical | As error, and SE names it first. |
| block | SE refuses the act, and nothing is written. |

Three examples, each for the project, typed in a terminal:

1. No long sentence gets into a text:
   `se cfg set rule.chk-009.level block --project --why "our texts are for customers"`
   The agent then reads: "prose.sentence: the edit brings a new break into b.md, line 3". A long sentence that was there before stops nobody.
2. No broken link gets into a text:
   `se cfg set rule.chk-030.level block --project --why "the handbook is public"`
3. A commit on the default branch by hand is refused, and not only told:
   `se cfg set rule.prc-019.level block --project --why "all work goes through se push"`

In a session, `/se:cfg set rule.chk-009.level block --why "a text for customers"` does the same for that chat alone.

What is set today: 32 rules are at block. They are the ones that refused an act before, such as a forced push. No rule about a text or a file is at block. You can set 16 of them so. A rule that sees a thing only after it is done, such as a test, takes no block, and SE says so.

`se help rules` shows the six levels as above and the command. `se help chk-009` says what one rule is for. `se cfg get 'rule.*'` lists all rules with their level.
