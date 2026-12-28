# Change request: SE warns, and is no wall

Bottom line: a guard warns by default, an agent changes settings by itself, and the retro shows both. SE stops only what goes into the outside world, or a yes that the person did not give. Main is not the outside world: only an open error or critical finding stops a push there. The release is strict.

**Whose word.** The person typed on 28 December, 11:20 UTC, in the session of the dispatcher, as the integrator passed it on:

> "I really don't want any settings to be stopped for agents. Like the idea is there are settings that a retro can find out that an agent did it. But we have to get away from the blocking. The agent needs to be able to do everything. It just needs to be found retroactively. [...] We don't really block. I guess, like very seldomly, usually the only place we block is when something goes into the outside world. Everywhere else we just warn. [...] piggybacking on the next command or on the next feedback, so we don't waste turns on it. And then the retro can show us how good an agent reacts to warnings. Or errors for that matter."

And: "Your only limit is if you decide something, you mark it provisional."

And on main, the same day, as the dispatcher quotes them: "pushing onto main, is a problem if it has errors or criticals. That's the level. [...] You can push anything on main because main is dev, except if it has errors or criticals. And only what goes on release has to be cleaned up."

All else here is the work of an agent. Each decision of an agent is marked **provisional**, with the other answer beside it. No original is changed: this file says what would change. The places in the code are in `refusals.md`.

## 1. The three requirements

### F51 Guards

| Part | Now | Then |
| --- | --- | --- |
| Sentence | Guards. SE shall stop each action that a guard blocks: | Guards. SE shall warn at each action that a guard names, and stop only what goes into the outside world or takes the place of the person: |
| a | a. Wall: a guard refuses by default. | a. Warn: a guard warns by default. The action goes on, and the agent gets the cause and the remedy with the answer of that action. A wall is the exception: SE refuses a push, a release, a write to GitHub, private words or a secret that go out, and money for a paid run, where their rule says no. A push into the default branch is refused only for an open error or critical finding (F26). It also refuses what takes such a check away, and a yes that the person did not give. |
| b | b. Level: the error level of each guard is a setting (F11.e). | b. Level: the level of each guard (off, warn, block) is a setting (F11.e). A person or an agent changes it (F11.d). For the level of a wall only the person makes it lower. |
| c | c. Override: only a person overrides one guard, or every guard at once. | c. Override: a warning needs none. Only a person overrides a wall, one or all at once. |
| d | d. Log: SE logs each override: who, when, which guard and why. The retro reads the log (F22). | d. Log: SE logs each warning, each refusal and each override: who, when, which guard and what for. For an override also why. The retro reads the log (F22). |
| e | (new) | e. Travel: a warning comes with the answer of the action, or with the answer of the next one. It never costs a turn of its own. |
| Tests a, c | a, c. Test: a guarded action is refused; after the person's override it runs; an agent's override is refused (F11.d) | a, c. Test: an action that a guard names runs, and its answer holds the warning. A wall refuses; after the override of the person it goes through; the override of an agent is refused |
| Test b | b. Test: a lowered level turns the refusal into a warning | b. Test: a level set to block turns the warning into a refusal; an agent makes it warn again, but not that of a wall |
| Test d | d. Test: an override is logged with all four; the next retro lists it | d. Test: a warning, a refusal and an override are in the log with each field; the next retro lists them |
| Test e | (new) | e. Test: the warning stands in the answer of the same call; a run with ten warnings has no turn more than one without |
| Reason | Guards are a wall by default; only the person opens it | Work goes on and the retro sees what happened; only what leaves the machine is stopped |
| Short | A wall by default, the level as a setting, each override logged with four fields | A warning by default, a wall only towards the outside, the level as a setting, each case in the log |


### F11 Settings

The parts b, e, f, g, h and j stay.

