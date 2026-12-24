# How each piece gets into main

145 pieces of SE. 13 have a blessed design, and 6 of these go over with no file to solve and nothing to wait for. 54 wait for your yes to the design, 3 for your yes to the result, and 37 have no issue.

Main is e69f3aea1, the trial branch is ce7949a98. way-to-main.py writes this page; way-to-main.yaml has the commits, the files that collide and the decisions of each.

- **alone**: its commits go on main by themselves. **after others**: the pieces in the column Needs go first. **by hand**: some files collide on main, and an agent solves them.
- A piece is as its own branch has it. Repairs that came later in another piece are not in it.

## Design blessed (13)

These can go over with no further yes, but for what the column Needs says.

| Piece | What | Goes over | Needs | Commits |
| --- | --- | --- | --- | --- |
| #2918 CI1.6 | A platform leg runs only when its module or contract changed | alone; not tested on this main | - | 1 |
| #2637 BD1.3 | Board views covered | alone; not tested on this main | - | 3 |
| #2760 MOD1.12 | Hook door as a module | alone; not tested on this main | - | 5 |
| #2734 AB5.6 | Writers for the band's counts Q, N and S | alone; not tested on this main | - | 1 |
| #2542 CK6.1 | Language server | alone; not tested on this main | - | 1 |
| #2794 MOD1.15 | The echo test module and the acceptance tests | after others; not tested on this main | #2760 | 4 |
| #2730 PS3.8 | Port the old guard to the sentinel and remove pre.sh | after others; not tested on this main | #2610 (no yes yet), #2617 (no yes yet), #2511 (no yes yet), #2902 (no yes yet) | 2 |
| #2543 CK6.2 | Completion per field | by hand: 1 file collides | - | 2 |
| #2614 LN2.4 | Bless and build | by hand: 2 files collide | - | 6 |
| #2524 CK2.2 | Test branch | by hand: 4 files collide | - | 3 |
| #2636 BD1.2 | RAID as items | by hand: 4 files collide | - | 4 |
| #2653 HUB1.8 | Real NATS in tests | by hand: 6 files collide | - | 2 |
| #2651 HUB1.6 | Modules as micro services | by hand: 16 files collide | - | 3 |

## Waits for your yes to the design (54)

Each goes over as soon as you bless its design.

