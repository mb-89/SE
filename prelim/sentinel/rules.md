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

Three examples, each for the project, sent in the chat:

1. No long sentence gets into a text:
   `/se:cfg set rule.chk-009.level block --project --why "our texts are for customers"`
   The agent then reads: "prose.sentence: the edit brings a new break into b.md, line 3". A long sentence that was there before stops nobody.
2. No broken link gets into a text:
   `/se:cfg set rule.chk-030.level block --project --why "the handbook is public"`
3. A commit on the default branch by hand is refused, and not only told:
   `/se:cfg set rule.prc-019.level block --project --why "all work goes through se push"`

In a session, `/se:cfg set rule.chk-009.level block --why "a text for customers"` does the same for that chat alone.

What is set today: 32 rules are at block. They are the ones that refused an act before, such as a forced push. No rule about a text or a file is at block. You can set 16 of them so. A rule that sees a thing only after it is done, such as a test, takes no block, and SE says so.

`se help rules` shows the six levels as above and the command. `se help chk-009` says what one rule is for. `se cfg get 'rule.*'` lists all rules with their level.

## What is open

Each row is yours to decide. Nothing waits for it.

| Today | What you can want |
| --- | --- |
| An old setting `guard.<name>` in se.yaml does not count. SE names it as an error, with the one line that moves it. Until you send that line, the rule has its usual level. A push stops only when se.yaml is part of it. | The old value counts until it is moved. |
| For a rule that looks at a command, info, warning, error and critical do the same: SE tells it, and the act goes on. Only block and off differ. | SE refuses the levels between for such a rule. |
| block on a rule about a file stops the edit. A shell command that writes the same text gets a finding after it, and a commit of it goes through. | The hook of Git refuses the commit too. |
| A line with more than 100 places outside its folder is refused. The folder is that of the call, so files of the same project count when the call stands in a folder below it. | The folder of the project counts. |
| When the judge ends three times in one minute, SE does not start it for a while. Only the hooks of Git judge then. | SE starts it again at once. |
| A module of your own with the old list `sentinel:` in its module.yaml is left out, with a warning. | An error in place of the warning. |
| The retro does not count the switched-off rules of old logs, which have the old name. | It reads both names. |
