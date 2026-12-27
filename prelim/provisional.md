# What stands on branches, and how it goes in

Kept by the integrator. Nothing here is in `main`. Dropping a piece means leaving its branch where it is. Main is `35419b6d7`.

## Ready, and waits for one act of the person

| Branch, commit | What it is | Tested | Choices taken | How it goes in |
| --- | --- | --- | --- | --- |
| `provisional/all-decided`, `bcfff442f` | The package: paid tests only with SE_PAID=1, tests by hand refused, the new choice of tests, two tests (#3041), the empty check on GitHub (#3042) | `se test` on this tree: 2412 chosen, 2178 passed, 0 failed, 234 not run; Linux only | "Block tests" is the person's word | Their "Squash and merge" at a computer. If main moves first: join and test anew |
| `provisional/flow-56fe1c9`, `997d2f622` | The newest flow tool (#3029) | 45 named tests passed; no real agent, no real GitHub | none open | Two yeses on #3029: the design, then the result. Its text: `prelim/round/3029-result.md` on `provisional/sweep` |
| `provisional/MOD1.12-windows`, `f417358c5` | The hook door as a module with the Windows repair (#2760) | 325 passed, 0 failed, 28 not run; Linux, with a stand-in for Windows | Each program unties the connection; a new one is the safety net | Send back on #2760, then GitHub's Windows job, then a yes. The job is gone once the package is in |

## Built, not ready for a yes

| Branch, commit | What it is | Tested | What is missing |
| --- | --- | --- | --- |
| `work/HUB1.6`, `392734540` | Modules as micro services (#2651) | 829 chosen, 817 passed, 0 failed, 12 not run | The text; a join with #2760 in one file. Question for the person: does `se services` stay? Proposal: yes |
| `provisional/settings-by-word`, `21f8fb567` | A setting by the person's word in the chat: one fixed question, answered by "yes 47" | 740 chosen, 728 passed, 0 failed, 12 not run; no Windows, no real agent, no real phone. A second agent attacked it five times; the last 7 repairs nobody attacked again | Filing its issue (`prelim/settings-by-word.md` there). One question for the person: the new words of F11, F51, F64, Q20, DEC22. A join with the package. It stops mistakes and no fraud |
| not pushed | Paid agents only in a release or an overhaul | built and tested in its session | The permission check refused the commit; it waits for the person's own yes |
| `provisional/merge-test` | SE's test of exactly the joined commit, for the flow's merge | in work | - |

## Texts

| Branch, commit | What it is |
| --- | --- |
| `provisional/sweep`, `481347807` | `prelim/round/`: the texts of the results as on the issues, #3030's new design (the old tool refuses it, so it goes in after #3029), #3029's result |
| `provisional/round-rest`, `4e8fbd880` | 16 texts, all on the issues; `rest-report.md` says what ten other issues need |

## Known faults that nothing shows after the package

- The test of the language server is red on Windows on main. The repair is part of #3030 (`af19675ac`).
