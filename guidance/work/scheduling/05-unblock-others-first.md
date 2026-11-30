---
name: scheduling-unblock-others-first
description: 'scheduling: Unblock others first.'
---

## Unblock others first

Issues are atomic, a box runs a batch of them, and what others wait on lands first. The person,
29 Nov: "first of all, make sure you are not blocking anybody else. That's the first thing you
should do. And then you can do stuff that doesn't block anybody."

- **Issues are atomic:** a new feature is its own issue, and so is a bug fix, labelled `fix`,
  which rides on the box that holds its part ([Atomic issues, batched boxes](04-atomic-issues-batched-boxes.md)).
- **Dependencies are GitHub's native links**, each meaning the whole issue: as issues are atomic,
  no link needs a note, and no body text repeats it. The person: "I feel like issues in GitHub
  have a way of being, like there is metadata that you can use to see if they are blocked by
  something else, right?"
- **Unblock others first:** a box delivers the issue another issue or box waits on before the
  rest of its batch.
- **The split of scope:** a worker's scope is its own batch, SE's is the whole system, and SE
  does not do the work. The person: "Like a worker, the scope of a worker is its own work, not
  the whole system. The scope of SE is the whole system, but it doesn't do the work."
  - SE creates every dependency link when it files an issue, or when it changes one that others
    then depend on.
  - A worker reads only its issues and never searches for dependents; a dependency it finds
    during work goes to SE.