| Piece | What | Goes over | Needs | Commits |
| --- | --- | --- | --- | --- |
| #2917 CP1.14 | A red run on main reaches the person | alone; not tested on this main | - | 1 |
| #2899 MOD1.17 | A component's skills reach the agent on every host | alone; not tested on this main | - | 1 |
| #2521 PS7 | Ask and lead with the point | alone; not tested on this main | - | 2 |
| #2911 VC2.8 | No pushed fix goes without a pull request | alone; not tested on this main | - | 1 |
| #2579 WQ1.4 | The one thing | alone; not tested on this main | - | 1 |
| #2634 DOC1.2 | Learning path | alone; not tested on this main | - | 3 |
| #2643 PS2.7 | Requirement template | alone; not tested on this main | - | 2 |
| #2515 PS5.1 | Gate steps | alone; not tested on this main | - | 3 |
| #2819 | HND1 Handovers stay local, and standing rules load into the prompt | alone; not tested on this main | - | 1 |
| #2626 TL2.1 | Call listener as a side tool | alone; not tested on this main | - | 3 |
| #2906 LN2.13 | The overhaul runs the live tests | alone; not tested on this main | - | 2 |
| #2816 PS2.12 | Every open point has a criticality and a disposition | alone; not tested on this main | - | 1 |
| #2564 PG5 | Cockpit frame | alone; not tested on this main | - | 2 |
| #2632 BM1.3 | Fault stop and hub off | alone; not tested on this main | - | 3 |
| #2903 | LN2.12 Retros stay out of version control | alone; not tested on this main | - | 3 |
| #2528 CK2.6 | Late ideas into chapters | alone; not tested on this main | - | 1 |
| #2500 ST1.7 | Editable mode | alone; not tested on this main | - | 3 |
| #2622 IN1.6 | Project version and replay | alone; not tested on this main | - | 4 |
| #2915 CK3.5 | Rules and gates cost less than they save | alone; not tested on this main | - | 2 |
| #2627 TL2.2 | Call microphone | after others; not tested on this main | #2626 (no yes yet) | 1 |
| #2516 PS5.2 | Gate verdict | after others; not tested on this main | #2515 (no yes yet) | 8 |
| #2617 LN2.7 | Scripts at the retro | after others, at most these; not tested on this main | #2610 (no yes yet) | 0 |
| #2610 LN1.5 | Scripts committed | after others; not tested on this main | #2617 (no yes yet) | 6 |
| #2628 TL2.3 | Control and work-in | after others; not tested on this main | #2626 (no yes yet), #2627 (no yes yet) | 1 |
| #2902 WQ4.4 | A push to a public host is always checked | after others; not tested on this main | #2610 (no yes yet), #2617 (no yes yet) | 7 |
| #2517 PS5.3 | Notes before a gate | after others, at most these; not tested on this main | #2515 (no yes yet), #2516 (no yes yet) | 2 |
| #2519 PS5.5 | Pruning and process followed | after others, at most these; not tested on this main | #2515 (no yes yet), #2516 (no yes yet), #2517 (no yes yet), #2518 (no yes yet), #2712 (no yes yet) | 1 |
| #2712 TPL1.34 | Gate preparation template | after others, at most these; not tested on this main | #2515 (no yes yet), #2516 (no yes yet), #2517 (no yes yet), #2518 (no yes yet), #2519 (no yes yet) | 1 |
| #2518 PS5.4 | Delta reviews | after others; not tested on this main | #2515 (no yes yet), #2516 (no yes yet), #2517 (no yes yet), #2519 (no yes yet), #2712 (no yes yet) | 2 |
| #2985 | Every process step goes through an issue | after others; not tested on this main | #2515 (no yes yet), #2516 (no yes yet), #2517 (no yes yet), #2518 (no yes yet), #2519 (no yes yet), #2712 (no yes yet) | 3 |
| #2866 LN2.9 | A design names the records it touches | by hand: 1 file collides | - | 1 |
| #2445 PL1.4 | Projection | by hand: 1 file collides | - | 1 |
| #2644 PS2.8 | RAID template | by hand: 1 file collides | - | 1 |
| #2510 PS3.3 | Tracked pre-push hook | by hand: 1 file collides | - | 3 |
| #2567 PG7 | Progress map | by hand: 1 file collides | - | 1 |
| #2575 PG15 | Documentation pages | by hand: 1 file collides | - | 1 |
| #2572 PG12 | Retro report page | by hand: 1 file collides | - | 4 |
| #2526 CK2.4 | Backlog clip | by hand: 2 files collide | - | 9 |
| #2864 RG1.8 | Nothing old in the code | by hand: 2 files collide | - | 2 |
| #2762 MOD1.14 | Completion of connect values | by hand: 3 files collide | - | 1 |
| #2574 PG14 | Release confirmation page | by hand: 3 files collide | - | 8 |
| #2768 SET1.5 | Item templates through the gate | by hand: 3 files collide | - | 5 |
| #2601 WQ7.2 | Green points | by hand: 3 files collide | - | 6 |
| #2573 | PG13 Benchmark ask page | by hand: 3 files collide | - | 0 |
| #2541 CK5.6 | Publish | by hand: 3 files collide | - | 3 |
| #2769 SET1.6 | Remove PS2's template loader | by hand: 4 files collide | - | 5 |
| #2559 PG2.2 | Returned form checked | by hand: 4 files collide | - | 9 |
| #2568 PG8 | Process view | by hand: 4 files collide | - | 2 |
| #2635 BD1.1 | Requirements as items | by hand: 5 files collide | - | 2 |
| #2527 CK2.5 | Suspects and pruning | by hand: 6 files collide | - | 2 |
| #2936 TF2 | Tool files as modules: one wrapper | by hand: 7 files collide | - | 3 |
| #2560 PG2.3 | Template form page | by hand: 9 files collide | - | 4 |
| #2913 LN2.11 | A retro changes nothing and asks only contested findings | by hand: 10 files collide | - | 6 |
| #2863 MOD2 | A bare core; every module builds and runs on its own | by hand: 14 files collide | - | 25 |

## Waits for your yes to the result (3)

Your yes to the design is there.

