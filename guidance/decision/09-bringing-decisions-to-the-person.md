---
name: decision-bringing-decisions-to-the-person
description: 'decision: Bringing decisions to the person.'
---

## Bringing decisions to the person

The decisions the person must bless go to them as one deck, in one turn. `se render deck`, the `se`
binary's render component, builds standalone HTML and reads answers, `--se <se>` naming SE's checkout;
its package, components/render/deck, owns what each command does.
Never start a server or serve a deck.

A deck may also carry record chapters, notes without a bless request and without a `pugh` fence, such as
what was decided without the person and their [tasks](08-tasks-for-the-person.md), beside at least one decision.
Every chapter with a bless request is a decision note: `se render deck build` refuses one without the note's
sections and its `pugh` fence, so no deck brings the person a decision in prose.

Independent answers are separate notes, one page each. Where a topic holds several answers the
person could each give while leaving the others open, it becomes one note per answer, never one
page with a table of answers, which makes the person answer everything at once. Answers that
make sense only together, such as an option and the setting it needs, stay one note.

1. Write the decision notes and their manifest into a scratch directory `<notes>`, then run
   `se render deck build --se <se> <notes> --destination <deck>.html --host <host>`.
   - `<host>` selects the deck adapter: `claude-app`, `claude-code` or `copilot`
     (`local` for any other).
   - Its chapters and their versions are in `<deck>.document.json` beside it, the obs Document it
     was built from; never decode the built page for them.
2. Hand the deck to the person where they are, and end your turn; their answers arrive later, and
   nothing waits on them:
   - **The Claude app** (cloud and mobile), `--host claude-app`: publish `<deck>.html` with the
     Artifact tool and the capabilities the deck command names, `artifact`, full-form `comments`
     and `downloads`, and send the person its link.
     - The publish's result says whether this session watches the artifact; where it does not,
       watch it with the `ArtifactComments` tool before sending the link, or no session can take
       the person's message (the deck tells them "No Claude session is listening").
     - Their Send sends the answers to Claude as a comment first, then saves `answers.json` into
       the artifact; either wakes this session.
     - Read `answers.json` with the Artifact tool's `read` and `path: "answers.json"`. Where it is
       missing or older than the comment, take the payload from the comment's `answers.json:` part,
       or from its lines where the payload did not fit.
   - **Local review** (Claude Code, Copilot or any host with local files): build the standalone
     `<deck>.html` to disk and give the person a clickable Markdown link to its absolute
     filesystem path, not a server URL.
     - The person reviews that local HTML and may give their answers in chat, as step 4 accepts.
       No server or listening process is needed.
     - If the person provides a saved `answers.json`, read that file on your next turn. Do not
       claim a local Send submits or saves answers unless that mechanism has been verified.
3. Run `se render deck answers --se <se> <answers.json>` and act on what it prints; add
   `--record <notes> --destination <record>.html` for [the record](10-the-record.md).
   - Any verdict may carry a comment, Bless included: act on the comment too.
   - A decision that reads `comment` has the person's comment and no verdict: it is still open, so
     answer the comment and ask again.
4. A verdict the person gives in the chat for a decision of an open deck is that decision's answer,
   as if they had sent it from the deck; they need not send it there as well.
   - SE records it as it records a deck answer: that decision's entry in the answers payload,
     with the verdict and the person's chat words as its comment, then step 3.
   - A chat message that names no verdict, or no decision it answers, is a comment: answer it.
5. A deck is open from its first publish and closed when it is done; every page shows which
   (the deck command's `--state`). Close it once each of its decisions is recorded, or once a
   newer deck supersedes it; a decision that reads `comment` keeps its deck open.
   - Build it closed into the same `<deck>.html`: an answered deck with
     `se render deck answers --se <se> <answers.json> --record <notes> --destination <deck>.html`, whose record is
     closed and shows the recorded answers; a superseded one with
     `se render deck build --se <se> <notes> --destination <deck>.html --state closed`.
   - In the Claude app, republish it to its URL and stop watching it with the `ArtifactComments`
     tool: its Send then reaches no one and says so, and the watch is free for an open deck.
