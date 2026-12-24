# How each piece gets into main

145 pieces of SE. 9 have a blessed design, and 2 of these go over with no file to solve and nothing to wait for. 56 wait for your yes to the design, 6 for your yes to the result, and 37 have no issue.

Main is 4205a597e, the trial branch is ce7949a98. way-to-main.py writes this page; way-to-main.yaml has the commits, the files that collide and the decisions of each.

- **alone**: its commits go on main by themselves. **after others**: the pieces in the column Needs go first. **by hand**: some files collide on main, and an agent solves them.
- **Links on GitHub** are the open "blocked by" ones, with what each holds; the reasons stand at the end. The flow holds a piece for each of them. **Frees**: so many pieces wait for this one, directly or through others.
- A piece is as its own branch has it. Where the row says "an older state", later repairs of the piece are not in what was tested: left_out in the yaml names the files.

## Design blessed (9)

These can go over with no further yes, but for what the column Needs says.

| Piece | What | Goes over | Needs | Links on GitHub | Frees | Commits |
| --- | --- | --- | --- | --- | --- | --- |
| #2614 LN2.4 | Bless and build | by hand: 2 files collide | - | - | 2 | 6 |
| #2760 MOD1.12 | Hook door as a module | by hand: 1 file collides | - | #2757 left over | 1 | 5 |
| #2651 HUB1.6 | Modules as micro services | by hand: 16 files collide | - | #2757 left over | 1 | 3 |
| #2637 BD1.3 | Board views covered | alone; 8 tests green | - | #2635 order<br>#2636 order<br>#2564 order | - | 3 |
| #2734 AB5.6 | Writers for the band's counts Q, N and S | alone; 155 tests green | - | #2662 left over | - | 1 |
| #2730 PS3.8 | Port the old guard to the sentinel and remove pre.sh | after others; not tested on this main | #2610 (no yes yet), #2617 (no yes yet), #2511 (no yes yet), #2902 (no yes yet) | #2511 needed | - | 2 |
| #2636 BD1.2 | RAID as items | by hand: 4 files collide | - | #2644 needed | - | 4 |
| #2653 HUB1.8 | Real NATS in tests | by hand: 6 files collide | - | #2651 unclear | - | 2 |
| #2794 MOD1.15 | The echo test module and the acceptance tests | by hand: 5 files collide | #2760 | #2759 needed<br>#2760 needed | - | 4 |

## Waits for your yes to the design (56)

Each goes over as soon as you bless its design.

