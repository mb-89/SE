---
template: work-item
template_version: 2
kind: defect
element: Settings
serves: [F11.a, F11.c, F11.d, F11.g, F11.i, F51.c, F51.d, F64.a, F64.c, Q20]
blocked_by: []
where: ["se/internal/settings/", "se/internal/agent/bridgehead/route.go", "se/internal/io/harness/", "se/internal/cli/line.go", "se/cmd/se/", "se/tests/stories/", "se/tests/cases/i2/", "stories/story-03.1-change-how-se-behaves.md", "use-cases/UC05-change-how-se-behaves.md", "board-export/work.md"]
refs: ["branch provisional/settings-by-word", "#2995: your answers on what you may simply say", "#3012: the log and the bar show a changed setting", "#3030: settings and releases in a terminal of an agent's session"]
corrects:
inherited:
guidance: [work agent, Go code, error messages]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: you change a setting or a guard with one sentence in the chat, also on a phone
design_model:
implementation_model:
estimate_min: 90
---
# You change a setting with your own words in the chat, also on a phone

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-27 | Design | agent | The defect of 27 December, its design, and a provisional build. |

## Overview

**What it is.** You change a setting of SE from the chat, also on a phone.

**What changes for you.**

- You tell the agent what you want. SE sends one question with a number, and you type "yes 47".
- That stops mistakes, no fraud. A tapped answer does not count.
- Not yet: bringing a finished fix live from your phone. It comes next.

**What you decide.** It is built; your yes puts it in. One question.

Outcome: a setting changes for an agent only after the person typed yes, with its number, to the question of SE for exactly this change.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | "The person changes a setting with a typed yes to one question." |
| O2 | Which checks show it is done? | yes |  | F11.a, F11.d, F11.g: `TestAYesWithItsNumber`, `TestEachOrderLeadsToTheQuestion`, `TestAnotherAnswerIsNone`, `TestAYesIsForOneChange`. F51.c, F64.c: `TestAYesOfNoPersonIsNone`, `TestATappedYesIsTypedAgain`, `TestTheQuestionWentOutBeforeTheYes`, `TestTheLastWordCounts`, `TestAForgedRowIsNoYes`, `TestWhatNeverGoesByWord`, `TestNoGuardOfTheSettingsGoesByWord`. F11.c, F51.d: the reason in the log and in `se.yaml` is the answer and the question. Q20: `TestNobodyIsLockedOut`, the tricks of a second agent in `words_tricks_test.go`, and the walks `TestStory31ChangeASettingByWord` and `TestStory31AboveSeveralCheckouts` on the installed program, with the stand-in for the agent. |
| O3 | Do the run flags follow the criteria? | yes |  | After your answer an agent can do the rest. Not trivial: it is a lock, and requirements change. |

For the builder, what the person need not decide:

- A setting for the project stands in `se.yaml`. Other sessions get it when that file is in `main`.
- SE cannot switch off auto mode, the permission check of Claude Code. The help says what the person can do about it.
- For several settings at once, and for the settings that hold this lock, the person types the command.
- If OP1 is a no, guards and project settings stay off the chat, and the rest goes in.

Bottom line: one answer from you; I recommend yes.

## Design

**Why SE refused.** Story 3.1 says two things: you may ask the agent in plain words for a chat setting, and "never the agent". The code follows the second one, for every setting. Its comments name C39, a contract of the old SE; `work.md` has no C39. F11.a and F11.d let an asked agent change a chat setting, so there the code is wrong. For guards and the project the requirements themselves forbid it (OP1).

**The one way.** An agent asks SE for a change. SE changes nothing and gives the agent one question, such as: "Set guard.git.flow-merge from block to off for the project SE? To do it, type: yes 47. A yes does this and nothing else." The agent sends it as its whole message. The person types "yes 47", and the agent asks SE again.

