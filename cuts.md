# Cuts of this entry: group state, stage 1, letter b

Start: cc12e4c1d. The program of se/internal/state and se/internal/keep goes from 4,937 to 4,194 lines, 15 % less. The goal was
2,468. All tests of the two folders are counted apart: 3,870 before, 3,483 after.

Each cut has a commit of its own. To bring one back, run `git revert <commit>`: this page always conflicts, and where the table says
so, some code does too. Lines are the net lines of the two folders, then those of the program elsewhere.

| What goes | Lines | Who loses what | How it comes back |
|---|---|---|---|
| Moving a project to a newer SE by `se new` (Q6, F4.d; feature "Moving a project to a newer SE") | 237, 4 | `se new` with no name writes the version alone. `se cfg renew` still renames old settings. **No command moves the documents to a newer template any more.** The question and `--yes` go too, and the real test of the move. In a se.yaml that mixes the line ends of Windows and Linux, the line of the version gets the end of the first line, and it keeps its quotes, as any setting that SE writes. | Revert, renew.go by hand, and settings.Renewed from the last code commit |
| The forecast of a late idea: `se change suspects`, `se change gates`, `se change add --changes` (F37; half of the feature "Late ideas and backlog") | 195, 0 | The agent names the step that an idea enters by itself (`--enters`). `se trace <id>` names what rests on a change. The size of a review comes when the gate is prepared, not before. Nobody lists the chapters that a change does not reach. Five acceptance cases go: S3.2.r3, r4, r4b, UC11.f1, f2. | Revert |
| The end of a step waits until nothing names a dropped requirement (F53, F37.d) | 89, 18 | A step can end while its output still names an item that an earlier step dropped. `se check --trace` still lists what no requirement needs any more. | Revert, holds.go by hand |
| Chat settings that come back from the transcript after a restart (F11, C04 error 4), and the lists of findings that a read of the settings handed on, always empty | 118, 22 | Who loses the chat file, as on a new machine in the cloud, types the `/se-config` commands of that chat again. Settings of the project stay. One acceptance case goes: F11.vb. | Revert, five files by hand, and Harness.Transcript from the last code commit |
| The calls E2.step and E2.gates, and second names for two things of the package api | 22, 0 | Nobody: no part of SE made these calls. | Revert |
| The warning that a handover written by hand lacks Open step, Done or Next (Q5) | 21, 0 | Who writes the note by hand is not told that a line is missing. The note still reaches the next session. | Revert |
| The sentence that proposes the full process to a project that grew | 28, 27 | Nobody tells the person that the project is large. The answer of `se new` names the setting process.size. | Revert |
| The sentence, once on each machine, that a project goes on with the full process though it sets no size | 21, 5 | The person is not told why the project has the full process. It goes on with it as before. | Revert |
| The second search for the keys near to a wrong one in `se config`; `se cfg` has the same search | 12, 0 | A name far from every key gets "se config show, which lists the keys" in place of guesses. | Revert |

## Seen, and left for the owner

- `se config` and `se cfg` do nearly one thing, but not all: only `se config` sets the keys that no manifest declares, such as rule.chk-035.level.
  The manifests must declare these keys first. Then I estimate that 300 lines go here.
- The rest of `se change`, about 190 lines here: Story 3.2 rests on it, and the step list, `se next` and the item graph read its files.
- `doc/move` in sedoc has no sender now. It is a part for the group of the documents, or a command of its own could send it.
- Not touched, as play.md asks: the yes of the person and its table, the bless, the gates and their reviews, the refusal on the default
  branch, the words of a person in the handover and in the list of the documents, and how keep writes around what a person wrote.