| Piece | What | Goes over | Needs | Links on GitHub | Frees | Commits |
| --- | --- | --- | --- | --- | --- | --- |
| #2515 PS5.1 | Gate steps | alone; 1 red test | - | #2503 left over | 8 | 3 |
| #2516 PS5.2 | Gate verdict | after others; 1 red test; an older state: its later work in 16 files is not in it | #2515 (no yes yet) | #2515 needed<br>#2512 left over | 7 | 8 |
| #2816 PS2.12 | Every open point has a criticality and a disposition | by hand: 1 file collides | - | - | 7 | 1 |
| #2517 PS5.3 | Notes before a gate | after others, at most these; 2 red tests; an older state: its later work in 5 files is not in it | #2515 (no yes yet), #2516 (no yes yet) | #2515 needed<br>#2516 needed<br>#2816 needed | 6 | 2 |
| #2518 PS5.4 | Delta reviews | after others, at most these; not tested on this main; an older state: its later work in 7 files is not in it | #2515 (no yes yet), #2516 (no yes yet), #2517 (no yes yet) | #2515 needed<br>#2527 order<br>#2516 needed<br>#2517 needed | 5 | 2 |
| #2610 LN1.5 | Scripts committed | by hand: 2 files collide | - | - | 4 | 6 |
| #2617 LN2.7 | Scripts at the retro | after others, at most these; 545 tests green; it has no commit of its own | #2610 (no yes yet) | #2610 needed | 3 | 0 |
| #2510 PS3.3 | Tracked pre-push hook | by hand: 1 file collides | - | #2511 unclear | 3 | 3 |
| #2626 TL2.1 | Call listener as a side tool | alone; 98 tests green | - | - | 2 | 3 |
| #2643 PS2.7 | Requirement template | alone; does not build | - | #2558 left over | 2 | 2 |
| #2902 WQ4.4 | A push to a public host is always checked | after others; 3 red tests; an older state: its later work in 4 files is not in it (its note in the yaml says why) | #2610 (no yes yet), #2617 (no yes yet) | #2510 needed | 2 | 7 |
| #2519 PS5.5 | Pruning and process followed | after others, at most these; not tested on this main | #2515 (no yes yet), #2516 (no yes yet), #2517 (no yes yet), #2518 (no yes yet) | #2515 needed | 2 | 1 |
| #2644 PS2.8 | RAID template | by hand: 1 file collides | - | - | 2 | 1 |
| #2527 CK2.5 | Suspects and pruning | by hand: 6 files collide | - | #2524 needed | 2 | 2 |
| #2917 CP1.14 | A red run on main reaches the person | alone; 283 tests green | - | - | 1 | 1 |
| #2564 PG5 | Cockpit frame | alone; 106 tests green; an older state: its later work in 5 files is not in it | - | - | 1 | 2 |
| #2627 TL2.2 | Call microphone | after others; 98 tests green | #2626 (no yes yet) | #2626 needed | 1 | 1 |
| #2712 TPL1.34 | Gate preparation template | after others, at most these; 2 red tests | #2515 (no yes yet), #2516 (no yes yet), #2517 (no yes yet), #2518 (no yes yet), #2519 (no yes yet) | #2558 left over | 1 | 1 |
| #2985 | Every process step goes through an issue | after others; not tested on this main | #2515 (no yes yet), #2516 (no yes yet), #2517 (no yes yet), #2518 (no yes yet) | - | 1 | 3 |
| #2445 PL1.4 | Projection | by hand: 1 file collides | - | - | 1 | 1 |
| #2768 SET1.5 | Item templates through the gate | by hand: 3 files collide | - | - | 1 | 5 |
| #2559 PG2.2 | Returned form checked | by hand: 4 files collide | - | #2558 needed | 1 | 9 |
| #2936 TF2 | Tool files as modules: one wrapper | by hand: 7 files collide | - | - | 1 | 3 |
| #2899 MOD1.17 | A component's skills reach the agent on every host | alone; 39 tests green | - | #2500 left over | - | 1 |
| #2521 PS7 | Ask and lead with the point | alone; 10 tests green | - | - | - | 2 |
| #2911 VC2.8 | No pushed fix goes without a pull request | alone; 98 tests green | - | - | - | 1 |
| #2579 WQ1.4 | The one thing | alone; 58 tests green | - | - | - | 1 |
| #2634 DOC1.2 | Learning path | alone; 87 tests green | - | - | - | 3 |
| #2819 | HND1 Handovers stay local, and standing rules load into the prompt | alone; 144 tests green | - | - | - | 1 |
| #2906 LN2.13 | The overhaul runs the live tests | alone; 239 tests green; an older state: its later work in 1 file is not in it | - | - | - | 2 |
| #2632 BM1.3 | Fault stop and hub off | alone; 57 tests green | - | - | - | 3 |
| #2903 | LN2.12 Retros stay out of version control | alone; 581 tests green | - | - | - | 3 |
| #2528 CK2.6 | Late ideas into chapters | alone; 466 tests green | - | #2527 needed<br>#2597 needed | - | 1 |
| #2500 ST1.7 | Editable mode | alone; 392 tests green | - | #2759 order<br>#2936 unclear | - | 3 |
| #2622 IN1.6 | Project version and replay | alone; 407 tests green | - | #2619 left over | - | 4 |
| #2915 CK3.5 | Rules and gates cost less than they save | alone; 566 tests green | - | - | - | 2 |
| #3028 | No two test homes take one port | alone; not tested on this main | - | - | - | 1 |
| #2628 TL2.3 | Control and work-in | after others; 1 red test | #2626 (no yes yet), #2627 (no yes yet) | #2627 needed | - | 1 |
| #3030 VC2.9 | Safer push and release | after others; not tested on this main | keep-hand (no yes yet), sentinel (no yes yet) | - | - | 59 |
| #2866 LN2.9 | A design names the records it touches | by hand: 1 file collides | - | #2597 order | - | 1 |
| #2567 PG7 | Progress map | by hand: 1 file collides | - | #2445 needed<br>#2917 needed | - | 1 |
| #2864 RG1.8 | Nothing old in the code | by hand: 1 file collides | - | - | - | 2 |
| #2863 MOD2 | A bare core; every module builds and runs on its own | by hand: 1 file collides | - | - | - | 25 |
| #2575 PG15 | Documentation pages | by hand: 1 file collides | - | - | - | 1 |
| #2572 PG12 | Retro report page | by hand: 1 file collides | - | #2614 needed | - | 4 |
| #2762 MOD1.14 | Completion of connect values | by hand: 2 files collide | - | - | - | 1 |
| #2574 PG14 | Release confirmation page | by hand: 3 files collide | - | - | - | 8 |
| #2601 WQ7.2 | Green points | by hand: 3 files collide | - | #2503 left over<br>#2918 left over | - | 6 |
| #2573 | PG13 Benchmark ask page | by hand: 3 files collide | - | - | - | 0 |
| #2541 CK5.6 | Publish | by hand: 3 files collide | - | #2902 needed | - | 3 |
| #2769 SET1.6 | Remove PS2's template loader | by hand: 4 files collide | - | #2768 needed | - | 5 |
| #2568 PG8 | Process view | by hand: 4 files collide | - | #2564 needed<br>#2516 order | - | 2 |
| #2635 BD1.1 | Requirements as items | by hand: 5 files collide | - | #2643 needed | - | 2 |
| #2526 CK2.4 | Backlog clip | by hand: 6 files collide | - | #2524 unclear<br>#2527 unclear<br>#2512 left over | - | 8 |
| #2560 PG2.3 | Template form page | by hand: 9 files collide | - | #2559 needed<br>#2558 needed | - | 4 |
| #2913 LN2.11 | A retro changes nothing and asks only contested findings | by hand: 10 files collide | - | #2614 needed | - | 6 |

