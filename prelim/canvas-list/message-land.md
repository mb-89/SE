# The messages for two pieces: LAND2 and FORM1

Two messages, one for each commit. They stand on `provisional/canvas-1-3`: `provisional/land-again` b4c1d6612, then `provisional/saved-form` 641797f13. The IDs are proposals: take others where they are given already.

```
Provisional LAND2

What the person sees: when somebody else brings work into main while SE still tests yours, SE takes in their work and tests again by itself. Before, it stopped and you had to start it once more. Its answer says how often it tested.

Provisional decisions:
- SE tries five times, then it stops, brings nothing in, and says that you should wait until the others are done; instead of going on without an end; why: each try runs the tests again, and the flow stops after five too; if no: name another number
- When a file in your folder changes while SE tests, SE stops and tells you first; instead of testing again at once; why: else you would not notice what became of that change; if no: SE goes on, and tells you only at the end

What it does not do:
- In a project with the flow, as SE itself is, the flow brings the work in. There this never runs, and nothing tests the joined work before it goes in. That is a question of its own.
- A plain push of a branch tests it together with main, and then sends the branch as it is. Main does not move.
- Who works on main itself gets no such second try. When somebody else was faster, SE stops and says how to go on.

Theme Pushes and releases: LAND2
```

```
Provisional FORM1

What the person sees: a requirement of chapter 3 that lacks something, such as why it is there or how it is checked, is an error as soon as the file is saved. SE names the requirement, the line and what is missing. Before, you heard of it only when the step ended.

Provisional decisions:
- Unfinished work cannot be pushed: a requirement that is only a number, one marked as a draft and one put off for later are errors too; instead of a warning until the step ends; why: you answered on 24 December that a requirement off its form is an error, and that an error stops a push. You did not name drafts; if no: it is a warning until the step ends, and unfinished work can be pushed
- What already stood there at the last push is only a warning; instead of an error for everything at once; why: else the first push after the update stops for what nobody touched; if no: old requirements stop the push as well
- Only the requirements of chapter 3 are checked so; instead of every list in every chapter; why: your answer names requirements and risks, and a wrong risk in the register is an error already; if no: name the other lists

Not tried: how it looks in the editor. SE shows its errors there, and this is one of them.

Theme Your process, chapter by chapter: FORM1
```
