# How big obs-html is

**Bottom line.** The 46 MB were recordings of the browser tests, and they are out: `provisional/dev` has them in 1.1 MB. What is left is their
history. The history of `main` is 4.3 MB. A plain merge of `provisional/dev` makes it 18.7 MB for good. As one commit it makes it 5.3 MB. So the
one thing to decide is how that branch goes into `main`. The rest is small and makes sense.

Measured on `provisional/dev` at `ed6a9c4`, read only. Nothing in that repository was changed. An MB is 1,000,000 bytes.

## What the 46 MB were

On six branches the tests kept 48 MB of recordings, one large file for each state of a page. There is no picture in the repository. The commit
"The browser's recordings take 1 MB in place of 48" wrote each answer once and dropped no test. It is in `provisional/dev`. A test there keeps the
recordings below 2 MB. `main` never had the 48 MB.

## What a clone weighs

| Clone | Git data | With the files |
|---|---|---|
| Plain, all branches | 19.7 MB | 28.9 MB |
| `main` alone (`--single-branch`) | 4.8 MB | 14.0 MB |
| `main` with `--depth 1` | 2.5 MB | 11.7 MB |
| `provisional/dev` with `--depth 1` | 3.0 MB | 14.2 MB |
| `provisional/dev` with its history | 19.3 MB | 30.4 MB |

These are sizes on the disk, so they are a little above the sum of the files. Of the 19.3 MB of all branches, 13.5 MB are old recordings.

## The ten largest things in the files

`provisional/dev` has 510 files with 9.9 MB.

| Thing | KB | Who needs it |
|---|---|---|
| `.flow/flow.html`, the copy of the flow tool | 1,217 | Who works on obs-html |
| Recordings of the browser tests, 59 files | 1,134 | The tests; they stand for a real browser |
| `plotly-basic.min.js` | 1,071 | A user: it goes into each page with a plot |
| Documents that the tests read, 22 files | 808 | The tests; a script can make them from another repository, obs |
| `pdf-lib.min.js` | 525 | A user: it goes into each page that writes a PDF |
| `fake-browser.cjs` | 203 | The tests |
| `expectations.yaml` | 184 | The tests |
| `spec/artifact-ui.md` | 162 | A user: the package holds the specification |
| `docs/retro-until-2026-11-25.md` | 154 | Nobody that uses or builds it |
| `artifact.js` | 145 | A user |

## What a user gets

The package is 1.4 MB to load and 4.5 MB unpacked. No test and no recording is in it. Installed with all that it needs, it takes 237 MB on Linux:

| Part | MB |
|---|---|
| Playwright, which prints a PDF through a browser | 144 |
| sympy, which obs needs | 31 |
| Pillow | 22 |
| obs | 10 |
| pypdfium2 | 9 |
| obs-html itself | 5 |

The browser that Playwright starts comes on top, about 300 to 410 MB.

## Proposals, the largest gain first

| Proposal | Gain | Cost |
|---|---|---|
| 1. Playwright is an extra that only a PDF needs | 144 MB of each installation without PDF, and the browser | The first PDF asks for one more installation. A change in `pyproject.toml`, `pdf.py` and the help |
| 2. `provisional/dev` goes into `main` as one commit, and the branches with the old recordings are deleted | 13.4 MB of each clone of `main`, for good | `main` does not show the 99 commits one by one. The provisional branches are gone, or stand in another repository |
| 3. The line in the README clones with `--depth 1` | 2.3 MB of a clone today, and 16 MB if `provisional/dev` is merged as it is | Not tried: whether `RUNME update` works in such a clone |
| 4. The build fetches plotly and pdf-lib, as it does math.js | 1.6 MB of the files. Nothing of the history or the package | npm has to answer for one more thing at the build |
| 5. The old retro goes; Git keeps it | 0.2 MB of the files | None |

Proposal 2 has a date: it is lost with the first plain merge. It needs both halves. A plain clone takes each branch, so one branch with the old
recordings is enough to bring them all.

## What stays

- **The recordings, 1.1 MB.** They let the tests run with no browser.
- **The documents of the tests, 0.8 MB.** Made on demand, each test run would need obs beside it.
- **The copy of the flow tool.** The same choice as in SE.
