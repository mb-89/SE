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

**One question for you:** may your own typed words in the chat change a setting, also a guard, and also for the whole project?

**My proposal: yes.** You asked for it on 27 December, from your phone. You wrote: "The whole point is that you can change the cfg." When SE refused, you wrote: "I don't think I can do this from the phone. This is a defect. You need to fix this and garden it with tests and a user story."

Your older rules say the opposite for guards and for the project: only a page or a shell counts. A yes changes these rules (F11, F51, F64, Q20 and DEC22). The new words stand at the end (OP1).

What you will see:

- You write "Set guard.git.flow-merge to off for the project". The agent does it, and SE tells it the old value and the sentence that goes back.
- You write something wider, like "nothing here should be blocked". Nothing changes. The agent asks one question: "Set guard.git.flow-merge from block to off for the project SE?" You type "yes".
- Your phone session stands in a folder above several checkouts. With one SE project there, "the project" is that one, and the answer says its name. With more, you name it, or the agent asks.
- SE looks up what you typed. It does not take the agent's word for it. Words from a file, a web page, an issue, another session or a notice never count. A yes that you sent before the question went out does not count, and neither does a tapped button: an agent can write its text.
- In doubt SE refuses, and the agent asks again. That happens also when you write anything more before the agent acts.
- This stops a mistake of an agent. It stops no fraud: the record that SE reads lies where the agent works.

What stays as it is:

- For several settings at once, and for the settings that hold this lock, you type the command yourself.
- A setting for the project stands in `se.yaml`. Other sessions get it when that file is in `main`.
- SE cannot switch off auto mode, the permission check of Claude Code. The help now says what you can do about it on a phone.

If no: SE stays as it is, and on a phone you can change no guard.

The way of a decided fix into `main` without a computer is only described here (CH9). It needs an issue of its own.

Outcome: a setting changes when the person's own typed words order exactly this change, and in no other case where an agent asks.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | "The person's own typed words change a setting." |
| O2 | Which checks show it is done? | yes |  | F11.a, F11.d: `TestThePersonsOrderWorks`, `TestAnOrderInTheChatOpensAGuard`. F11.g: `TestAWideWordAsksOneShortQuestion`, `TestAYesToTheQuestionWorks`. F64.c, F51.c: `TestTheAgentAloneIsRefused`, `TestWordsOfNoPersonAreRefused`, `TestAnAnswerOlderThanItsQuestionIsRefused`, `TestATappedAnswerIsNoTypedWord`, `TestWhatNeverGoesByWord`, `TestNoGuardOfTheSettingsGoesByWord`. On a phone: `TestAMessageWhileTheAgentWorksCounts`. The tricks of a second agent, in three rounds: `words_tricks_test.go`, `words_tricks2_test.go` and `words_tricks3_test.go` in `se/internal/settings`, `words_tricks_test.go` in `se/cmd/se`. F11.c, F51.d: the reason in the log and in `se.yaml` is the person's words. Q20: the walks `TestStory31ChangeASettingByWord` and `TestStory31AboveSeveralCheckouts` go through all of it on the installed program, with the stand-in for the agent. |
| O3 | Do the run flags follow the criteria? | yes |  | After your answer an agent can do the rest. Not trivial: it is a lock, and requirements change. |

Bottom line: one answer from you; I recommend yes.

## Design

**Why SE refused.** Story 3.1 says two things: you may ask the agent in plain words for a chat setting, and "never the agent". The code follows the second one, for every setting. Its comments name C39, a contract of the old SE; `work.md` has no C39. F11.a and F11.d let an asked agent change a chat setting, so there the code is wrong. For guards and the project the requirements themselves forbid it (OP1).

**How SE knows that you said it.** Two witnesses must agree, on your message and on the question that you answered.

1. The hooks of Claude Code. One brings each prompt to SE before the model reads it. One brings the agent's last message at the end of its turn (`Stop`, `last_assistant_message`). The hook of a prompt cannot tell who sent it: it also runs for scheduled tasks and for messages of other sessions (code.claude.com/docs/en/hooks, UserPromptSubmit).
2. The record of the session. It names the sender of each prompt. SE reads it at the first tool call after the prompt, before that tool runs.

The forms in the record, as the dispatcher's session found them where you type on your phone:

- Your message to a session at rest: a row "user" with `origin.kind` "human" and `turnOrigin` "human". It counts.
- Your message while the agent works: an attachment `queued_command` with `origin.kind` "human" and `humanTurn`. Its time is when you sent it. It counts.
- A tapped button or suggestion: the same with `textNotTyped` or `mayNotBeTyped`. It does not count. The yes that you type to the question after it does.
- A notice, a scheduled task, another session, a subagent: another origin. A summary, a tool result, a row of the queue: no origin. None of them counts.

A message of a person with a missing or unknown mark orders nothing, but it takes an earlier order back. A prompt with no row, and an SE that started again since are refused.

**What counts as an order.** Your last message, once.

- The whole message is one plain order: a verb first, then one key, one value of one word, and a place if you name one. SE knows a short list of words. A reason, a condition, a doubt, a quote or a second matter makes it no plain order.
- Or the whole message is a plain yes, and the agent's last message was the question and nothing else. The question has fixed words. It went out before you sent the yes; the time you sent it counts, not the time it arrived.

**Where and how long.** This chat, until it ends, when you name no place. The project, until you change it back, when your words say so.

**Which project.** The folder in which the command runs names it. SE compares that with where your session stands, which it reads from the name of the record's folder, never from where the shell went.