- The question names the project, the setting, the old value, the new one and the place. The number is for exactly this change, counts once, and comes no second time in the chat while another one is free.
- SE reads no other sentence. An order in the chat, also an exact one, makes the agent ask at once. It is never the end of it.
- So no older yes, and no answer to something else, can fit. Where the agent uses the number for something else after the question, the yes does not count.
- What the person sends after the yes takes it back, also a message that still waits.

**How SE knows that the person said it.** Two witnesses must agree, on the answer and on the question.

1. The hooks of Claude Code. One brings each prompt before the model reads it. One brings the agent's last message at the end of its turn (`Stop`, `last_assistant_message`). The hook of a prompt cannot tell who sent it: it also runs for scheduled tasks and for messages of other sessions (code.claude.com/docs/en/hooks, UserPromptSubmit).
2. The record of the session. It names the sender of each prompt. SE reads it at the first tool call after the prompt, before that tool runs.

The forms in the record, as the dispatcher's session found them where the person types on a phone:

- A message to a session at rest: a row "user" with `origin.kind` "human" and `turnOrigin` "human". It counts.
- A message while the agent works: an attachment `queued_command` with `origin.kind` "human" and `humanTurn`. It counts.
- A tapped button or suggestion: the same with `textNotTyped` or `mayNotBeTyped`. It does not count; the same yes, typed, does.
- A notice, a scheduled task, another session, a subagent: another origin. A summary, a tool result, a row of the queue: no origin. None of them counts.

An unknown or missing mark is a no. After a restart of SE the open questions are gone, and the agent asks again.

**Why not the question tool of Claude Code.** A tap would be simpler for the person. But a hook can answer that tool for the user, with the field `answers` (code.claude.com/docs/en/hooks, "Tools that require user interaction"). SE could not tell such an answer from a tap. If Claude Code marks one day who answered, the tap can come in front of the number.

**Which project.** The folder in which the command runs names it, and the person sees it in the question. Where the session stands above one SE project, the agent's tool finds that one. Above several, SE names them, and the agent runs the command in the folder of the one that is meant.

**After it.** The log and `se.yaml` get the answer and the question as the reason, never the words of the agent. SE names the old value. To go back, the person asks for it.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| D1 | Are all interfaces named? | yes |  | The request `cfg/set` (`se/internal/settings`), the hook route (`se/internal/agent/bridgehead`), the record of the session (`se/internal/io/harness`, `Lines`), the tool `se_cfg_set`. |
| D2 | Does it change a contract? | yes |  | `cfg/set` keeps its form. The settings message has the new field `project`. A question of SE is the error `cfg-053`; the tool and the shell show it as a question and not as a refusal. |
| D3 | Which traps could sink the implementation? | yes |  | 1. The form of the record is internal to Claude Code and changes between versions (code.claude.com/docs/en/sessions). SE takes only the marks it knows, so a change opens nothing, but then no yes counts. A test holds each form. 2. The record can lag: SE waits up to half a second, then asks again. 3. An agent that forges both a hook call and the record from its shell gets through. Perhaps one that starts a second `claude` there does too; nobody tried it. DEC-U42 accepts the same risk for typed commands. A forged row can also take a waiting message of the person out of the queue. 4. An agent that renames a project, or swaps the contents of two, makes the name in the question lie. SE does not see that. 5. Not tried: Windows, a real agent, a real phone. |
| D4 | Will the implementation be trivial? | no |  | It is built on `provisional/settings-by-word`; the words of the requirements are open. |
| D5 | Can the implementation run in an API session? | yes |  | It needs only your answer. |
| D7 | Does the module state only things about itself? | yes |  | The help entries "settings by word" and "auto mode" stand in the manifest of Settings, and Help collects them. |

**Auto mode.** SE cannot switch it off. The documentation of Claude Code says:

