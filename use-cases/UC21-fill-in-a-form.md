---
kind: use-case
id: UC21
title: "Fill in a form"
traces: [Story 2, Story 3]
---

# UC21 Fill in a form

Main path: a step or a document needs values that only you know. The agent gives you a link. You open it in the browser of your own computer, and fill in the fields. You press Save. SE checks each answer against the template and writes it into the document. The agent hears of it and goes on by itself; you write nothing in the chat.
Variations: SE runs on another machine than your browser, as in a cloud session: the agent gives you the form as a file. You fill it in, press Save, and put the file into the chat. You want to correct an answer: the page stays open while a question is open, and you press Save again. You fill in a form without an agent: the answers go into the document in the same way. A colleague fills it in: they get the file (UC17).
Failures: an answer is not allowed: the page names it and says what is allowed; the good answers are saved. SE does not answer any more when you press Save: the page saves itself as a file, so nothing that you typed is lost. Nobody waits for the form: the page says that you tell the agent in the chat. Somebody changed the document meanwhile: a value that both changed stays, and the page names it.
From: the forms of chapters 5 to 7, and the loss of the web server that carried them (DEC-U91).
Relies on: A1, DEP4.
Touches: You, Agent.

Who gives what to whom:

| Supplier | Input | Process | Output | Customer |
|---|---|---|---|---|
| Agent | which step, document or template | SE makes the form (`pages/form`) | a link, or a file where the browser does not reach SE | You |
| Agent hook port | a free address on this computer | SE opens one address for the form (`door/page`) | the link with its key | You |
| You | the values that only you know | SE checks and writes them (`pages/served`) | the document with your answers, and each open question | the step, and the next one |
| SE | what came with Save | SE ends the wait (`pages/filled`) | what was saved, and what is still open | Agent |

A change that takes one of these outputs away leaves its customer with nothing.
