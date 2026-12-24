# A form that you fill in inside the Claude app

**Bottom line.** For an owner who works only in the cloud, the form can be a private page of the Claude app, also on the phone. Save
stores the answers beside the page, the agent fetches them, and SE writes them into the document through the same check as today. SE makes
the page; the agent puts it online, for SE cannot. One thing is weaker than at your own computer: Save does not wake the agent by itself.
Nothing of this is built.

## What you would do

You open the page from the chat, fill in the form and press Save. Then you say in the chat that it is filled, in one word. A form is no issue.

## Who does what

| Step | Who | How |
|---|---|---|
| 1. Make the page | SE | `se form <document>` in a cloud session makes one HTML file, as today. Its Save knows the store of the app too. |
| 2. Put it online, private | Agent | It publishes the file as an artifact, visible to the owner alone, with a store that only the owner reads and writes. |
| 3. Fill it in | You | Save stores the answers, your name and your comment. |
| 4. Fetch the answers | Agent | It reads the store into a file. |
| 5. Write them into the document | SE | `se form <page> --answers <file>`: SE puts the answers into the page that it made, and reads that as a form that came back. One check, the same refusals. |

SE's part is small: Save for the store, the option `--answers`, the setting below, and the words that tell the agent the steps. A list of the fields
is not needed: the page holds the answers as one block, with their kinds, and SE knows the template.

## What must not leave the machine

The page holds the text of the template and the values that are in the document already. They go to the servers of the app. A project may forbid that.

- A project setting, `pages.app`, off by default. The owner turns it on for a project of their own; an agent cannot.
- While it is off, `se form` gives the file, and its answer names no other way.
- The private pattern scrub runs over the page first. A hit stops it, and the file stays the way.
- The key of an open form at your computer never goes into such a page.

## What was tried, and what was not

| Claim | How it stands |
|---|---|
| People fill in such a page on a phone | Reported to me: the owner answered 65 questions that way, also without a network. I did not see it. |
| SE's own form runs as such a page | In part. Its Save gave the right answers in a browser, against a stand-in for the store. The page is online as a private trial with made-up data, and nobody pressed Save there yet. |
| The agent writes to the store and reads it back, with quotes and signs whole | Tried, with the real store. |
| SE writes the fetched answers into a document | Not tried: the permission check of the session stopped that step. The reader of a returned form does the same work today and has its tests. |
| An open page keeps what you typed without a network | Not tried with this form. |

## Limits of the app that shape the form

- Storing does not wake the agent. A comment to Claude on the page does, and so does a word in the chat. An agent could also look every few minutes, which costs tokens.
- One stored document holds 256 KB, so the answers are stored, and not the whole page.
- The page may not start a download or use the microphone unless it asks for it. So the way of today, where Save makes a file, does not work inside
  the app. Dictation needs the way of the app, or the microphone of the phone's keyboard.
- Another harness has no such page. There the file stays the way.

## Decisions for the owner

| Question | My proposal | If no |
|---|---|---|
| May SE's forms go to the app at all? | Yes, in projects where you turn it on. | The file stays the one way in the cloud. |
| Is one word in the chat after Save good enough? | Yes, at first. | The agent looks every few minutes while a form is open. |
| How long does the page stay? | The agent empties the store once the answers are in the document. The page itself goes when you ask for it. | Old answers stay online, private. |

The next step is one trial by the owner: open the page, press Save, say so in the chat.