- Naming the action and its target in the chat can clear a block. A general word is often not enough (code.claude.com/docs/en/permission-modes, "Approvals you state in conversation").
- In the mobile app, + and then Permission changes the mode. A cloud session offers Accept edits, Plan and Auto (the same page, "Switch permission modes").
- The rules of auto mode are not read from the settings of the project. Their editor is the command `/permissions` in the terminal program (code.claude.com/docs/en/auto-mode-config). The pages name no way to change them on a phone.

### Choices

| ID | Choice | Instead of | Why |
| --- | --- | --- | --- |

### For the builder

- CH1. Hook and record must agree. Not: one of them alone. The hook does not know the sender, and a program can write into the record.
- CH2. One question with a number for each change. Not: reading the person's sentences. Four rounds of a second agent found 47 ways to trick or to block a reader of sentences. In the one question it found 8, and 7 of them are closed and are tests.
- CH3. Two digits. Not: letters, or a plain yes. Digits are quick on a phone and can be dictated; a plain yes can belong to something else.
- CH4. The typed answer alone. Not: the question tool with a tap. See above.
- CH5. These never go by word: `guard.settings.*`, `guard.acts.reserved`, `guard.shell.unparsed`, `guard.shell.inline-code`, `guard.shell.nested`, `guard.shell.old-shell`, `guard.files.outside`, `guard.files.link-outside`, `tests.command`, `release.branch`, `private.list`, patterns, batches and values of more than one word. Not: all settings. They hold this lock or lead around it, or the question could not say them plainly. The list stands in one place, and a test finds a new guard over the settings that is missing there.
- CH9. A decided fix goes into `main` in three small steps, text only here: see below. Not: switching off `guard.git.flow-merge`. That guard off lets every agent of the project merge past the flow.

**CH9, a decided fix into `main` without a computer.** What is missing today:

- `guard.git.flow-merge` lets no agent merge. Only the merge of the flow does, after your yes.
- A fix that you decided and that is built still needs two blesses: one for the design, one for the output.
- Both are given in the cockpit, a page that needs a GitHub token on each device. An agent opens a pull request only when you ask for one.

The smallest set, each in an issue of its own:

1. The flow takes the typed yes as the bless, with the proof of this issue: "Bring #N into main? To do it, type: yes 47."
2. For a fix that is built, green, and shown to you in that question, this one yes counts for design and output. The flow's own merge then runs, so the guard stays on.
3. The text of the question names the issue, the commit and the check. A new commit needs a new yes.

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |
| OP1 | May such a yes also switch off a guard, a rule that stops agents, for the whole project? | Today that needs a page or a computer. | decision | Yes, and your phone is enough; or no, and guards stay locked there. | Yes. | person |

The new words, if OP1 is a yes. They change F11, F51, F64, Q20 and DEC22. The person's words of 27 December: "The whole point is that you can change the cfg." And: "I don't think I can do this from the phone. This is a defect. You need to fix this and garden it with tests and a user story."

- F11.a, added: "An agent changes a setting only after the person typed yes, with its number, to the question of SE for exactly this change. The question names the project, the key, the old and the new value. SE finds the answer itself."
- F11.d: "Changing a project setting is a reserved act (F64). The person does it on a page, in the shell, or with a typed yes to the question of SE (F11.a)."
- F11.i: "A guard is a setting. Changing it needs a reason and is a reserved act. With a typed yes, the answer and its question are the reason. The settings that hold this rule change only by the person's own command."
- F51.c: "Only a person overrides a guard: by command, or one guard with a typed yes to the question of SE (F11.a). Every guard at once needs the command."
- F64.a, added: "A typed yes to the question of SE, found by SE itself, is a proof of the person for a setting." F64.c, added: "An agent that carries out such a yes is no other actor."
- Q20, last sentence: "Reserved acts are made on an SE page, at the shell, or for a setting with a typed yes to the question of SE; never on the word of an agent."
- DEC22, Binds: "A chat message counts as a person only when SE finds it typed by the person as the yes to its own question for exactly this act."

Bottom line: SE asks one question for one change, and only a yes that the person typed, with its number, does it.