## Waits for your yes to the result (6)

Your yes to the design is there.

| Piece | What | Goes over | Needs | Links on GitHub | Frees | Commits |
| --- | --- | --- | --- | --- | --- | --- |
| #2524 CK2.2 | Test branch | by hand: 4 files collide | - | - | 3 | 3 |
| #2918 CI1.6 | A platform leg runs only when its module or contract changed | alone; 219 tests green | - | - | - | 1 |
| #2904 CK5.7 | A one-file change reaches dev within 5 minutes | alone; 42 tests green | - | - | - | 2 |
| #2914 PS7.1 | SE does its own work and owns its output | alone; 11 tests green | - | - | - | 2 |
| #2543 CK6.2 | Completion per field | alone; not tested on this main; an older state: its later work in 1 file is not in it | - | - | - | 2 |
| #2862 MSG2 | One source for the contracts | by hand: 4 files collide | - | - | - | 3 |

## Sent back or parked by you (3)

| Piece | What | Goes over | Needs | Links on GitHub | Frees | Commits |
| --- | --- | --- | --- | --- | --- | --- |
| #2511 PS3.4 | Tools first | alone; not tested on this main | - | - | 4 | 1 |
| #2558 PG2.1 | Widgets per field type | alone; not tested on this main | - | - | 2 | 5 |
| #2757 MOD1.9 | Command line as a module | by hand: 1 file collides | - | - | - | 3 |

## In the backlog, or with no step yet (32)

Each needs its design first.

