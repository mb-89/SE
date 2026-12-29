---
id: IF4
template: se-std/item/requirement
kind: requirement
type: interface
qualities: [interaction capability]
phases: ["4", 5a]
from: [UC1 to UC9, UC11 to UC17]
---

You and the SE developer. SE shall talk to a person through these channels; the SE developer uses the same ones:

a. Chat: the agent's chat: the status bar (spike SP6; until it holds, a start report), the next step, refusals with cause and remedy (Q5), progress (Q15), commands (`/se:<command>`), help (`/se:help`), notes.

b. Commands: each command declares what it does in the shell (`se <command>`), in a session (`/se:<command>`) and as an agent tool, and appears only where it declares something. A command exists only where it has a mechanical part; the rest is plain words to the agent (Q20).

c. Pages: HTML pages on one base page template: one style everywhere, each template rendered as a view and a form, usable offline, saved with its data. The pages: cockpit, which the flow tool brings (the plan and its bless, backlogging, the progress map, the queue, the process view with the gates and their bless, the trace, the settings (F11)), work item page, template form, retro report, benchmark ask, release confirmation, documentation. Each page's usage is in the stories (6.1).

d. Install line: one line in the README (F1.a).

e. Filter: every list in the shell, the session and the pages takes one filter language: words, `name: value`, `and`, `or`, `not`, brackets, wildcards and regular expressions.

f. Cloud: every act of a person is reachable without a shell: as a session command or on a page.

g. Dictation: every field where a person writes in SE's pages takes dictation: a microphone button uses the browser's speech recognition (Chrome, Safari, Edge); where there is none, it says how to use the device's own dictation. SE ships no speech model.

## Verification

a, b. Test per facet

c. Test: every template renders as a view and a form from the base; demonstration per page

d. Demonstration (Q4)

e. Test: one filter gives the same items in the shell, the session and the cockpit

f. Inspection: each act of a person in the stories has a session command or a page

g. Test with the speech API faked: the dictated text lands in the field, and a browser without it shows the hint; demonstration on a phone

## Why

One way to talk, one look for every page

## Adds

The four channels, commands that declare their places, the page set on one base template, one filter language, every act reachable without a shell

## Decided since 21 December

21 December, in the message of `d29a748cd`: SE changes over to the flow tool and drops what it replaces, its own cockpit with it. The words before:

- c of the text: "The pages: cockpit (the plan and its bless,"

## Proposed, not decided

Agents changed the text in later commits. No person decided on what follows, so it is no part of the requirement above.

- `7903d5091` (21 December) splits sentences in the text (a, g). Only punctuation, the order and small words differ.
- `7903d5091` (21 December) splits sentences and changes words in c of the text, in part: "Pages: HTML pages on one base page template. They have one style everywhere, each template rendered as a view and a form, usable offline, saved with its data. The pages: cockpit, work item page, template form, retro report, benchmark ask, release confirmation, documentation. The cockpit holds the plan and its bless, backlogging, the progress map and the queue. The cockpit also holds the process view with the gates and their bless, the trace, the settings (F11)."
- `280ab2b08` (22 December), From: UC1 to UC9, UC11 to UC17, every; b: Without an agent, every; c: UC4, Without an agent, every; g: UC4, Efficiency, every. The commit says of itself that the person did not bless it.

What SE does today and the text does not say. No person decided it, so it is no part of the requirement above. Found on 29 December:

- c of the text: nobody compared whether the cockpit of the flow tool holds each part that the text names. The steps with their states stand in `se status`.
