---
# The one message a researcher sends SE's session once its report's deck is published
# (src/agents/researcher.md step 7): a relay, never a question, as the person decides the
# recommendation and SE brings it to them. Its schema is generated into scripts/interfaces/;
# `work_tickets.py message write research-done` writes it. components/template's package doc
# owns this note's format.
name: research-done
version: 1.0.0
kind: interface
reader: fleet
says: "A researcher's relay to SE: the question's topic, the report's link, and what SE brings to the person."
tags: ["message", "research", "report"]
message: "research done: {topic}, report {link}; the person decides: {decision}"
applies:
  actions: ["message.send"]
  marker_pattern: "research done: .+, report .+; the person decides: .+"
rules:
  required: refuse
fields:
  - name: topic
    kind: line
    required: true
    says: "The question's topic, the report's title."
  - name: link
    kind: line
    required: true
    says: "The link of the report's published deck."
  - name: decision
    kind: line
    required: true
    says: "The recommendation's decision in one line, for SE to bring to the person."
example:
  fields:
    topic: "Hand-offs between agent sessions"
    link: "https://example.com/artifact/1"
    decision: "typed messages or free text"
---
