# The message for one piece: READS1

One message, for the commit that brings the piece in. It stands on `provisional/canvas-join`: `provisional/folder-reads` eee4536b9. The ID is a proposal: take another where it is given already.

```
Provisional READS1

What the person sees: when a test reads files in other folders, SE now runs it as soon as one of these files changes. Before, SE missed such a test, and it could be red for hours before anybody saw it. Each run of the tests takes some ten seconds more.

Provisional decisions:
- A test that names a folder outside its own runs when any file below that folder changes, and nobody has to say so; instead of a line in each such test file that says what it reads; why: a missed test costs more than a slow one, and a forgotten line would go unnoticed; if no: about 40 test files get the line, and SE refuses a new one without it

What it does not do:
- A test can also find a folder in ways that SE does not see in its text, such as through a helper outside the tests. SE still misses such a test, and the full run before a release finds it.
- It is for tests in Go. For other languages nothing changes.

Measured, with one small change: 135 tests became 165 and took 190 seconds instead of 176; 20 became 52, 35 seconds instead of 25; 289 became 318, 310 seconds instead of 298.

Theme Tests and checks: READS1
```