| Piece | What | Goes over | Needs | Links on GitHub | Frees | Commits |
| --- | --- | --- | --- | --- | --- | --- |
| #2990 | The tests of se build count for the trace | alone; not tested on this main | - | - | 2 | 1 |
| #2993 | The trace finds the tests that SE has | alone; not tested on this main; an older state: its later work in 14 files is not in it | - | - | 2 | 9 |
| #2979 | PS2.5a A new file selects the tests that read the whole tree | after others, at most these; not tested on this main | #2990 (no yes yet), #2993 (no yes yet) | - | 1 | 2 |
| #2031 | obs-environment-rest | alone; not tested on this main | - | - | - | 1 |
| #3000 MSG2.1 | No example of a finding that no writer writes | alone; not tested on this main | - | - | - | 1 |
| #2991 | Remove the request that nobody answers | alone; not tested on this main | - | - | - | 1 |
| #2997 CK5.8 | The release case Q2.vb fails: the answer has no "kickoff" | alone; not tested on this main | - | - | - | 1 |
| #1990 | lists-derived-not-stored | alone; not tested on this main | - | - | - | 3 |
| #2992 | showcase -h shows its help and installs nothing | alone; not tested on this main | - | - | - | 1 |
| #3002 | A full test run passes on an empty Go module cache | alone; not tested on this main | - | - | - | 1 |
| #1833 | template-fill-guides-each-field | alone; not tested on this main | - | - | - | 1 |
| #1668 | verdict-names-only-the-choice | alone; not tested on this main | - | - | - | 1 |
| #1823 | raw-filing-blocked-by-hook | alone; not tested on this main | - | - | - | 2 |
| #2989 | The status bar shows a new project at once | alone; not tested on this main; an older state: its later work in 3 files is not in it | - | - | - | 2 |
| #2382 | work-after-design-agreement | alone; not tested on this main | - | - | - | 1 |
| #2024 | testable-code-patterns | alone; not tested on this main | - | - | - | 1 |
| #2356 | canonical-form-for-writers | alone; not tested on this main | - | - | - | 1 |
| #2994 | The version number stands in one place, and a push raises it | alone; not tested on this main; an older state: its later work in 20 files is not in it | - | - | - | 8 |
| #2368 | refuse-unplanned-toolchain | alone; not tested on this main | - | - | - | 1 |
| #2996 | An agent does the look, you see only what does not fit | alone; not tested on this main | - | - | - | 7 |
| #2960 | MOD1.18 The command line reads the installed modules | alone; not tested on this main | - | - | - | 1 |
| #2359 | suite-options-for-workers | after others; not tested on this main | #2979 (no yes yet), #2990 (no yes yet), #2993 (no yes yet) | - | - | 1 |
| #3006 | A join never loses work silently | by hand: 1 file collides | - | - | - | 6 |
| #3011 | A function says that it is pure, and SE checks it | by hand: 1 file collides | - | - | - | 3 |
| #2975 PS2.14 | The last JSON files that people edit become YAML | by hand: 1 file collides | - | - | - | 2 |
| #3012 | What you set in a chat or a project shows in the bar and in the log | by hand: 2 files collide | - | - | - | 1 |
| #3007 | A hub answers its own version of SE only | by hand: 3 files collide | - | - | - | 4 |
| #3008 | You list the requirements by value, kind and phase | by hand: 3 files collide | - | - | - | 1 |
| #3022 | SE takes nats.go 1.56.0, and the catch around the start of a service goes | by hand: 3 files collide | - | - | - | 1 |
| #2718 TPL1 | Every template written | by hand: 3 files collide | - | all templates | - | 27 |
| #3009 | The retro shows what was done twice | by hand: 10 files collide | - | - | - | 4 |
| #2962 | The requirements of the flow name what se-flow does | by hand: 11 files collide | - | #2985 needed | - | 2 |

## Has no issue: needs one (37)

