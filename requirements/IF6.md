---
id: IF6
template: se-std/item/requirement
kind: requirement
type: interface
phases: [5a, "6"]
from: [UC1, UC2, UC7, UC9, UC12, UC14, UC15]
---

Version control and its host. SE shall keep the project in Git on GitHub:

a. Git: commits, branches, trailers and tags. The dev branch is `main`, the default branch; releases go to the branch `release`.

b. Plan and progress: GitHub issues hold the plan and its progress: one issue per work package, blocked-by links for the order, the assignee for whose turn it is. Each package's design input and output, with their blesses, are written into its issue body in a shape agents read and the cockpit renders as HTML. The flow tool hands out the work and reads its queue with conditional requests. SE closes an issue, after its package's pull request is merged; agents may close issues. A pull request names its issue without a closing keyword.

c. Repository: results and permanent documentation go into the repository, which stands on its own without the issues. Issues may refer to the repository; the repository refers to an issue only with good reason, and a decision taken in an issue is written down as a decision in the repository.

d. Host: pull requests, releases, pages (F15.f). A project needs a GitHub remote; SE works neither offline nor with another host.

e. Layout: the repository's layout and how a person works with it.

As defined in chapter 6.1.

## Verification

Test per facet against the Git and GitHub fakes; once against GitHub; test: the flow tool's repeated reads are conditional (ETag); inspection: the repository's documentation reads without the issues; test: SE closes an issue only after its package's pull request is merged

## Why

The repository holds the results and the lasting documentation; GitHub issues hold the plan, its progress and the package work

## Adds

What SE uses of Git and GitHub; plan, progress and package work in issues, lasting documentation in the repository

## Decided since 21 December

28 December, said in a chat; Git shows only this note: agents may close issues, and SE does not block it. The words before:

- b of the text: "Only SE closes an issue, after its package's pull request is merged; agents cannot close issues."
- the verification: "test: an issue closes only after its package's pull request is merged"

24 December, an answer of the person in `ch5/i2/decisions-2026-12-24.md`: the flow tool hands out the work (q39). The words before:

- b of the text: "The dispatcher reads its queue with conditional requests."
- the verification: "test: the dispatcher's repeated reads are conditional (ETag)"

## Proposed, not decided

Agents changed the text in later commits. No person decided on what follows, so it is no part of the requirement above.

- `7903d5091` (21 December) splits sentences in the text (b, c) and in the verification. Only punctuation, the order and small words differ.
- `280ab2b08` (22 December), From: UC1, UC2, UC7, UC9, UC12, UC14, UC15, every; b: UC15; c: UC2, Without an agent; d: UC7. The commit says of itself that the person did not bless it.

What SE does today and the text does not say. No person decided it, so it is no part of the requirement above. Found on 29 December:

- b of the text: the flow tool closes an issue after its merge, and not SE. SE's own code that wrote issues stays out (q38).
- b of the text: SE's code that opens a pull request writes a closing line into it. It has no caller.
