# Which text is the canvas

**Settled with the dispatcher:** the process is ported from `board-export/` as it stood at `7ed54e215`, on 21 December, just before an agent split the sentences. Its process parts (the seven chapter sheets, the step models, `method.md`) are those of 13 December, when gate 6 passed, but for three lines, where "accepts" became "blesses". The board itself was not opened.

| Commit | Date | What it changed in the export | By | Decided by the person |
| --- | --- | --- | --- | --- |
| `d1e4b2863` | 17 Dec | three lines: "accepts" became "blesses" (7.3, and why it pays) | agent, CP1.8 | the word "bless" is the person's; the commit names no decision |
| `9cd241ca1` | 21 Dec | F56: the items of most value first | #2892 | on the issue; not looked up |
| `15becd732` | 21 Dec | eight facets of requirements | #2896 | **yes**, by the commit |
| `3be6156fe` | 21 Dec | IF4.g, dictation | #2921 | **yes**, by the commit |
| `6a413b798` | 21 Dec | F65 to F67, tool files | #2934 | **yes**, by the commit |
| `7903d5091` | 21 Dec | shorter sentences: 210 lines of `work.md`, 15 of `method.md`; 132 lines differ in the step models | agent | **no.** It says "meaning unchanged". A comparison of the words in the step models found small words only, and none lost. **Taken back for the process** |
| `c76bb23f4` | 22 Dec | one path in the register | agent | no; no meaning |
| `280ab2b08`, `46af68c77`, `17ce39cc0` | 22 Dec | an eighth value, Quality; from which use case and value each requirement comes | agent | **no: "Proposal, not blessed by the owner"**. The words of the value are the person's of 22 December |
| `21603c309` | 22 Dec | F1.b, the status bar | agent | the reason quotes the person |
| `1d87bca82` | 23 Dec | F4.f and Q3.a | agent | no |
| `c8307d941` | 23 Dec | one line, with #2785 | agent | the issue was blessed |
| `4d758f9bf` | 28 Dec | F11, F51 and F64: new words beside the old ones | agent | the words of 28 December are the person's; the text is not, and says so |

**What the port uses, and what not.** The port needs the process: the sheets, the step models and the method. The table of SE's own requirements (F, Q, C, IF), SE's own values and its register are content of SE and no part of the process; the port does not touch them. So the changes to them stay as they are, listed here for the walk with the person.

Not known: whether an agent changed the board itself before an export. The export says of itself that it lost the lines between the boxes.

**One question from before that state:** in 7.3 "a review accepts the output" became "the person blesses the output" on 17 December (`d1e4b2863`). That is more than a word. Until the person answers, the later text holds.
