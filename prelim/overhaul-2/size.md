# How big the repository is

**Bottom line.** The repository had 340,217 lines and 15.3 MB. The cuts took 17,646 lines and 0.7 MB: copies and made files, and code that no
program called. With the work of three other branches it now has 323,149 lines and 14.6 MB. Nearly three quarters of the lines are Go. Tests are more lines
than the program they test. Five more things hold 3.3 MB. Three of them, with 1.7 MB, go at the start of the overhaul. The other two stay: the copy
of the flow tool, and the trace that this tool reads.

## What it consists of

| Kind | Files | Lines before | Lines now | KB before | KB now |
|---|---|---|---|---|---|
| Tests in Go | 699 | 123,782 | 123,853 | 4,624 | 4,632 |
| The program in Go | 529 | 110,624 | 109,548 | 3,709 | 3,682 |
| The copy of the flow tool | 2 | 25,185 | 25,185 | 1,548 | 1,548 |
| Documents of the design and the build | 107 | 16,513 | 16,734 | 1,302 | 1,317 |
| One picture | 1 | 0 | 0 | 1,266 | 1,266 |
| Manifests, contracts and other parts of the program | 69 | 8,966 | 8,915 | 451 | 450 |
| Cases of the requirements | 47 | 11,998 | 10,398 | 392 | 333 |
| Generated and kept | 13 | 18,989 | 4,451 | 850 | 302 |
| Test data | 148 | 4,902 | 4,806 | 254 | 251 |
| Requirements, stories, use cases and risks | 203 | 5,523 | 5,528 | 249 | 250 |
| Forms, process and guidance that SE ships | 221 | 6,604 | 6,604 | 236 | 236 |
| Pages written by scripts that are gone | 8 | 2,713 | 2,713 | 195 | 195 |
| The listener of tool calls, a side tool | 23 | 2,904 | 2,904 | 100 | 100 |
| Rules, settings and workflows | 27 | 1,514 | 1,510 | 77 | 77 |

"Before" is the state before the cuts. "Now" is the head that joins the cuts with MOD2, own-hub-2 and smaller-rules, so it is not the cuts alone.
A KB is 1,000 bytes. The size of obs-html stands in `size-obs-html.md`.

## The ten largest things that can go with nothing lost

| Thing | KB | Lines | State |
|---|---|---|---|
| The copy of the flow tool, `.flow/flow.html` | 1,548 | 25,181 | Stays: without it the first start needs the network. |
| The picture `ch4/i2/box/box.png` | 1,266 | 0 | Goes at the overhaul: its facts stand in `box.yaml` beside it. |
| The contract cases, `se/tests/contracts/cases.yaml` | 372 | 11,408 | Gone: the test makes them. |
| 19 documents that no other file names | 201 | 2,565 | Goes at the overhaul: Git keeps them. |
| Eight pages of scripts that are gone, in `ch6/i2` and `prelim` | 195 | 2,713 | Goes at the overhaul: a test that reads `ch6/i2/plan.md` changes first. |
| The trace for the flow tool, `ch6/i2/trace65.json` | 138 | 677 | Stays until the flow tool changes: it reads the file. |
| The page of the contracts, `ch6/i2/contracts.md` | 114 | 1,496 | Gone: `go run ./tests/contracts/write contracts.md` makes it. |
| The cases that nobody has written yet | 59 | 1,600 | Gone: the runner makes them. |
| The descriptions in the list of the errors | 42 | 446 | Gone: they stand in the manifests. |
| The defaults in the test data of the settings | 18 | 1,141 | Gone: a fixture has them. |

The code that no program called is no big thing: about 1,000 lines of the program. `gone.md` has the list.

## What was looked at and stays

- **The picture, packed better.** 245 KB less without a change of a pixel. Git would then keep both pictures, so each clone would grow.
- **Files that stand twice.** Only small ones, such as the hook before a push. Each is needed at its place.
- **Test data that no test names.** The tests of the contracts read each file of its folder.
- **The history of Git.** It stays as it is.

## The 19 documents that no other file names

The search was for the name of the file. A text can still speak of a package by its id. Before a record of a package goes, its id goes into
`ch7/i2/packages/archived.txt`, which a test reads.

- `ch4/i2/open-questions.md`
- `ch5/i2/5.1-pugh.md`
- `ch5/i2/fit/cases.md`
- `ch5/i2/fit/trace.md`
- `ch5/i2/hub-faults.md`
- `ch5/i2/note-head.md`
- `ch5/i2/optimal.md`
- `ch6/i2/consistency.md`
- `ch8/verdict-long-sessions.md`
- `prelim/design-input/TF2.md`
- `ch7/i2/packages/BM1.1.md`
- `ch7/i2/packages/BM1.2.md`
- `ch7/i2/packages/CP1.md`
- `ch7/i2/packages/ER1.md`
- `ch7/i2/packages/MOD1.12.md`
- `ch7/i2/packages/PS2.1.md`
- `ch7/i2/packages/ST1.8.md`
- `ch7/i2/packages/WE1.2.md`
- `ch7/i2/packages/WQ5.2.md`
