---
# The person's one page of the work queue: the head item first, with its step and the guidance and
# templates it names, then the ordered queue, then how much was read and since when. `se work-queue`
# at a terminal fills it through scripts/work_queue_page.py and builds it with obs-html into one page
# under the system's temporary folder (components/README.md "The work queue"). scripts/templates.py's
# docstring owns this note's format.
name: work-queue
version: 1.0.0
kind: document
reader: owner
says: "What to do next: the head item and its step first, then the ordered queue, then the read it stands on."
tags: ["work-queue"]
applies:
  actions: ["deck.build"]
  marker: <!-- se:work-queue -->
  order: 30
rules:
  required: refuse
fields:
  - name: head
    kind: text
    required: true
  - name: queue
    kind: list
    required: true
    none_ok: true
  - name: read
    kind: text
    required: true
example:
  fields:
    head: "Needs you: alice/app#12 decide the layout. Step: decide it with SE. Templates: decision."
    queue:
      - "Owner steps: alice/app#14 rotate the token"
    read: "Complete: 2 issues and 1 pull request open in alice/app, read whole."
---
## Next

<!-- head: The head item: its place, its link, its step, and the guidance and templates it names. -->

## The queue

<!-- queue: Every item after the head, one a line in its order with its place, or None. -->

## Read

<!-- read: Whether the read was complete, the repositories read and since when. -->