| Piece | What | Goes over | Needs | Commits |
| --- | --- | --- | --- | --- |
| #2904 CK5.7 | A one-file change reaches dev within 5 minutes | alone; not tested on this main | - | 2 |
| #2914 PS7.1 | SE does its own work and owns its output | alone; not tested on this main | - | 2 |
| #2862 MSG2 | One source for the contracts | by hand: 4 files collide | - | 3 |

## Sent back or parked by you (3)

| Piece | What | Goes over | Needs | Commits |
| --- | --- | --- | --- | --- |
| #2558 PG2.1 | Widgets per field type | alone; not tested on this main | - | 5 |
| #2757 MOD1.9 | Command line as a module | alone; not tested on this main | - | 3 |
| #2511 PS3.4 | Tools first | alone; not tested on this main | - | 1 |

## In the backlog, or with no step yet (35)

Each needs its design first.

| Piece | What | Goes over | Needs | Commits |
| --- | --- | --- | --- | --- |
| #3028 | No two test homes take one port | alone; not tested on this main | - | 1 |
| #2031 | obs-environment-rest | alone; not tested on this main | - | 1 |
| #3000 MSG2.1 | No example of a finding that no writer writes | alone; not tested on this main | - | 1 |
| #2991 | Remove the request that nobody answers | alone; not tested on this main | - | 1 |
| #2997 CK5.8 | The release case Q2.vb fails: the answer has no "kickoff" | alone; not tested on this main | - | 1 |
| #1990 | lists-derived-not-stored | alone; not tested on this main | - | 3 |
| #2992 | showcase -h shows its help and installs nothing | alone; not tested on this main | - | 1 |
| #3002 | A full test run passes on an empty Go module cache | alone; not tested on this main | - | 1 |
| #1833 | template-fill-guides-each-field | alone; not tested on this main | - | 1 |
| #1668 | verdict-names-only-the-choice | alone; not tested on this main | - | 1 |
| #1823 | raw-filing-blocked-by-hook | alone; not tested on this main | - | 2 |
| #2989 | The status bar shows a new project at once | alone; not tested on this main | - | 2 |
| #2990 | The tests of se build count for the trace | alone; not tested on this main | - | 1 |
| #2382 | work-after-design-agreement | alone; not tested on this main | - | 1 |
| #2024 | testable-code-patterns | alone; not tested on this main | - | 1 |
| #2993 | The trace finds the tests that SE has | alone; not tested on this main | - | 9 |
| #2356 | canonical-form-for-writers | alone; not tested on this main | - | 1 |
| #2994 | The version number stands in one place, and a push raises it | alone; not tested on this main | - | 8 |
| #2368 | refuse-unplanned-toolchain | alone; not tested on this main | - | 1 |
| #2996 | An agent does the look, you see only what does not fit | alone; not tested on this main | - | 7 |
| #2960 | MOD1.18 The command line reads the installed modules | alone; not tested on this main | - | 1 |
| #3030 VC2.9 | Safer push and release | after others, at most these; not tested on this main | keep-hand (no yes yet), sentinel (no yes yet) | 59 |
| #2979 | PS2.5a A new file selects the tests that read the whole tree | after others, at most these; not tested on this main | #2990 (no yes yet), #2993 (no yes yet) | 2 |
| #2359 | suite-options-for-workers | after others; not tested on this main | #2979 (no yes yet), #2990 (no yes yet), #2993 (no yes yet) | 1 |
| #3006 | A join never loses work silently | by hand: 1 file collides | - | 6 |
| #3011 | A function says that it is pure, and SE checks it | by hand: 1 file collides | - | 3 |
| #2988 | SE has no web server | by hand: 1 file collides | - | 2 |
| #2975 PS2.14 | The last JSON files that people edit become YAML | by hand: 1 file collides | - | 2 |
| #3012 | What you set in a chat or a project shows in the bar and in the log | by hand: 2 files collide | - | 1 |
| #2718 TPL1 | Every template written | by hand: 2 files collide | - | 27 |
| #3007 | A hub answers its own version of SE only | by hand: 3 files collide | - | 4 |
| #3008 | You list the requirements by value, kind and phase | by hand: 3 files collide | - | 1 |
| #3022 | SE takes nats.go 1.56.0, and the catch around the start of a service goes | by hand: 3 files collide | - | 1 |
| #3009 | The retro shows what was done twice | by hand: 10 files collide | - | 4 |
| #2962 | The requirements of the flow name what se-flow does | by hand: 11 files collide | - | 2 |

