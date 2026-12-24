---
template: work-item
template_version: 2
kind: feature
element: Sentinel
serves: [F51.b, F51.a, F11.d, Q17.f]
blocked_by:
where: [se/internal/checks/, se/internal/sentinel/, se/internal/process/part/, se/internal/process/module.yaml, se/internal/resolve/manifest.cue, se/internal/settings/, se/internal/agent/bridgehead/, se/internal/agent/doors/, se/internal/msg/contracts.cue, se/internal/land/]
refs: ["#2730", "#2727", "#2802"]
corrects:
inherited:
guidance: [work agent, Go code, interfaces, contracts, settings]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed:
design_model:
implementation_model:
estimate_min: 15
---
# One sentinel: every rule on one scale, from off to block

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-23 | Card |  | the card and its design |

## Overview

Today SE has two mechanisms for rules. The checks find errors and warnings after the work. The guard stops an act before it runs. Each has its own list, its own levels and its own setting. This card makes one of them: the module sentinel.

The words of the person that this card follows:

- "The guard is one of the modules. It loads after the start. I guess it's its own process. That's fine. But that's it."
- "The monitor creates the error and warning signals and stuff like this, and the sentinel blocks stuff that is on block lists. I guess, to be honest, maybe this can be one mechanism."
- "Maybe the monitor can do anything, can do all of it, and then I would call the monitor the sentinel [...]"
- "[...] and then blocking would be the harshest option we have."
- "Like we have information, warning, error, critical. Those are all informational and don't block instantly, and then we have blocking."
- "It needs to be built in a way that it does that, right? We have hooks that it can use for that. I mean, we already have all these mechanisms, right?"

Outcome: each rule of SE stands in one list, and one setting gives its level. The levels are off, info, warning, error, critical and block.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | One mechanism holds all rules of SE. |
| O2 | Which checks show it is done? | yes |  | F51.b: a rule set to warning tells and lets the act go on, and the same rule set to block refuses it. F51.a: an edit whose new text breaks a rule at block is refused, and the file is unchanged. F51.a: the same text written through the shell is refused at the commit. F11.d: an agent that sets a level is refused. Q17.f: a slow or hanging rule holds no answer before an act. |
| O3 | Do the run flags follow the criteria? | yes |  | API true for both: the work needs no person. Trivial false for both: names, settings and a contract change. |

Bottom line: one list, one scale, one setting, and one word: sentinel.

## Design

What you get:

1. **One module, sentinel.** It takes in the checks and the guard. The word guard goes from the code, the settings, the texts and the help.
2. **One list in each manifest: `rules`.** Today there are two: `errors` and `sentinel`. An entry has an ID, a name, a text, a remedy, a level and its doors. An error that only ends its own command, such as a wrong argument, is no rule: it stays in `errors`.
3. **One scale.** off: the rule does not run. info, warning, error and critical: SE tells it, and the act goes on. block: SE refuses the act.
4. **One setting: `rule.<id>.level`.** Only a person sets it, as today.
5. **Each rule names the doors at which it looks.** There are four: before a write, before a command, at a commit, at a push. The first two are the hooks of the agent. The last two are Git's own hooks. block works at each of them.

How block stops a bad text:

- The hook before an edit holds the change. SE makes the text as it will be, and runs the rules for that one file on it. A rule at block refuses the edit, so the file stays as it is.
- Only what the edit adds counts. An old break in the file refuses nobody.
- An act is judged where it happens. At a commit or a push, Git's own hook knows the project and the branch, so nothing has to guess them from a shell line.
- The reader of the shell line stays for what no such door sees. For the rest it only gives an early hint.
- A shell command can write a text that nobody sees before. That text is caught at the commit of the agent, and at the push.
- Your own terminal is never judged at a commit. A text that you edit by hand is caught at the push.
- A rule that needs the whole project, such as a trace or a test, looks at the commit or at the push.

Some rules see a thing only after it is done, such as a test that gives two results. When somebody sets block on such a rule, SE refuses the setting. It says that critical is the highest level there. A setting that is taken and does nothing would be worse.

Slow rules never hold up an act:

- The sentinel has two parts, each in a process of its own. The first one answers before an act. It holds only the rules for a command and for one file. The second one runs the rest: the whole project, the tests, the prose of all files.
- The first part never waits for the second one. It reads the findings that stand.
- When the rules for one file take longer than the hook waits, the act goes on, and the finding comes after it.

