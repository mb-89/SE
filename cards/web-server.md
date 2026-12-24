# A form that a person fills in at their computer

**Bottom line.** You open a link, fill in the form and press Save. The answers are in the document, and the agent goes on by itself. SE has no
second server for it: the local port that the hooks use shows the form. In a cloud session you still get the form as a file, and SE says so.
No issue changed; the table below says what I propose for each.

## Which way applies where

| Where SE runs | What you get | What you do after Save |
|---|---|---|
| On the computer where your browser is | a link | nothing |
| In a cloud session | a file | you put the file into the chat |
| On a computer that you reach by SSH | a file | you put the file into the chat |
| On your computer, with no local port open | a file, and the reason | you put the file into the chat |
| At a colleague who has no SE | a file (`se snapshot`) | the colleague sends it back |

`se form <document>` picks the way, and its answer names it. If SE stops while you type, or refuses a Save, the page makes the file, so nothing is lost.

## Where the reason stands

- UC21 "Fill in a form": the use case that was missing. It holds the table of who gives what to whom, with the name of each contract.
- IF4.h "Forms", with its tests. The tests name IF4.h, and `se trace IF4.h` leads from them to UC21 and to stories 2 and 3.
- DEC-U91, with your words. DEC-U90 "SE serves no page" stays for every other page.

## What of the old code came back

The behaviour came back, and none of the old files. The old code started one `obs-html serve` for each page, with a port and a list of its
own. It opened no form: no command reached it. Issue #2661 had the better plan, blessed by the integrator for you: the pages are routes of the local port. That is built now,
for forms alone. Comments of a returned copy have come in through `se form` since then.

## The closed issues

| Issue | Proposal | Why |
|---|---|---|
| The pages that SE serves (#2661) | Live again, or a new one with a smaller text: "A form at the computer". This branch is its output. | Its plan for the server is what forms need. Its live cockpit, its browser start and its `se open` stay out. |
| A press on a page that confirms an act of yours (#2563) | Stays closed. | A bless, a gate and a release are issues. A form is none of these acts, and Save proves no person. |
| A page that shows and changes the settings (#2570) | Stays closed. | You type a setting in the chat, or change it in the shell. No form of a step needs it. |

If you want the settings on a page too: a page of values is close to a form. What is missing is the proof that you pressed the button.

## The four waiting designs

| Issue | What it must say now |
|---|---|
| SE reads and checks a form that came back (#2559) | Built. "The button Send of an open form" is Save, through `pages/served`, with the same check. Its open point OP1 is answered: yes, for forms. Not blocked by #2661 any more. |
| The page of a form, with its Save (#2560) | Its part "Send" is built: one button, Save, which sends or makes the file. `se open form-...` is `se form form-... --to <file>`. Left: a wrong answer is marked at its field. Today a list at the button names it. OP1 is answered: yes, for forms. |
| One menu and one filter on all pages of SE (#2564) | The menu "Pages" goes: SE shows one form at a time, and no other page. What is left is the one filter language (IF4.e). A smaller issue with that title is enough. |
| The retro report as a page that you answer (#2572) | You answer the decisions of a retro on its issue, and `se retro answer` reads them there. So the page needs no keys and no Send, and its text must drop #2563. #2614 still describes the page with keys and needs the same change. Left: the report names the gap of the field reports. |

#2988 "SE has no web server" is still open. Its text must say: the old code is gone, and a form has a way of its own (DEC-U91).

## Decisions of mine, provisional

| Decision | If you say no |
|---|---|
| SE gives a link and starts no browser. | SE opens the browser itself. That needs one more door, about 60 lines. |
| The link lasts two hours, and ends when the form is complete. | One number changes. |
| Each Save wakes the agent, also when an answer is open or wrong. The page stays open for a correction. | The agent waits until the form is complete. A question that you leave open on purpose then holds it. |
| The agent waits with a command in the background, `se form wait`. | Without it you say "filled" in the chat; the answers are in the document either way. |
| An item outside `docs/`, such as a requirement of SE itself, gets no form. It was so for the file too, but the refusal came after you had filled it in. It comes first now. | Forms may write every item of the project. That is a change of who owns which file. |
| A comment becomes a note at the first Save, and its field is empty after it. | Each Save makes one more note of the same comment. |
| A complete form takes Saves for one more minute, for words that you typed meanwhile. | Such words go into a file. |
| A long random key in the address is the protection. The wait has a name of its own that opens no page, so another user of the computer does not see the key. A program that runs as you can read the page. | A page asks for a second secret, which you type. |

## What it does not do

- When SE is updated or ends while a form is open, the link ends. Save then makes the file.
- A project with no open session: SE ends after 30 minutes without use, and the link with it.
- Windows was not tried. The port and the wait are the ones that the hooks use there.