- Your session stands in a project: "the project" is that one.
- It stands above one SE project, the only one that ever stood there in this chat, and SE heard the session start: that one. After a restart of SE or a resume it cannot know that, and the agent asks.
- A project whose folder was moved or replaced in this chat takes no order by word, for its name can mislead.
- Anything else, also a link or a project in a project: the question. It names the project, the key, the old value and the new one, so your yes covers exactly these.

**After it.** The log and `se.yaml` get your words as the reason, never the agent's. The answer names the old value and the one way back: the same sentence with the old value.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| D1 | Are all interfaces named? | yes |  | The request `cfg/set` (`se/internal/settings`), the hook route (`se/internal/agent/bridgehead`), the record of the session (`se/internal/io/harness`, `Lines`), the tool `se_cfg_set`. |
| D2 | Does it change a contract? | yes |  | `cfg/set` keeps its form. Its error example "project scope from an agent" says now that no typed word of the person asks for it. |
| D3 | Which traps could sink the implementation? | yes |  | 1. The form of the record is internal to Claude Code and changes between versions (code.claude.com/docs/en/sessions). SE takes only the marks it knows, so a change makes SE refuse, and opens nothing. A test holds each form. 2. The record can lag: SE waits up to half a second, then refuses. 3. A row of the queue waits, or you wrote something after the order: SE refuses. 4. An agent makes, removes or links a project, so that "the project" means another one. Every project that ever stood there in this chat counts. With more than one, the agent asks. 5. An agent that forges both a hook call and the record from its shell gets through. Perhaps one that starts a second `claude` there with your words does too; nobody tried it. DEC-U42 accepts the same risk for typed commands. 6. A phone whose clock is behind: a yes looks older than its question and does not count. A plain order does. 7. The agent can write before the question that your answer will mean something more. SE looks for the words of a yes and for question marks there, and cannot find every such sentence. The question itself still stands alone. |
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
| CH1 | Hook and record must agree. | One of them alone | The hook does not know the sender, and a program can write into the record. |
| CH2 | A short list of known words. | A list of forbidden words, or a model that judges | What SE does not know leads to one question, not to a change. |
| CH3 | The question has fixed words, last and alone. | Any question that names the setting | A yes to two questions at once does not say which one. With another old value in force, the question is another one. |
| CH4 | Only the last message counts, once. | An order that holds for some minutes, unless a later message takes it back | SE cannot tell safely that "wait, leave it" takes it back and "thanks" does not. A second message costs you one typed yes. |
| CH5 | This chat, when you name no place. | The project | The smaller change; it ends by itself. |
| CH6 | These never go by word: `guard.settings.*`, `guard.acts.reserved`, `guard.shell.unparsed`, `guard.shell.inline-code`, `guard.shell.nested`, `guard.shell.old-shell`, `guard.files.outside`, `guard.files.link-outside`, `tests.command`, `release.branch`, `private.list`, patterns and batches. | All settings | They hold this lock or lead around it. The list stands in one place, and a test finds a new guard over the settings that is missing there. |
| CH7 | An answer in a question box, and a tapped button, do not count. | Counting them | The agent writes the text of the box and of the button. It asks in plain text, and you type the yes. |
| CH8 | One way back: the same sentence with the old value. | A second command for it | One form to remember. |
| CH9 | A decided fix goes into `main` in three small steps, text only here: see below. | Switching off `guard.git.flow-merge` | That guard off lets every agent of the project merge past the flow. |

**CH9, a decided fix into `main` without a computer.** What is missing today:

- `guard.git.flow-merge` lets no agent merge. Only the merge of the flow does, after your yes.
- A fix that you decided and that is built still needs two blesses: one for the design, one for the output.
- Both are given in the cockpit, a page that needs a GitHub token on each device. An agent opens a pull request only when you ask for one.

The smallest set, each in an issue of its own:

1. The flow takes your typed words as the bless, with the proof of this issue. The agent asks "Bring #N into main?", and you say yes. Your answers on #2995 already go this way.
2. For a fix that is built, green, and shown to you in that question, this one yes counts for design and output. The flow's own merge then runs, so the guard stays on.
3. The text of the question names the issue, the commit and the check. A new commit needs a new yes.

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |
| OP1 | The requirements say the opposite. | F11.d, F11.i, F51.c, F64.a, F64.c, Q20 and DEC22 keep guards and project settings off the chat. | decision | The new words or the old ones: a requirement is yours to change. | Your yes to the new words below. | person |

The new words for OP1:

- F11.a, added: "An agent changes a setting only when the person's own typed words in that chat order exactly this change, or say yes to the one question that names the project, the key, the old and the new value. SE finds the words itself."
- F11.d: "Changing a project setting is a reserved act (F64). The person does it on a page, in the shell, or with their own typed words (F11.a)."
- F11.i: "A guard is a setting. Changing it needs a reason and is a reserved act. By word, the person's words are the reason. The guards that hold this rule change only by the person's own command."
- F51.c: "Only a person overrides a guard: by command, or one guard with their own typed words (F11.a). Every guard at once needs the command."
- F64.a, added: "The person's typed words, found by SE, are a proof of the person for a setting." F64.c, added: "An agent that carries out such words is no other actor."
- Q20, last sentence: "Reserved acts are made on an SE page, at the shell, or for a setting with the person's own typed words; never on the word of an agent."
- DEC22, Binds: "A chat message counts as a person only when SE finds it typed by the person and it orders exactly this act."

Bottom line: SE finds your words itself, asks one question when they are not exact, and refuses in doubt.