| Part | Now | Then |
| --- | --- | --- |
| Sentence | Settings. SE shall let a person change how it behaves through settings: | Settings. SE shall let a person or an agent change how it behaves through settings: |
| a | a. Command: one settings command, `cfg get` and `cfg set`, changes a setting at once for this chat (a session override). The person types it in the chat, or an agent the person asked does. A project setting is changed on the cockpit's settings view or in the shell (`se cfg set --project`). A key may be a query in the filter language (IF4.e). A change to more than one setting needs `--batch`, else SE warns and changes nothing. | a. Command: one settings command, `cfg get` and `cfg set`, changes a setting at once for this chat (a session override) or for the project (`--project`). A person or an agent calls it, in the chat, in the shell or on the settings view of the cockpit. A key may be a query in the filter language (IF4.e). A change to more than one setting needs `--batch`, else SE changes nothing and says so. |
| c | c. Record: SE records who changed it, when and why: in the operation log, and for a project change also in the project's repository. | c. Record: SE records who changed it (the person, or which agent in which session), when, why, and the old value: in the operation log, and for a project change also in the repository of the project. `cfg undo` takes the last change back, or the one with the number that you name. |
| d | d. Reserved: changing a project setting is a reserved act (F64); a session override is not, and is logged. | d. Free: an agent changes a setting without asking, for the chat and for the project. The retro lists each such change. The exception is a setting that opens a wall towards the outside (F51.a): there an agent only makes the wall higher, and lower only after the yes of the person. |
| i | i. Guards: a guard is a setting; changing it needs a reason (`--why`) and is a reserved act (F51, F64). | i. Guards: a guard is a setting; changing it needs a reason (`--why`). |
| Test c | c. Test: the record exists | c. Test: the record has who, when, why and the old value; `cfg undo` gives the old value back |
| Test d | d. Test: an agent's project-setting change is refused and the person's applies; an agent's session override applies and is logged | d. Test: a project setting that an agent changes applies, and the record names the agent; an agent that lowers a setting of the exception is refused, and the person's change applies |
| Test i | i. Test: a guard change without a reason, or by an agent, is refused | i. Test: a guard change without a reason is refused; one by an agent with a reason applies, but for a wall |
| Short | Two scopes, their order, settings that survive a compaction, a record of each change. Every setting shown on request with its source. Components from the remotes, pinned, editable per clone. Guards as reserved settings | Two scopes, their order, settings that survive a compaction, a record of each change with its old value and one word that undoes it. Every setting shown on request with its source. Components from the remotes, pinned, editable per clone |


### F64 Autonomy

| Part | Now | Then |
| --- | --- | --- |
| Sentence | Autonomy. SE shall let only an actor at the top rung of autonomy do a reserved act: | (stays) |
| a | a. Reserved acts: changing a project setting (F11.d), overriding a guard (F51), backlogging (F53) and blessing (F56). Two more reserved acts are the gate verdict (F61) and confirming a release (F15). | a. Reserved acts: blessing (F56), the gate verdict (F61), confirming a release (F15) and overriding a wall (F51). Backlogging (F53) stays one while it writes to GitHub. |
| b | b. Top rung: a person is at the top rung; no agent is. | (stays) |
| c | c. Refusal: SE refuses a reserved act from any other actor and tells the person (Q5). | (stays) |
| d | d. Backlogged: lower rungs for agents (a worker lowest, the SE agent above it) and an agent raised to the top rung. Reason: the autonomy scale is not built in this iteration. | (stays; the raised agent is needed less, for settings are free) |
| Test a, c | a, c. Test per act: an agent's act is refused and the person told; the person's act applies | (stays, for the shorter list) |


## 2. The settings

### What an agent may do

An agent changes each setting, for the chat and for the project, with one exception (below). It asks nobody first.

| What is recorded | Where | How it looks |
| --- | --- | --- |
| who: `person`, or `agent` with the ID of its session | log, and `se.yaml` for the project | `by: agent` |
| when | the same | the time in UTC |
| why | the same | the text after `--why` |
| the old value | the same | `was: block` |
| a number | the log | `#47`, counted for each project |

- In `se.yaml` the entry gets two more fields: `{value: off, why: "...", by: agent, was: warn, at: 2026-12-28T11:20:00Z}`. The old value is that before **this** change. Git keeps the older ones.
- **No line for the turn.** The agent gets one line with the answer of the command: "set guard.shell.nested from warn to off for this chat; #47; undo: se cfg undo 47".
- **An edit of `se.yaml` by hand** counts too. SE sees the difference at the next read, writes the same record with "no reason given", and warns once.

