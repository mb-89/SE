# Windows goes out of what SE asks for

Decided on 29 December 2026: nothing requires SE to run on Windows. The code for Windows that works stays. `RUNME.cmd` stays as it is.

Each changed text keeps its old words beside it, with the date.

## 1. Requirements and register: the proposal

They change after they stand in files of their own (`provisional/whole`). Places are those of `board-export/work.md` at `1c9f71fe5`.

| Place | Words now | Words proposed |
| --- | --- | --- |
| F1.a, how it is verified | Demonstration on a clean Linux machine and a clean Windows 11 machine: a session starts | Demonstration on a clean Linux machine: a session starts |
| F1.d | On an operating system its release was not tested on, SE warns at start | no change: this is what somebody on Windows sees |
| F17.a, b, how verified | Demonstration on Linux, and on Windows through F1.d: nothing of SE remains | Demonstration on Linux: nothing of SE remains |
| F60, title | Call listener (side tool, Windows) | **open**, see 4 |
| IF2 | SE shall need on the machine only winget on Windows or the system package manager on Linux | SE shall need on the machine only the system package manager on Linux |
| IF2, how verified | Demonstration on a clean Linux machine that has only apt; on Windows (only winget) through F1.d | Demonstration on a clean Linux machine that has only apt |
| IF2, in short | Only winget or the system package manager is needed | Only the system package manager is needed |
| C14 | The RUNME script shall be one file that runs unchanged from cmd and PowerShell on Windows and from a shell on Linux. All of its logic is shell code. | The RUNME script shall be one file that runs from a shell on Linux. All of its logic is shell code. |
| C14, how verified | Test: the same file runs the setup on Windows 11, from cmd and from PowerShell, and on Ubuntu | Test: the file runs the setup on Ubuntu |
| C14, why and in short | One installer to read and fix, for both systems. One RUNME file for both systems, all shell code | One installer to read and fix. One RUNME file, all shell code |
| Q7 | the system package manager (winget, apt) | the system package manager (apt) |
| Q12 | SE shall install on Windows 11 and on the current Ubuntu LTS* | SE shall install on the current Ubuntu LTS* |
| Q12, how verified | Demonstration on the current Ubuntu LTS; on Windows 11 through F1.d | Demonstration on the current Ubuntu LTS |
| Q12, why and in short | Both systems you use. The two supported systems | **the reason is to be written anew**, for it says that both systems are used. Proposed: SE is tested where it promises to run. The supported system |
| DEP2 | winget and the Linux package managers install SE's dependencies | The Linux package managers install SE's dependencies |
| R12, tripwire | a tool has no Windows or Ubuntu build ... or the self-test fails on Windows | a tool has no Ubuntu build |
| R12.a, b | a tool fails on one system; a tool has no official package source on one system | a tool fails on Ubuntu; a tool has no official package source there |
| R16 | closed: one line works on both Windows (winget) and Ubuntu (apt) | no change: it is closed and says what was looked at |
| DEC16 | one RUNME script outside SE, which runs on Windows and Linux | one RUNME script outside SE, which runs on Linux |
| D1 | Debt: Windows is tested only by the self-test after a release reaches a user | closed on 29 December 2026: nothing requires Windows, so nothing is owed |

These are made from the requirements by `ch6/i2/verify65.py`, so nobody edits them by hand: `ch6/i2/verification.md` (F1.a, F17.a, F17.b, IF2.a to c, C14, Q12) and `ch6/i2/trace65.json`.

## 2. The other texts

Changed on `provisional/no-windows`:

| Place | Words now | Words then |
| --- | --- | --- |
| Story 1, Assumes | PowerShell and winget on Windows; bash and a package manager on Linux | bash and a package manager on Linux |
| Story 1, Run it | The same line runs in sh, cmd and PowerShell 7. `RUNME` is one file for all three (C14) | The line runs in sh |
| Use case 1, Variations | Linux or Windows; Claude Code | Linux; Claude Code |
| Use case 8, Variations | Linux or Windows | On Linux |
| `ch6/i2/integration.yaml` and `.md`, IT3 | a release whose record lists only Windows 11 and Ubuntu 24.04 | a release whose record lists only Ubuntu 24.04 |
| `ch5/i2/records.md`, DEC-8c | Vale must install cleanly on Windows and Linux | on Linux; a line beside the old words |
| `ch5/i2/records.md`, DEC-U29 | The plan tools have their own tests, on Windows and Linux | on Linux; a line beside the old words |
| `ch5/i2/records.md`, on modules | Open: Windows is not measured | no longer open; a line beside the old words |

Not changed: `patterns.md` and the research of chapters 5 to 8 tell what exists elsewhere and what was found, and ask for nothing. `ch8/chapter8.md`, `STORY.md` and `backlog.md` tell what an earlier SE did. `se/tests/cases` play Windows with a fake, for the code that stays.

`RULES.md` asks for it in two places, and stays until somebody with the right to it changes it: line 11, "the package manager (winget, apt)", and line 55, "Windows is debt D1".

## 3. Issues

| Number | Only about Windows? | Reason, for `close.md` |
| --- | --- | --- |
| #2918 | but for one small part | The runs on Windows that it was to save are gone altogether. The small part has nothing to do with Windows, see 5. It stands in group A already |
| #2031 | yes, what is left of it | Both faults that are left are of a test run or a checkout on Windows. It is of the old SE |
| #2626 | yes | The call listener runs on Windows only. See 4 |
| #2627 | yes | The call microphone runs on Windows only, and its last checks need such a computer. See 4 |
| #2628 | one half | The control in the editor is for the call listener. The other half works on any text of a call. See 4 |
| #2618 | no | New in it for a person is only PowerShell 7 on Windows, and that goes. The official sources and the clean Ubuntu machine stay. Its text asks for a yes to something else now, so it is written anew first |
| #2916 | no | Its reason is that Windows gives a normal user no right to make a link. The rule against links in tests stands on its own, and it is built |
| #2760 | no | Its text says "do not press Bless", for a fault on Windows alone. That holds no more, see 5 |
| #2620 | no | SE warns on a system that nobody tested. This matters more now |

The other open issues name Windows in passing, in a command, a measurement or a report.

## 4. One question for the person: the call listener

It is a tool beside SE, and it runs on Windows only. "Nothing requires SE to run on Windows" does not say what becomes of it. Kept: F60, story 15 and #2626 to #2628 stay as they are, and nobody on Linux can use it. Dropped: these go out, and the tool, which is on `provisional/all`, stays there unused or goes too. Until the answer nothing of it changes.

## 5. Two issues, looked at in the code

**#2760, the version that waits (`work/MOD1.12`, 5b7a7ec27).** The other half of the repair f417358c5 is true on Linux too. When somebody deletes a project folder in the moment in which the status band looks, the band writes its file and makes the folder again. Its test fails on Linux at the waiting version. It fails in the same way at `main` (35419b6d7), so the fault is older than this issue, and a yes makes nothing worse. The version that waits goes into `main` with no conflict. The rest of the repair is for Windows only: on Linux its new function does nothing.

So the version can have its yes without the repair. Two things before that: its text still tells the person to send it back with the word "Windows", and the small repair of the folder, about ten lines with their test, needs a place of its own.

**#2918.** What is left is its part 3: when only the contract of a module changes and no code, SE should run the tests of its users too. Its test, run on `provisional/all`, fails, so SE does not do that. No requirement asks for it: F29.c only says when the users are left alone. The proposal of the issue, to close it without this part, still fits.
