# What se-flow is asked for: the free counts of the retro (#2834)

Bottom line: `node .flow/flow.html retro` counts how the work of the agents went, from GitHub alone and with no model. All of its code is
in mb-89/se-flow. SE needs only a newer copy of the tool afterwards.

This is the free part of #2834. The part in which a model reads issues (`retro --overhaul`, the job, the workflow, `classes.json`)
is not asked for here. Where this text differs from the Design of #2834, the reason stands under "What the real issues show".

## Where

| File of se-flow | What |
| --- | --- |
| `src/node/retro.js` | `decisions` and `outcomes` beside `count`; one reading of GitHub serves all three |
| `src/commands/retro.js` | the two new blocks of the answer, and the two fields of `--json` |
| `flow.json`, the command `retro` | its line `says` names the new counts |
| `SPEC.md`, R5.ab | the rule of the new counts |
| `test/retro.test.js` (new) | the tests below |

## What it reads

- What `count` reads today: the comments of the window and the issues with the package label, open and closed.
- For an issue with a comment in the window, all of its comments, for the hand-in or the claim can be older than the window.
- For a merged issue that is open again, its events, as `count` does today.

It reads nothing else, writes nothing and starts nothing.

## `decisions`: which decisions of the agents the person changed

- **A decision** is a line `CH<n>` or `DV<n>` of an issue. It stands as a table row under Choices or Deviations, **or as a point
  `- CH<n>: ...` under "For the builder"**.
- **An answer** is a record of `records` in `src/answers.js` that names the line in `lines` or `notes`. Records of the tool, those of the integrator and those that cannot be read do not count. A record with `by: session` counts apart: a session wrote it down for the person.
- **Sent back:** one of its answers sent it back, also when a later one says yes.
- **Commented:** none sent it back, and one has a note. This is no change: a note can also say yes.
- **Confirmed:** the rest of those with an answer.
- **With the whole issue:** the issue was answered, but not this line. **Not answered:** all others.
- The answer to a whole issue counts apart, with its words: so many designs and builds sent back, by the person and through a session.
- A line that is gone from the text of today is still counted, and marked "no longer in the text".

`--json`:

```
"decisions": {
  "lines": 0, "answered": 0, "sent_back": 0, "commented": 0, "whole": 0, "open": 0,
  "by_kind": { "<kind of the issue>": { "answered": 0, "sent_back": 0, "commented": 0 } },
  "rows": [ { "card": 0, "tab": "input|output", "id": "CH1", "how": "sent back|commented", "by": "person|session", "words": "", "at": "", "gone": false } ],
  "issues": [ { "card": 0, "tab": "input|output", "by": "person|session", "words": "", "at": "" } ]
}
```

For people, one line and then one line for each row:

```
Decisions: you answered 47 lines one by one. You sent 7 back and commented 7 more.
  #<issue>, CH1 of the design: sent back on 2026-12-24; "<your words, up to 200 characters>"
You sent 21 whole designs and builds back, and sessions entered 40 more for you.
```

## `outcomes`: how the work went

One entry for each hand-in of the window. A run writes two comments for one hand-in ("Handed in (wait-input)." and "Handed in by
the runner ..."): these count once, with the cost of the second.

| Field | Rule |
| --- | --- |
| `phase` | design for `wait-input` or the words "(design)", "(design input)"; build for `wait-output`, "(implementation)", "(design output)" or "(build)" |
| `kind` | the front matter; `?` without one |
| `asked_for` | the tier of `tierOf`. The page says "asked for", for a session can have used another. When the cost line names a model, that one is taken |
| `way` | `batch` when the cost line says `door batch`; `run` when the claim is of a run (`runOf`); `session` when it is of a session; else `not known` |
| `cost` | the sum of `COST` of `src/node/runner/money.js` over the comments of this hand-in; `null` for none |
| `end` | the first answer of the same phase before the next hand-in: `blessed`, `blessed with changes`, `sent back`, each by the person or through a session; `passed by the tool`, `passed by the integrator`; `sent back by the tool`; `went on with no answer`; `waits` |
| `words` | the words of an answer that sent it back |

Two tables: by phase, tier and kind; and by phase, way and kind, with the mean cost. A row with fewer than five entries says "too few to compare". A session has the cost "not known on GitHub".

**Builds that needed a fix.** A build is merged when a comment starts with "Merged into", or when its issue was closed as completed after a yes to its build. It needed a fix when:

- its issue was opened again afterwards, or
- a later issue names it in `corrects`. That field holds a number, `"#123"`, a list of them, **or an id such as `CK6.1`**. An id counts when exactly one issue has it as the `id` of its front matter or as the first word of its title.

The answer says how many later issues have the field at all: "0 of 69 merged builds have a recorded fix; 2 of 488 issues say that they correct one." Without that, a 0 looks like good news.

`--json`: `"outcomes": { "handins": [ ... ], "by_model": [ ... ], "by_way": [ ... ], "merged": 0, "fixed": [ { "card": 0, "by": 0, "how": "opened again|corrects" } ], "with_corrects": 0 }`.

## Tests, all in memory

1. Five lines with answers, two sent back: "2", and both are named with the words. A note beside a yes counts as commented.
2. A line that was sent back and then blessed counts as sent back.
3. A choice as a point under "For the builder" counts like a row.
4. A record of the tool and one of the integrator count for nothing. One of a session stands apart.
5. A design that was sent back once stands in the row of its tier and kind, with the words.
6. Two issues each from a batch, a run and a session: one row for each way, the mean cost, and "not known on GitHub" for the session.
7. The two comments of one hand-in of a run count once.
8. Three merged builds, one named by a later issue through a number, one through an id: "2 of 3", and all are named. An id that two issues have counts for none.
9. `--json` keeps each field that it has today, with the same values.
10. No request but `GET`, and none to a model.

## What the real issues show

Read on 27 December 2026, with a trial script on the readers of se-flow (`answers.js`, `owner.js`, `body.js`): 488 issues and 2128 comments since 14 December. Nothing was written.

| The Design says | The issues say |
| --- | --- |
| "A decision is a row of Choices or Deviations." | 137 choices in 22 issues stand as points under "For the builder" now, and the table says "None.". A count of rows alone goes to zero with the new form. |
| "when the newest answer to that row sends it back or carries a note" | The newest answer hides 7 of 14 such rows, for the next round blessed them. And a note is often a yes with a word more. |
| "`outcomes` takes the link from the field `corrects`, as `count` does today" | `count` takes only a number. The two issues that fill the field hold `CK6.1` and `[CK3.1, CK3.2]`. So it finds nothing. |
| "passed by the tool with no answer of the person" | The integrator passed 148 designs in the old form. That is a third way. |
| "the end: blessed at once, sent back" | Sessions entered more answers than the page did: 40 of the 61 whole issues that were sent back. The count has to say who wrote. |
| nothing about it | A run writes two comments for one hand-in. |

First numbers of the trial script, to compare with:

- 47 lines answered one by one, in 8 issues: 7 sent back, 7 commented.
- 359 hand-ins: 288 designs and 71 builds. 106 designs came from a batch, for $9.98 together. 109 came from a run, for $140.80. 24 builds came from a run, for $29.60.
- 69 merged builds, none with a recorded fix.
- `node .flow/flow.html retro` says today: 0 designs and 0 builds in 14 days. It counts only what the tool itself passed.

The trial counted the designs of a batch and of a run at different times and for different kinds. So the two means are no fair comparison yet.