| Piece | What | Goes over | Needs | Links on GitHub | Frees | Commits |
| --- | --- | --- | --- | --- | --- | --- |
| cd-guard | A cd that fails frees no command after it | alone; not tested on this main | - | - | - | 1 |
| contests | The winners of the contests: small names leave the large packages, and a smaller repository | alone; not tested on this main; an older state: its later work in 89 files is not in it | - | - | - | 62 |
| keep-hand | Text and comments that you wrote by hand stay | alone; not tested on this main; an older state: its later work in 29 files is not in it | - | - | - | 14 |
| owner-texts | The remedies for the person say what they type | alone; not tested on this main; an older state: its later work in 16 files is not in it | - | - | - | 6 |
| speed | What a day costs: fewer programs, reads and asks | alone; not tested on this main; an older state: its later work in 106 files is not in it | - | - | - | 60 |
| red-tests | Two red tests: the number of SE in a recording, and the wall clock in a normal test | alone; not tested on this main; an older state: its later work in 23 files is not in it | - | - | - | 13 |
| live-settings | A running SE and a new one take the same size of the process | alone; not tested on this main | - | - | - | 1 |
| S3.r3 | The case S3.r3: the person agrees in a second message | after others; not tested on this main | #2997 (no yes yet) | - | - | 1 |
| form-phone | A form fits on a phone | by hand: 1 file collides | - | - | - | 5 |
| unfinished | What is begun and not done: cases, functions and texts | by hand: 1 file collides | - | - | - | 42 |
| win-finds | What the Windows run found | by hand: 1 file collides | - | - | - | 11 |
| CK2.1 | One maker of the trace on the hub | by hand: 1 file collides | - | - | - | 1 |
| stories | What a new user met in the stories | by hand: 1 file collides | - | - | - | 32 |
| go-test | A go test by hand is refused with the ready line | by hand: 2 files collide | - | - | - | 3 |
| less-tests | Less test code for the same checks | by hand: 2 files collide | - | - | - | 33 |
| looks | Looks only from stories to use cases, requirements and their tests | by hand: 2 files collide | - | - | - | 5 |
| nohang | se check ends, and no push passes on a check that got no answer | by hand: 2 files collide | - | - | - | 3 |
| settings-command | One command for the settings | by hand: 2 files collide | - | - | - | 5 |
| above-projects | The guard above several projects | by hand: 3 files collide | - | - | - | 14 |
| big-files | A commit and a push of a large file stop | by hand: 3 files collide | - | - | - | 9 |
| keeper | Repairs at the joins of the trial branch | by hand: 5 files collide | - | - | - | 20 |
| sentinel | Guard and checks are one module with one name, sentinel, and one list of rules | by hand: 5 files collide | - | - | - | 44 |
| untested | Tests name the requirements that they verify | by hand: 5 files collide | - | - | - | 2 |
| hub-rig | The test rig of the hub starts its hub first | by hand: 6 files collide | - | - | - | 1 |
| one-look | A run of tests looks at the working tree once, and a release looks at each file anew | by hand: 7 files collide | - | - | - | 6 |
| slow-laptop | A slow laptop waits less, and a push asks go which packages there are | by hand: 8 files collide | - | - | - | 7 |
| review-1 | Repairs from a review of #2991, #2988, #2819 and #2903 | by hand: 8 files collide | - | - | - | 2 |
| commit-hook | Git's hook looks at the files of a commit | by hand: 9 files collide | - | - | - | 4 |
| push-looks | A push looks at what each of its commits brings | by hand: 10 files collide | - | - | - | 2 |
| yes-proof | The prompt for your yes opens to you alone, and an agent pushes no yes that SE does not know | by hand: 10 files collide | - | - | - | 4 |
| three-repairs | A release stops at each open warning, and the finds in the tests of pages, land and app | by hand: 17 files collide | - | - | - | 2 |
| no-history | SE reads no Git history by itself | by hand: 21 files collide | - | - | - | 4 |
| fewer-reads | Release in the background goes, and one helper lists the files of the tree | by hand: 27 files collide | - | - | - | 1 |
| declared-reads | A module reaches only what its manifest names | by hand: 29 files collide | - | - | - | 11 |
| faults-seen | SE says which fault it met | by hand: 31 files collide | - | - | - | 4 |
| no-silent-pass | SE takes no error for a yes | by hand: 32 files collide | - | - | - | 5 |
| dev-hooks | Git's own hooks judge an agent's commit, merge and push | by hand: 45 files collide | - | - | - | 8 |

## Its issue is closed (2)

Look whether something of it is left.

| Piece | What | Goes over | Needs | Links on GitHub | Frees | Commits |
| --- | --- | --- | --- | --- | --- | --- |
| #2525 CK2.3 | The trace says what serves only one requirement, and what nothing needs | by hand: 1 file collides | - | - | - | 8 |
| #2542 CK6.1 | Language server | by hand: 3 files collide (its note in the yaml says why) | - | - | - | 1 |

## Does not go over (1)

| Piece | What | Why |
| --- | --- | --- |
| #2988 | SE has no web server | The web server for forms comes back (provisional/web-server). |

## Issues with no piece here that others wait for

| Issue | Holds |
| --- | --- |
| #2759 | #2794 |

## What each link "blocked by" holds

55 open links, without the 38 of #2718, which collects the templates. 31 are needed, 7 are only an order, 12 are left over, and 5 are unclear. Nobody changed a link.