## Has no issue: needs one (37)

| Piece | What | Goes over | Needs | Commits |
| --- | --- | --- | --- | --- |
| cd-guard | A cd that fails frees no command after it | alone; not tested on this main | - | 1 |
| contests | The winners of the contests: small names leave the large packages, and a smaller repository | alone; not tested on this main | - | 62 |
| keep-hand | Text and comments that you wrote by hand stay | alone; not tested on this main | - | 14 |
| owner-texts | The remedies for the person say what they type | alone; not tested on this main | - | 6 |
| speed | What a day costs: fewer programs, reads and asks | alone; not tested on this main | - | 43 |
| red-tests | Two red tests: the number of SE in a recording, and the wall clock in a normal test | alone; not tested on this main | - | 9 |
| live-settings | A running SE and a new one take the same size of the process | alone; not tested on this main | - | 1 |
| S3.r3 | The case S3.r3: the person agrees in a second message | after others; not tested on this main | #2997 (no yes yet) | 1 |
| sentinel | Guard and checks are one module with one name, sentinel, and one list of rules | after others; not tested on this main | #3030 (no yes yet), keep-hand (no yes yet) | 18 |
| form-phone | A form fits on a phone | by hand: 1 file collides | - | 5 |
| unfinished | What is begun and not done: cases, functions and texts | by hand: 1 file collides | - | 31 |
| win-finds | What the Windows run found | by hand: 1 file collides | - | 11 |
| CK2.1 | One maker of the trace on the hub | by hand: 1 file collides | - | 1 |
| go-test | A go test by hand is refused with the ready line | by hand: 2 files collide | - | 3 |
| less-tests | Less test code for the same checks | by hand: 2 files collide | - | 33 |
| looks | Looks only from stories to use cases, requirements and their tests | by hand: 2 files collide | - | 5 |
| nohang | se check ends, and no push passes on a check that got no answer | by hand: 2 files collide | - | 3 |
| settings-command | One command for the settings | by hand: 2 files collide | - | 5 |
| above-projects | The guard above several projects | by hand: 3 files collide | - | 12 |
| big-files | A commit and a push of a large file stop | by hand: 3 files collide | - | 9 |
| keeper | Repairs at the joins of the trial branch | by hand: 3 files collide | - | 8 |
| untested | Tests name the requirements that they verify | by hand: 5 files collide | - | 2 |
| hub-rig | The test rig of the hub starts its hub first | by hand: 6 files collide | - | 1 |
| one-look | A run of tests looks at the working tree once, and a release looks at each file anew | by hand: 7 files collide | - | 6 |
| slow-laptop | A slow laptop waits less, and a push asks go which packages there are | by hand: 8 files collide | - | 7 |
| review-1 | Repairs from a review of #2991, #2988, #2819 and #2903 | by hand: 8 files collide | - | 2 |
| commit-hook | Git's hook looks at the files of a commit | by hand: 9 files collide | - | 4 |
| push-looks | A push looks at what each of its commits brings | by hand: 10 files collide | - | 2 |
| yes-proof | The prompt for your yes opens to you alone, and an agent pushes no yes that SE does not know | by hand: 10 files collide | - | 4 |
| three-repairs | A release stops at each open warning, and the finds in the tests of pages, land and app | by hand: 17 files collide | - | 2 |
| stories | What a new user met in the stories | by hand: 20 files collide | - | 20 |
| no-history | SE reads no Git history by itself | by hand: 21 files collide | - | 4 |
| declared-reads | A module reaches only what its manifest names | by hand: 26 files collide | - | 3 |
| fewer-reads | Release in the background goes, and one helper lists the files of the tree | by hand: 29 files collide | - | 12 |
| faults-seen | SE says which fault it met | by hand: 31 files collide | - | 4 |
| no-silent-pass | SE takes no error for a yes | by hand: 32 files collide | - | 5 |
| dev-hooks | Git's own hooks judge an agent's commit, merge and push | by hand: 45 files collide | - | 8 |
