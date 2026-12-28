# A result for each quality requirement

`provisional/q-results`, joined with `provisional/all` (`d28c5e679`). It stands for itself. It is stop 23 of the walk.

**What a person sees.** The last look at the finished product (step 7.3) needs a result for each quality requirement, such as "starts in 1 second", as it does for each function. Before, the speed was never measured, and all was green.

## What is built

- 7.3 asks for each `Q` that is not in the backlog: "Result:" and "Seen:", the number you measured, how, and the number that it asks for.
- A project with no `Q` needs no word about it. A line "Skipped: ..." takes no `Q` away that is there.
- A result counts for its own item alone. Before, an `F` with no result could borrow that of the `Q` below it.
- "Result: open", for a check that only the person can do, is taken for each quality. For the functions it stays as it was: not all of them may be open.
- No definition of a step changes. A project that passed 7.3 with no result for a `Q` is told so: "ch7/output-and-merge/ has no result of its own for Q1 of ch3/quality-requirements/; write a line such as "- Q1: ..." for each".

## Tests

`se test` by impact against `provisional/all` `d28c5e679`, on `4c29fe869`, `claude` off the PATH: chosen 744, passed 736, failed 1, not run 7. The failed one is `TestNoStartHidesARule`, which looks at the clock and passed alone right after; it has failed under load before. Not run: real Git or real modules, and cases that wait for a build, a walk or a paid agent.

## The second reader

It said: the main case works, two finds before a merge. Worked in:

- A wrapped line in the result of a function that began with "Q1 asks for" or "Q3 2026" cut that result off, and a good step was refused. Now a line must show that it begins a result: by a mark (list, heading, table, bold) or by a colon after the number.
- All functions open and one quality passed: it went through. It is refused again, as before this piece.
- A number in the backlog may be named in 7.3. A 3.3 that was left out, with ideas below, asks for nothing.
- One refusal for one fault, with the number that lacks its result.

Left as it is, and why:

- **A project past 7.3 with a number that nobody measured has 7.3 open again.** The steps after it are unknown until the result stands there. That is the first decision below.
- An `F` still counts as named by a mere mention, as before. That is not of this piece.
- "Seen: I did not measure it yet. Result: pass." passes. SE cannot check that words are true, and not each quality has a number.

Nobody read the repair.

## Message for provisional/all

Provisional QRESULT1

What the person sees: before a project is done, each number you asked for, such as a start in one second, has to be measured and written down.

Provisional decisions:
- a finished project with a number that nobody measured is not done any more; instead of leaving it as it is; why: nobody knows whether it holds; if no: only new projects are asked
- a number that you put off (in the backlog) needs no result; instead of a result for each; why: you said later; if no: each number needs its result before the end
