# New texts for the open designs

These texts belong to the draft [every process step as an issue](../process-in-issues.md), section 4. They hold only if the
owner says yes to its three recommended answers. Nothing here is on an issue yet.

- A `.txt` file is the whole new text of the issue with that number, front matter included. It is no `.md` file, because SE
  would count it as a second item with the same ID.
- A `-close.md` file holds the closing sentence. The `-note.md` file changes nothing on its issue.
- Each text starts from the issue as it stood on 22 December at 21:36 UTC. Compare again before you replace one.

| Issue | What the new text changes | Code on a branch must follow |
|---|---|---|
| #2512 Reserved acts | A note only: which acts go later, and by which issue | no |
| #2526 Backlog clip | The bless of an issue moves the mark; both backlog requests go | done as a spike, `work/CK2.4-issue` |
| #2527 Suspects and pruning | A removal is part of the issue that made it unneeded | done as a spike, `work/CK2.5-issue` |
| #2528 Late ideas | A late idea is an issue, and the next gate waits for it | no |
| #2563 Confirm on a page | Only the settings and the retro; the text now says what is built | yes, `work/PG4`: parts go |
| #2564 Cockpit frame | No menu entry for a release or a benchmark | no |
| #2568 Process view | A page to read, with no button | no |
| #2573 Benchmark page | Closing sentence | no |
| #2574 Release page | Closing sentence | no |
| #2593 Input bless | SE's own requests for a bless go; both open points are answered | no |
| #2617 Scripts at the retro | The decisions of the retro carry the answers | no |
| #2714 Change request template | The decision leaves the template | yes, `work/TPL1-spike` |
| #2962 Requirements of the flow | Nine more requirements and record DEC-U82 | no |

**Agreed with the session of the gates.** The small form of an issue is called `step`: one hand-in, one bless, and `step:` in
the front matter names the step. The merge message gets `SE-Issue: <owner/name>#<number>` and
`SE-Blessed: <login> <time>`, only for the yes of a person. The flow tool has neither yet.

**Questions that stay in the texts.** The three answers do not settle them:

- #2563 and #2564: may SE open pages of its own on your computer? It is one question for both. Recommended: yes.
- #2528: when you send a result back, do the issues that wait for it go back too? Recommended: no, they are named and wait.
- #2568: do you want the process view at all? Recommended: yes, but build it last.
- #2714: `se change add` writes an older form until the item templates have their Markdown home (#2768). It needs no decision.

**Two new issues.** They have no number yet. Write them before #2573 and #2574 are closed, for they hold the open finds of
both:

- `new-release.txt`, a release by an issue. It holds question 3 of the draft as its open point: is the bless the release?
- `new-benchmark.txt`, a benchmark run by an issue. It has two open points. One is the owner's: which tasks are the suite? The
  other is a missing part: nothing in SE starts an agent session today, so an issue for that must come first.

**The change for #2714, with no code yet.** On `work/TPL1-spike`, in `se/std/step/change-request/`:

- `content.cue`: `decision!` and `decision_reason!` go. `enters?: =~"^[0-9]+\\.[0-9]+$"` and `dropped?: #Text` come, each with a
  comment line that is its help text. `enters` is optional in the code, for an idea that touches no item yet.
- the version in `template:` becomes 2.0.0.
- `examples/valid/example.json`: the two old fields go, `"enters": "3.1"` comes.
- `examples/broken.json`: the entry "a decision of its own" becomes a patch that adds `/decision`, and it must be refused as an
  unknown field. A new entry sets `/enters` to `later`.
