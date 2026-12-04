---
name: retro-procedure
description: 'retro: Procedure.'
---

## Procedure

Speed is a hard requirement. In the owner's words: "the last [retro] took forever to finish, and
that's really not acceptable, so it needs to be quicker this time." So the report goes up before
the deck, the deck stays lean, and the run makes no extra investigation and no polish loop. A
retro doc (`docs/retro-*.md`) lands without a work issue, a field report or runners.

`retro.py` and `overhaul.py` below run as `uv run --no-project python <se>/scripts/<name>.py` with `--worktree
<main checkout>`.

1. **Collect.** A retro: `retro.py collect <issue>`, which writes the draft at its known path,
   `~/.se/retros/<owner>/<repo>/retro-<issue>.md`, where `deck`, `file` and `bless` read it.
   The draft records the template version and effective rules it starts with. An overhaul:
   `overhaul.py coverage --repo <main checkout>`, which records each test's coverage, then
   `overhaul.py read <issue> --out <draft>`. Without gh, run each plan they print as the work
   model says.
   **Ask SE for its input** in the same step: send the SE session your prompt names one message,
   worded as a report: what you collect, where (the run's issue link), and what you need, a file
   of what SE saw go wrong in the window with the local notes register SE keeps. SE answers with
   that file's path. Do not wait for it: read it with the field reports when it is there, and where
   SE has not answered by the time you judge, go on and say so in the Collect step.
   **Ask every live integrator and SE session for a field report** in the same step: save your
   host's `list_sessions` answer to a file, run `se report request --sessions <file> --retro
   <issue link>`, and send each `send_message` step it prints. Each session writes one with `se
   report` on the last issue it closed and keeps working, with no cleanup; collect reads them with
   the other field reports ([Notes, reports and cleanup](../05-friction-and-observation.md#notes-reports-and-cleanup)).
2. **Judge.** Fill the draft's steps and block as its template says
   ([templates/retro.md](../../../templates/retro.md) for a retro; an overhaul's draft names its
   own): what the table and the matrix leave open, an answer to every standing question
   ([templates/standing-questions.md](../../../templates/standing-questions.md); an overhaul also
   [templates/overhaul-questions.md](../../../templates/overhaul-questions.md)), and each class with
   its cause, its fix and its home, the first of the home order that holds.
   **Fill every cell of the matrix before you judge.** Where a field report answers a standing
   question, collect took its answer (a `field-report` cell): take it as it stands and do not redo
   the analysis. Each `needs-reading` cell names in `read` the work issues whose report leaves it
   open and their pull requests: read those, their comments and the window's transcripts, and
   write the cell's `answer` in the block's `matrix`, `none`, or `no evidence: <source>` naming
   what you could not read; `file` and `deck` refuse a blank cell. Each finding names the cells it
   rests on in `cells` (`<question>/<chapter>`).
   The collected reports
   and records are the sources, SE's input among them: judge it by the same standard as every
   other piece of evidence, and give a finding drawn from it `"source": "se"`, which the deck
   marks "from SE". Read the collected answers to the tooling questions (what took the longest,
   the tool wished for, the tooling starfish) side by side: a gap or a removal two reports name is
   a finding, its class the gap.
   Apply and record clear fixes within your authority; ask the person only real choices, as the
   decision skill's [Ask only real choices](../../decision/01-ask-only-real-choices.md) says.
   An option leaving another problem unsolved is not a loss of that option.
   An overhaul checks every declared budget (time, size, count and the like) and records one fix
   finding per exceeded budget for SE to file as its own issue; budget overruns never hold a
   landing, delivery or release (rule tst-003).
3. **Report state first.** As soon as the findings table stands, run `retro.py file <issue>`:
   it posts the report and moves the issue to report state before any deck exists. No extra
   investigation and no polish loop come between judging and this step.
4. **A lean deck, the run's one report to the person.** Build it from the judged draft: `retro.py deck <issue>
   --destination <deck>.html --host <host>` (`overhaul.py deck --draft <draft>` for an overhaul),
   the host whose adapter takes the answers back (`claude-app`, `claude-code` or `copilot`). It
   holds a title page, every step the run ran, records of fixes applied, decision chapters for
   real choices, and, for a retro, the final `Anything else?` chapter with `Nothing else` as its
   sole default answer; it is the one file the person reads, so write no other report or deck for
   them. Give each finding `others` (how two or more outside tools or conventions solve the same
   problem): the deck makes every decision chapter a note of the decision template from it.
   Learning (a project's retro deck, 26 Nov): the deck's shape comes from the templates, never from
   your judgment. Right: `retro.py deck` writes the cover and every decision note itself, and you
   fix a refusal in the judged block. Wrong: a second "Retro report" line on the cover, a free-form
   `### n. finding` chapter, or a deck written by hand.
5. **Hand it over and end your turn.** Hand the deck to the person as the decision skill's
   [Bringing decisions to the person](../../decision/09-bringing-decisions-to-the-person.md)
   says, step 2: locally, link the standalone HTML by its absolute filesystem path, never serve
   it. End your turn without waiting or polling. Their answers come back later in chat, in the
   Claude App artifact, or in a saved answers file the person provides.
6. **Record outcomes.** Run `se render deck answers --se <se> <answers.json>` for findings that need their
   decision; clear fixes are records, not approval requests. Record each answer in the finding
   and the decisions in the draft's last step; a finding the person declines leaves the block. A finding
   still open (a comment, no verdict) is answered and asked again in a new deck.
7. **Bless and close.** In the session receiving the person's blessing, run `retro.py bless
   <issue>` on the answered draft. It opens the gate at the blessing, posts the report and closes
   the retro, with one shared minute for network calls. It needs no landing, update or other
   session; repeating it resumes partial writes. Older drafts migrate automatically; a draft
   carrying frozen inputs keeps its recorded form and rules. Finding outcomes do not hold the
   gate. An overhaul's `overhaul.py file` is its blessing: it posts the report, the gate open,
   and the overhaul's last finding outcome closes it.
8. **Hand back.** The report and the outcomes are on the run's issue, where SE reads them; send
   SE's session one short report message, the one
   [templates/run-closed.md](../../../templates/run-closed.md) writes. A fleet message is a report:
   it says what was done and where, never asks SE for a decision that belongs to the person (it
   names that the person decides, and SE brings it to them), and quotes the person verbatim, with
   the date, where it relays the person's words.
   SE files the work findings as work issues, each atomic and on its one part, naming the finding
   it takes as the message `templates/finding-ref.md` writes it; so the report names each
   finding's part ([Atomic issues, batched boxes](../scheduling/04-atomic-issues-batched-boxes.md)).