Measured on this repository, each file as a call of its own, with a break added to it:

- 346 Markdown files: half take 12 ms, 99 of 100 take less than 90 ms, the longest takes 133 ms.
- 1260 Go files: 99 of 100 take less than 9 ms.
- A hook has 2 seconds.

What changes in names and in your settings:

- The 35 rules that have only a name today, such as `git.force-push`, each get a number of the module that brings them. The name stays beside it. The IDs of the checks (`chk-...`) stay as they are.
- `guard.<name>` becomes `rule.<id>.level`. warn becomes warning. block and off stay. A person can still type a name: `sentinel.<name>`, also with `*`.
- An old key no longer counts. SE names it in a warning as a key that it does not know. `se cfg renew` goes.
- The request `guard/check` becomes `sentinel/check`, and `findings/checks` becomes `findings/sentinel`.
- `components.se.config.checks` becomes `components.se.config.sentinel`.
- The code of the guard and the reader of the shell line stand in `se/internal/sentinel/`. The checks stay in `se/internal/checks/`, as a part of the same module.
- The program that judges before an act has the name `judge`.
- The requirement F51 has the title Guards and speaks of a guard. Its text changes with this card, so your bless covers that too: a rule in place of a guard.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| D1 | Are all interfaces named? | yes |  | Manifest: `rules` in `se/internal/resolve/manifest.cue`. Messages: #Action, #Verdict and `sentinel/check` in `se/internal/msg/contracts.cue`. The text after an edit: `se/internal/agent/doors/mark.go`, which makes it today for the mark of the backlog. Settings: `se/internal/settings/levels.go` and `renew.go`. Doors at commit and push: `se/internal/sentinel/place.go` and `se/internal/land/prepush.go`. |
| D2 | Does it change a contract? | yes | ! | #Action gets the text of an edit as it will be. #Verdict names the rule in the field `rule`, which was `guard`. `guard/check` and `findings/checks` get their new names. |
| D3 | Which traps could sink the implementation? | yes |  | An old break in a file would refuse each edit: the rules run on the old text too, and only new findings count. An old setting that is not read could open a door. The se.yaml of this repository has none, and SE warns of a key that it does not know. Two processes with the same rules could differ: both read one list. A large rename meets other work: it comes after the join of the present group, in one sweep. |
| D4 | Will the implementation be trivial? | no |  | It has new names, a contract change and a new manifest list. |
| D5 | Can the implementation run in an API session? | yes |  | It needs nothing from the person. |
| D7 | Does the module state only things about itself? | yes |  | Each module states its own rules in its manifest. The sentinel collects them through the registry and names no module. |

### Choices

| ID | Choice | Instead of | Why |
| --- | --- | --- | --- |
| CH1 | Before a write only the rules at block run | run all rules before and after | The findings below block come after the write, as today. A project with no file rule at block pays nothing. |
| CH2 | The word is block, and the old value warn becomes warning | keep both words | One scale has one word for each level. |
| CH3 | The IDs of the checks keep `chk-` | new numbers for all | They stand in settings, findings and old issues, and the word guard is not in them. |
| CH4 | Git's own hooks judge a commit and a push of the agent | a longer reader of shell lines | The reader has thousands of lines, and each look at it finds a new hole. |
| CH6 | The hook of Git asks the sentinel only on a suspicion, and judges by itself when nobody answers | ask at each commit, or let the act go on | A normal commit starts no program, and the harsh rules do not depend on a sentinel that runs. |
| CH5 | The setting block is refused where a rule cannot look before | take it and stop the next push | The person sees at once what is possible. |

### Records

| ID | Record | Kept or replaced | Why |
| --- | --- | --- | --- |
| RC1 | DEC-U84 | kept | The hook holds no rule. Without an answer in time the call passes, and the agent is told. |
| RC2 | DEC-U88 | kept | A module brings its rules, and the core names no module. |
| RC3 | DEC-8d | kept | The second part still sees each change of a file, also one by hand. |

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |
| OP1 | What an error does at the push | Today an error stops se push, and a warning does not. You said that error and critical only inform. | decision | `an error stops the push, as today` or `only block stops the push` | an error stops the push, as today: the act itself goes on, and what leaves the machine is clean |  |

Decided provisionally until your answer: OP1 stays as today, an error stops the push.

Bottom line: the checks and the guard become one module, block is its highest level, and it stops a bad text before it is written.