| Issue | Waits for | The link is | Why |
| --- | --- | --- | --- |
| #2734 | #2662 | left over | The open notes after a stop are in main (its tests stand there); #2662 waits only for the yes to its result. |
| #2651 | #2757 | left over | It waited for the commands that send requests; the three parts of #2757 are closed and in main. |
| #2622 | #2619 | left over | Its text names #2619 only for the installation of programs, which is no part of it. |
| #2760 | #2757 | left over | It uses the module host, which is in main; #2757 waits only for a yes to its result. |
| #2899 | #2500 | left over | It says itself that a component from a folder brings no skills, so it uses nothing of #2500. |
| #2643 | #2558 | left over | Its text names no use of #2558, and git needs none. |
| #2515 | #2503 | left over | Chapters 5 to 8 are in main; #2503 waits only for the yes to its result. |
| #2516 | #2512 | left over | The check of who may act is in main (guard.Permit); #2512 waits only for the yes to its result. |
| #2712 | #2558 | left over | Its text names no use of #2558, and git needs none. |
| #2601 | #2503 | left over | Chapters 5 to 8 are in main, and its text names no use of them. |
| #2601 | #2918 | left over | Its text names no use of #2918. |
| #2526 | #2512 | left over | The check of who may act is in main (guard.Permit); #2512 waits only for the yes to its result. |
| #2653 | #2651 | unclear | Its text gives no reason; both change the start of the hub, and both collide with main. |
| #2510 | #2511 | unclear | Its text does not name #2511; both change the same rules on a push. |
| #2500 | #2936 | unclear | Its text does not name #2936, and git needs none. |
| #2526 | #2524 | unclear | Its text does not name #2524; both change the trace. |
| #2526 | #2527 | unclear | Its text does not name #2527; both change the trace. |
| #2637 | #2635 | order | Its table names where the requirements live now; it goes over alone, and is wrong until #2635 is there. |
| #2637 | #2636 | order | Its table names where the RAID entries live now; it goes over alone, and is wrong until #2636 is there. |
| #2637 | #2564 | order | Its table names where the gate reviews live now; it goes over alone, and is wrong until #2564 is there. |
| #2568 | #2516 | order | The page can give the verdict of a gate only with #2516; it shows the steps without it. |
| #2518 | #2527 | order | It works on the trace as it is; #2527 only gives both one reader. |
| #2500 | #2759 | order | It wants one form of an installed module; the installer of #2759 is out of the trial branch, so the design needs a new look. |
| #2866 | #2597 | order | Its text gives only an order: both change the same file of the flow tool. |
| #2635 | #2643 | needed | Its requirements are files in the form that the template of #2643 gives. |
| #2636 | #2644 | needed | Its entries are files in the form that the template of #2644 gives. |
| #2528 | #2527 | needed | It asks se change suspects of #2527 what a late idea touches. |
| #2528 | #2597 | needed | It writes its note with the writer that #2597 makes in the flow tool; that half is in se-flow. |
| #2541 | #2902 | needed | What it publishes leaves the computer, so it goes through the check of #2902. |
| #2617 | #2610 | needed | It judges the scripts that #2610 collects. |
| #2913 | #2614 | needed | Its decisions stand in the document of the retro that #2614 makes. |
| #2794 | #2759 | needed | Its test module comes from an installed folder, which #2759 makes; the trial branch took that installer out, so the design needs a new look. |
| #2794 | #2760 | needed | Its test module runs in a program of its own, and #2760 brings that. |
| #2559 | #2558 | needed | It reads the answers in the form that #2558 writes. |
| #2560 | #2559 | needed | Its form comes back through the reader of #2559. |
| #2560 | #2558 | needed | It draws the fields of #2558. |
| #2567 | #2445 | needed | It draws the ends of the streams that #2445 works out. |
| #2567 | #2917 | needed | It takes the runs of main from #2917; that half is in se-flow. |
| #2568 | #2564 | needed | The page has its place and its start from #2564. |
| #2572 | #2614 | needed | It is the page of the decisions that #2614 makes. |
| #2730 | #2511 | needed | It takes the old guard away, and #2511 has the new place of two of its rules. |
| #2516 | #2515 | needed | The verdict is about the gate steps of #2515. |
| #2517 | #2515 | needed | The notes hang on the gate steps of #2515. |
| #2517 | #2516 | needed | The verdict of #2516 asks it whether each note has its answer. |
| #2517 | #2816 | needed | It uses the shape of an open point that #2816 makes. |
| #2518 | #2515 | needed | The gate step of #2515 gives the reviewer the change. |
| #2518 | #2516 | needed | It begins at the last passed verdict of #2516. |
| #2518 | #2517 | needed | Git needs it: it stands on the same files, though the text does not name it. |
| #2519 | #2515 | needed | It uses the chapters and steps of #2515. |
| #2627 | #2626 | needed | It is a part of the tool that #2626 makes. |
| #2628 | #2627 | needed | It uses the start and the stop of #2627. |
| #2902 | #2510 | needed | It reads your own push in se pre-push, which #2510 makes. |
| #2962 | #2985 | needed | Its requirements follow the answers of #2985. |
| #2769 | #2768 | needed | It removes the old loader after #2768 moved the templates off it. |
| #2527 | #2524 | needed | It takes over a test from the package that #2524 deletes. |
