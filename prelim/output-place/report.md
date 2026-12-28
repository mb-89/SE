# A project names where the output of a step stands

`provisional/output-place`, joined with `provisional/all` (`0dc1df30a`). It stands for itself. The walk asked for it: 2.1, 2.3 and 3.2 want the folders `ch2/` and `ch3/`, also where a project has its stories or requirements at another place.

**What a person sees.** One line in `se.yaml` says where the stories, the use cases or the requirements stand. The step asks for them there, and each later step reads them there.

```yaml
components:
  se:
    config:
      process:
        process.size: full
        process.outputs: 2.1 = stories/, 2.3 = use-cases/, 3.2 = docs/requirements.md
```

## What is built

- A new setting `process.outputs`: a step, `=`, a file or a folder; a comma or a new line between two. A name with no ending is a folder. A step that is not named keeps its place.
- What the step owns, what its output must hold, and each step that reads it follow. It works in both sizes: `need = requirements/`.
- No definition of a step changes. When a place changes, that step is open until its output stands at the new place.
- A place may be a part of a file, named by its heading: `2.1 = SPEC.md#1. Stories`. The step asks for its output below that heading, and its state, its gate and its review rest on that part alone. So several steps can share one file.
- A wrong place never stops the steps. SE warns with the answer of each step, names the wrong line, says which place it takes instead (the usual one), and goes on. Wrong are: a step that is not there or belongs to the other size; a step with more than one place (6.8 and 7.2, and `build` in the small process); two steps at one place or one inside the other; a place outside the project; the places of SE, Git and other tools; the records of SE in `docs/`; signs that Windows does not take. A heading that is not there, stands twice or stands inside another named one is a warning too.
- A project with process files of its own names the place there. If it sets this line too, SE says so.
- New for every project: when the process cannot be read, `se need` says why. Before, it said "unknown command need".
- The note "this project has grown" counts the requirements at their new place.

## Tests

On the present commit only the tests named for the piece ran: 19 passed, 0 failed. The run by impact is still to do. The last one was on `8f981e715`, before the headings and the warnings: chosen 766, passed 754, failed 0, not run 12.

`TestEveryOutputCanMove` moves every step of the full process that has one place, and compares all that names it. `TestOutputsStandWhereTheProjectSays` walks the small process with two outputs at other places, and moves one later.

## The second reader

It said: the core works, not ready yet. Worked in: a map in YAML and two lines were passed over in silence; the page `docs/manifest.md`, other letter case, hidden folders and folders of tools were taken; a step of the other size got a wrong remedy. Nobody read the repair.

## Known, and left

- With `process:` at the top of `se.yaml`, `se cfg get` shows the default, and a running server follows only after a change of the process or a new start. `process.size` has the same fault already. The form above, which `se cfg set` writes too, has none of it.
- A project that sets no size and goes on with the full process by its history: when it moves its only finished step a second time, SE takes it for a small one, and says so.
- A place that Git ignores is taken, and the step never ends. This is so for each default place too.
- `se next` gives no warning about a wrong place.
- A place that names a whole file, set later to a file that is already committed, counts as done.
- YAML cuts a line at a blank and `#`: put the line in quotes when a heading follows a blank.
- With several steps in one file, the check against the template uses the first of them.
- The help of `need`, `shape` and `acceptance` names the default places.
- YAML that is broken as a whole gives the defaults, as before, with the finding on `se.yaml`.

## Not checked

A running server with a real project, Windows and macOS, `se push`, and whether `se cfg set` refuses a bad place when it is set (the next command warns).

## Conflicts (git merge-tree)

None with `provisional/all` `0dc1df30a`: it is joined in. With the forms (`provisional/form-steps`) see there.

## Message for provisional/all

Provisional PLACE1

What the person sees: you can keep your stories and your requirements in the folder, the file or the part of a file that you like, and say so in one line.

Provisional decisions:
- OP1: one line in the settings of the project names the places; instead of a line at the top of each document; why: SE finds them with no search, and you see all in one place; if no: SE searches the documents for a mark
- a wrong place only brings a warning, and SE takes the usual place; instead of stopping the steps until it is right; why: a slip in the settings should not hold up your work; if no: SE stops until the line is right
- a step whose place you change is open until its text stands there; instead of SE moving your files; why: SE does not touch your documents unasked; if no: SE moves them