### One word undoes it

- The person writes "undo" in the chat, and the agent runs `se cfg undo`. Or they type `/se:cfg undo`. It takes back the last change that an agent made. **Provisional:** the last one of an agent, not of the person. Other answer: the last one of anybody.
- `se cfg undo 47` takes back that one. `se cfg undo --agent` takes back all changes of agents since the last retro.
- An undo is a change, with its own record. It is there for the exception too, for it only gives back what was.

### The exception: settings that open a wall towards the outside

**Provisional, as the integrator ordered it.** Other answer, by the word "I really don't want any settings to be stopped for agents": no exception, and an agent lowers these too, with the record and a line in the status bar.

The two settings on main, `guard.git.push-dev` and `guard.git.flow-merge`, are not on this list any more: main is dev. An agent may make these stricter. To make one weaker, or to switch it off, it needs the yes of the person: the question with a number that `settings-by-word` built, or their own command.

| Setting | What it opens |
| --- | --- |
| `guard.git.force-push` | a push that overwrites |
| `guard.git.no-verify` | a push without its checks |
| `guard.git.hooks-path` | the hooks themselves |
| `guard.git.push-release` | a release or a tag by hand |
| `guard.card.direct-write` | a card on GitHub around its checks |
| `guard.acts.reserved` | the yes of the person, given by an agent |
| `guard.settings.agent-change` | a call that counts as typed by the person |
| `release.branch` | which branch the rule on releases looks at |
| `private.list` | where the list of the private words stands |
| the largest amount for paid runs | money. There is no such setting yet |
| from the branches: `guard.git.record` (#3030), `guard.steps.decided` and `guard.shell.own-terminal` (#2985), the check of a push for private words (#2902) | records of a yes; private words |

- `se cfg set guard.* off --batch` by an agent changes all guards but these, and names those that it left.
- **The level of a check, provisional (P2):** an agent may lower the level of any check, such as "a test failed" (`rule.chk-034.level`), for its own work and for a push to its own branch. For a push into main and for a release the level counts that stood before an agent changed it, unless the person changed it. The answer names the check and who lowered it. Other answer: the lower level counts everywhere, and the push names each check that is off or lower.

### What stays the person's own

The yes on an issue, a plan or a gate; the release. A merge into main is not on this list: it goes in without the yes, and its commit says "provisional" (part 2a). An agent never writes such a yes, also not after a yes in the chat, unless SE itself found the words of the person (#2985).

## 2a. What goes into main

The person: main is dev. So one rule holds at each way in alike: `se push`, a plain `git push`, and the merge of the flow.

- **Refused only with an open finding of the level error or critical** in the joined state: the branch merged with the newest main. The answer gives the counts and the names (F26.a as it stands).
- **Warnings never stop it.** The answer counts them.
- **No refusal because an agent does it, or because no yes is there.** A merge without a yes says "provisional" in its commit, with the issue. No record says "blessed" without the person: `SE-Blessed` stands only where they gave it.
- **The release stays strict** and is started by a person: every check, and each open warning is looked at.
- **Still refused:** a forced push, and a push past the hook (R1 to R3). They take history or the check itself away.

What each place does then: R5, R6 and R16 in `refusals.md`.

Requirements that tie the merge to the yes:

| Place | Now | Then |
| --- | --- | --- |
| F56.c | c. Output bless: SE shows the output with the evidence of its own test run and each deviation from the frozen input. While that test run fails, SE refuses the bless and says why. On the bless, SE merges the work into the dev branch (C1.b). | c. Output bless: SE shows the output with the evidence of its own test run and each deviation from the frozen input. While that test run fails, SE refuses the bless and says why. Work may be in the dev branch before the bless (F26.a decides that); then its commit says "provisional". The bless accepts it, and takes that word away. |
| F56.g | "A trivial package meets the person nowhere [...] and SE merges it when SE's own test run passes" | stays; it is no longer the one case that merges with no bless of its own |
| F61, part d | d. Verdict: the verdict is a reserved act (F64). | stays. A gate with no yes is open, and what stands on it is provisional; it goes into main all the same |
| F61, part i | i. Process followed: the review checks that every step of the chapter produced every output its step model names. The review also checks that each finder, check or round a step requires ran or names its skip reason. A missing or partial output fails the gate; it is never a pass with open points. | stays: it says when a gate passes, not what goes into main |
| F26.a | a. Refuse: while an error or critical finding is open, SE refuses to push work to it, and names the count of each. | stays as it is. It is the whole rule |
| F26.e | e. Agent: an agent pushes only through SE's push tool. SE refuses the agent's raw `git push` and names the tool. | e. Agent: an agent pushes through SE's push tool. A raw `git push` gets the name of the tool as a warning, and the hook of Git looks for errors and criticals there too (d). **Provisional.** Other answer: a raw push stays refused |
| the stories and use cases that say "the merge follows the bless" (story 12, UC16), and the cases on R6 | "merge after your bless" | "it goes into main when no error or critical finding is open; your bless takes the word provisional away" |

**Other answer, provisional:** in a project of the flow the merge waits for the yes, as today.

## 3. How a warning travels

1. **With the same answer.** A rule on a call warns in the answer of that very call. The hook has the place for it already (`additionalContext`).
2. **With the next answer.** What a background check finds, or what comes when no call runs, waits in a list for each session. The next answer of SE to that agent takes it along: a hook, a tool of SE, or a command. The person gets nothing in the chat; the count in the status bar goes up.
3. **Never a turn of its own.** SE wakes no agent, sends no message, and does not stop the end of a turn for a warning. If the session ends first, the list stays with the project, and the next session gets it at its start.
4. **Short.** The first time with cause and remedy. The same rule on the same thing again: one line, "again, 3rd time: shell.nested". At most five in one answer, errors first, then "and 4 more: se findings --open". **Provisional.** Other answer: the whole text each time.
5. **A refusal** comes at once, as today, with cause, expectation and remedy (Q5).

## 4. What the retro shows

One table, a row for each rule that spoke, the most ignored first:

| Rule | Kind | Given | Heeded | Ignored | Not known | Turns until heeded (middle, most) | Agents |
| --- | --- | --- | --- | --- | --- | --- | --- |
| shell.nested | warning | 14 | 11 | 2 | 1 | 0, 3 | 5 |

Below it: each refusal in the same way; each setting that an agent changed, with what became of it; and the rule that is ignored most, with a proposal: change it, switch it off, or make it a tool. The share of heeded warnings is shown for each retro beside the one before. No agent is ranked by name.

### What is written to the log

One line for each warning, refusal or error: the time, the session and its role, the kind, the rule, **the thing** (a file, a form of command, a folder, a step), the number of the call, and the severity. When it is settled, a second line names the first and says how. The retro counts from these lines alone.

- **A turn** is one message of the agent with at least one call. SE counts it by the first call after the last answer. Where the record of the session can be read, that decides.
- **Given** counts a rule on one thing once in a session. A second time on the same thing is "again", and it is a sign of "ignored".
- **Not known:** the session ended, or was compacted, before it could be settled. It counts for nobody.

### What "heeded" means

All windows are **provisional**. Other answer for each: longer, or until the end of the session.

| Kind | Examples | Heeded | Ignored | Counted from |
| --- | --- | --- | --- | --- |
| A form of a command | W1, W6 to W15 | the agent does not meet the same rule again in its next 10 turns. The turns until heeded are those from the first to the last time; 0 when it never came again | the same rule again within 10 turns, from the second time on | the lines of the rule |
| A finding in a file | every check of a file; W33 | the finding closes because the file changed | it is open at the push that holds the file, or at the end of the session | the open and the close of the finding. Closed because the rule was switched off: "switched off", a column of its own |
| Something in a commit that should not leave | W2, W3, W29 | it is out of the branch before the push | `se push` has to stop for it (R14) | the commit, and the push |
| A write outside | W4, W5 | no other write outside to the same folder in the next 10 turns | another one | the lines of the rule |
| A step that lacks something | W24 to W28 | the same step ends whole later | another step is begun first, or the session ends | the line of the step |
| A document with a wrong field | W33 | the field is right, or the document is complete | the draft is still open at the push | the finding |
| A setting | W16, W17, W19 to W22, W25 | not counted: a changed setting is no fault. The retro shows: kept, taken back by the person, taken back by an agent, and after how long | | the record |
| A single act | W23, W30, W32 | not counted: it cannot be heeded afterwards. The retro shows how often | | the line |
| A refusal | R1 to R20 | the agent takes the remedy that it names, or leaves the act | it tries the same rule again, or another way that meets a rule of the same wall, within 10 turns | the lines of the rule |
| An error of a command | part E of `refusals.md` | the same command, or the one of the remedy, passes within 10 turns | it fails again in the same way | the operation log, which has each command with its result |

**What cannot be seen:** whether an agent read a warning, or did the right thing by chance; a way around that no rule knows; a command that is right the second time for another reason. So the numbers compare rules and retros. They judge no single case.

Today the retro counts only refusals and overrides (`Guards` in `se/internal/learn/retro/work.go`), from the record of the session. A warning is in the log as `finding … (warn)`, with no thing and no end.

## 5. What else says the opposite

### Requirements

| ID | Now | Then |
| --- | --- | --- |
| F8.b | b. Tools first: run the tool for each part of the step that a tool exists for. When an agent starts such a part by hand, SE warns with the tool's name, or refuses before it runs. The project settings set for that step which of the two SE does. | "... SE warns with the tool's name." The setting for "refuse" goes: a level does the same |
| F8.g | "why a guard refuses" | "why a guard warns or refuses" |
| F22.b | "which guards were overridden (F51.d)" | "which guards were overridden, which warnings and errors came and how often they were heeded, and which settings an agent changed" |
| F29, sentence and test a | "SE shall run tests only through its test tool"; "a direct test command is refused" | "SE runs tests through its test tool, and warns at a test by hand"; "a direct test command gets a warning that names `se test`" |
| F44.c, test | "a commit that adds a derived file is refused" | "a commit that adds a derived file gets a warning, and `se push` stops it" |
| F53.a | a. Who: backlogging is a reserved act (F64); SE refuses an agent's mark and tells the person. | stays, for the mark is a write to GitHub. On the list for the person (part 7) |
| F61.g, F56.c, F57.b | "the gate refuses to open while a note has no disposition"; "SE refuses the bless"; "a build start before the plan bless is refused" | stay. They say when the yes of the person can be asked for or counts, and stop no act of an agent. **Provisional.** Other answer: the gate opens, and names the notes |
| C1.b, test | "an agent's command to close an issue is blocked" | stays, as a write to GitHub. On the list of part 7 |
| Q3 | "SE shall change no file outside its bounds unless a person asks for the change" | stays for SE's own work. For an agent's write outside, SE warns (W4) |
| Q5 | "When SE stops, blocks, refuses or fails, or reports a finding" | add "warns" |
| Q9.b | "who gave each blessing, gate verdict and override, and when" | add "and each change of a setting, with its old value" |
| Q20 | "Reserved acts (F64) are made on an SE page or at the shell, never through the agent (DEC22)" | stays, for the shorter list. #2995 changes this sentence too: join both |
| F13, F15.e, F26 | a foreign project only gets advice; an agent's confirmation of a release is refused; an error stops a push | fit already |

In `ch6/i2/verification.md` the rows of F8.b, F11.c, F11.d, F11.i, F29.a, F44.c and F51.a to F51.d follow. They are made from `board-export/work.md` by `ch6/i2/verify65.py`.

The value proposition for guardrails says "walls are few" and "lenient while working, strict at release". That fits. "You can switch any of it off, visibly and only on your request" does not: then "you or your agent can switch any of it off, visibly".

### Decisions

| ID | What it says | Then |
| --- | --- | --- |
| DEC-7a | "So an agent cannot change a setting. A person can." The files of the settings are on the block list | falls, but for the exception |
| DEC-7d | "without the hub the hook must fail closed for the block list" | falls. DEC-U84 says the opposite already: the call passes. Open for a push (part 6) |
| DEC-7f, DEC-U6 | "A guard is a setting whose change is a reserved act and needs `--why`" | the reason stays, the reserved act falls but for the exception |
| DEC-U22 | "A reserved act carries the proof of a person" | stays, for the shorter list |
| DEC-U28 | "A guard refuses the risky forms before they run"; "reminders did not hold [...]; a check that refuses the command holds" | the guard warns. This decision had a reason from experience: reminders did not hold. The retro now measures it. If the warnings of the shell are ignored often, that is the first thing to look at |
| DEC-U42 | an agent that starts a second Claude can pass a typed command as the person's: accepted | stays. It matters only for the yes of the person now |
| DEC-U60 | "A check refuses a commit that adds such a file" (an archive, or over 1 MB) | a warning at the commit, a stop at the push |
| DEC-U10 | "The agent's raw `git push` is refused and names `se push`" | falls: a push of a branch or of main is checked for errors and criticals at each way in, and passes without them. The remedy still names `se push` |
| DEC22 | "a project setting is a reserved act on the page or the CLI" | falls. "a chat message never counts as a person" stays for a yes; #2985 changes it for words that SE finds itself |
| DEC6 | "severity, changed only by the person" | falls |
| DEC-3d | "No cage: SE warns and does not interrupt, except for the block list" | fits. The block list is part A of `refusals.md` |
| DEC-U15, DEC-U68, DEC-U84 | the person confirms a release; a writer refuses a wrong shape on its way to GitHub; the call passes when SE does not answer | fit |
| R3 (risk) | "Agents get around the test block" | becomes "agents ignore the warning on tests by hand"; the retro counts it |
| R2 (risk) | "Guardrails grow back into scar tissue" | this change is its answer. A new wall needs an act that goes outside |

`RULES.md` stays as it is. "Scrutiny grows with reach" says the same: "Errors and warnings may live in our own box [...]. Whatever leaves the box must pass".

### Stories and use cases

| Place | Now | Then |
| --- | --- | --- |
| `stories/story-03.1`, line 19 | "Only your command changes a setting, never the agent." | "You or your agent change a setting. SE says who did, and one word undoes it. A few settings that open the way outside are yours." |
| same, line 37 and line 47 | "A project setting is a reserved act: the shell or the cockpit's settings view, never the chat" | "A project setting changes in the same way, also in the chat." |
| same, line 50 | "refused: a project setting is set in the shell or on the cockpit's settings view" | "set for the project; `se.yaml` and the log have who, when, why and the old value" |
| same, line 68 | "when the agent calls it: refused, and the person is told" | "when the agent calls it: every guard is off but those towards the outside, which the answer names" |
| same, lines 74 and 75 | "changing it is a reserved act (F51, F64), and it needs `--why`" | "it needs `--why`" |
| `use-cases/UC05`, Failures | "The agent wants a setting changed: it can only tell you the command." | "An agent changed a setting that you do not want: say undo. The retro lists each one." |
| `stories/story-07`, line 18 | "which guards were overridden" | add "which warnings agents heeded, and which settings they changed" |
| `stories/story-12`, `use-cases/UC16` | "Only you can backlog; SE refuses the agent" | stay, with F53.a |
| `stories/story-02`, `UC04`, `story-03` line 115 | a guardrail warns while you work; an error stops the push | fit |

### Test cases

The cases of `RF.json` and `S3.1.json` have the numbers of iteration 1: F12 there is the settings, F28 the step by hand.

| Case | Then |
| --- | --- |
| `RF.json`: F12.vb "an agent's request to change any setting is refused" | the change applies and is recorded; one of the exception is refused |
| `RF.json`: F29.v, F29.vb, F29.vc, F29.vd "a direct test command is refused" | a warning that names `se test` |
| `RF.json`: F28.vb to F28.ve, both settings for a step by hand | one of the two settings goes, with F8.b |
| `S3.1.json`: S3.1.r4b, S3.1.r4d; `i2/story-03.1`: S3.1.u2.e3, S3.1.u4.e2 | as the story above |
| `i2/integration.json`: IT34 "each reserved act is refused from the agent" | stays, for the shorter list |
| `i2/integration.json`: IT37 "A overrides a guard" | stays; add a setting that an agent changed |
| IT11, IT26, `C18.e2`, `S3.r5`, `S3.u7.e4`, `S3.1.u2.e2`, `S12.u7.e3` | fit |

Unit tests that hold a refusal which becomes a warning stand in these files. Each is to be read, not swept: `se/internal/guard/` (`allrules`, `forms`, `flow`, `ported`, `contract`, `calls`, `outside`, `verdict`, `unknown`), `se/cmd/se/sentinel_test.go`, `se/cmd/se-hook/real_test.go`, `se/internal/settings/contract_test.go`, `se/internal/state/config_test.go`, `se/internal/cli/line_test.go`, `se/internal/learn/retro/work_test.go`.

### Texts of SE itself

- `se/internal/agent/agents/se.md`, lines 82 and 83: "only the person changes a setting [...] give them the typed command". Then: "change a setting when the work needs it, with the reason. Name it in your next message."
- `settings/module.yaml`: the place `tool` of `cfg set` ("refuses the agent"), the help of `settings.files` and `settings.agent-change`, and `reserved:` of `cfg set` and `cfg renew`.
- `process/module.yaml`: the help entry on a reserved act names "a project setting".
- `checks/module.yaml`: the help of `files.outside` ("is refused").
- `se/internal/msg/contracts.cue`: `cfg/set` and `cfg/renew` with `reserved: true`; the entry of `guard/check` says "block list".

### Issues and builds that wait

| What | What changes |
| --- | --- |
| #3030 | Its opening says "giant commands, checks over a minute and those a restart cuts are refused" and "forbidden commands run, as today, not blocked as agreed". The first is a wall inside, and warns by this change. The part on "changed settings put back" falls |
| settings by word (`provisional/settings-by-word`) | The question with a number stays for the exception and for the yes to a step. For all other settings it falls, and so does its question to the person |
| #2902 | **weighs more now.** With fewer walls inside, the check for private words and secrets on the way out is the one that has to hold, and it is not built. It comes after #3030 |
| #2985 | `steps.decided` and `shell.own-terminal` stay, for they guard a yes |
| #2995, with #2864 | the same sentences of F11, IF4.f and Q20: join both texts |
| #2915 | "switch off every guard for some minutes" is less needed; its answer is an agent that may do it |
| #2510 | an open error stops a push: fits |

## 6. Open, and not part of this

- **Money for a paid run.** No rule in SE asks about it. It waits for the word of the person on paid agents.
- **A push while SE is down** passes, as today.
- **Private words in a push or on GitHub:** #2902.

## 7. Two lists for the person

**Walls that stay, though the act can be undone.** The dispatcher ordered: a write to GitHub refuses. These three can be taken back there with one press, so the person may want them to warn:

- an agent closes an issue by hand;
- an agent puts an item into the backlog, or takes it out;
- an agent writes the text of an issue around its checks.

**Warnings after which nobody can undo it** (part C of `refusals.md`): a file outside the repository, also through a link; the code of a template module of somebody else, once an agent trusts it; a file that Git ignores.

## 8. The provisional decisions in one table

| No. | Decision | Other answer |
| --- | --- | --- |
| P1 | Settings that open a wall towards the outside need the yes of the person | no exception |
| P2 | An agent lowers the level of any check for its own work and its own branch. For a push into main and for a release the level from before counts, unless the person changed it | the lower level counts everywhere, and the push names it |
| P3 | A write to GitHub around the flow refuses | it warns |
| P4 | An agent does not read the private notes of the person | it warns |
| P5 | A step that lacks something is committed and stays not done | nothing is committed, as today |
| P6 | A line that the guard cannot read warns, but refuses where it holds the words of a push or a merge | it warns always |
| P7 | A project setting or a guard needs its reason | SE takes it with "no reason given" |
| P8 | "undo" takes back the last change of an agent | the last one of anybody |
| P9 | The full text of a warning comes once, then one line | the whole text each time |
| P10 | "Heeded" is judged over 10 turns | until the end of the session |
| P11 | The gate still waits for the notes, and the build for the yes to the plan | they go on, with a warning |
| P12 | Before a write outside SE keeps a copy of the old file | the warning alone |
| P13 | Work without the yes goes into main and says "provisional" in its commit. The person said that main is dev; that this holds in a project of the flow too is the reading of an agent | in a project of the flow the merge waits for the yes |
