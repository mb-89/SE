# drop-tools: Vale and lefthook go (CR-13 #828, #829), and RUNME with no harness (CR-13 #831)

## What changed

- E6 checks the two prose rules itself, in Go (`se/internal/checks/prose.go`, which replaces `vale.go`). The rules
  are sentences of at most 25 words, and SE's word list (the list of the old `Words.yml`). The rule id stays doc-003.
  The finding texts stay as Vale gave them:
  - `SE.Sentences: Write shorter sentences: at most 25 words (ASD-STE100).`, remedy `split this sentence into
    shorter ones`, on the line where the sentence starts.
  - `SE.Words: Use the common word 'use', not 'leverages' (ASD-STE100).`, remedy `replace "leverages" with "use"`.
  - Code is not prose: fenced blocks, code spans, link targets and front matter are skipped. A sentence ends at
    `.`, `!` or `?` before a space or a line end, and at a blank line, a heading or a list item.
  - Vale's built-in style is gone: no spelling, no repetition, no grammar.
- No check tool runs now, so se-001 has no source. The rule stays declared (C05). A se-001 finding that Vale left on
  a prose file closes at the file's next check. `toolLevel`, `served`, `valeCause` and `valeRemedy` are gone.
- `se new` writes no `.vale.ini` and no `.vale/styles/`. `checks.Start` is gone. The files module no longer owns
  `.vale.ini`, `.vale/` or `lefthook.yml`. A project that has them keeps them as the person's files.
- `se bench`: the use "Vale" is now "prose" (the prose rules on the bench's sample file).
- SE has no Git hook; lefthook's was never wired either. `components/lefthook/lefthook.yml` is gone, and nothing
  takes its place. The checks run through `se push dev`, and the shell door warns on a bare `git push`. C18's
  standard says so.
- Packages: Git only (`packages()`, the real door's probes, the release source, the OS suite's package). The
  programs list has no vale and no lefthook. `RUNME setup list/remove` know only se and git.
- `RUNME setup install <component>` now takes a package that is on the machine at the version SE requires as it is,
  with no line, as the install line does. Before, it called `apt install git=2.43`, and a real apt refuses that pin.
  The reference cases need this (see below).
- The real runner: with `SE_REFERENCE=1`, a reference case's PATH also holds the folders of apt, dpkg and ldconfig
  (winget on Windows), for later reference cases. The runner no longer links a host vale or lefthook.
- winget names Git by its id `Git.Git` (`sio.WingetID`): the OS door's install and remove lines, and the remedy
  "winget uninstall --id Git.Git".
- CR-13 #831: `RUNME setup install` with no harness found installs SE all the same, exit 0, and starts no session.
  Its answer is the line of the row. `RUNME setup list` then says "no harness" in its first line. C21's error
  line became use 13, so C21's errors are now e1 to e3. The cases that served e3 and e4 now serve e2 and e3.
- `ch6/contracts.py` and `ch6/designs.py` changed in place (no line removed, so no use number moves); the JSON is
  written again. `check62.py`: 0 errors.

## Cases

| Case | Change | Why |
|---|---|---|
| S1.r2 | list wants se, git, claude | Git is the one package |
| S1.r3 | the second install line names no git | as before, for the one package |
| S6.r1b | the empty list names no claude, no git | as before |
| UC1.f1b, UC8.f1, UC8.f1b | git is the package that fails | the sample missing package (memory) |
| Q15.vb | the install of git takes 130 s | the sample slow operation (memory) |
| Q17.vb | removes git: "removed git", "used by: every element" | the sample component |
| Q17.vc | removes git and installs it again; list wants se, git, claude; no longer a reference case | one package: the order claim is now a removal and an install; no package manager runs |
| Q17.vd | removes git and installs it again; no longer a reference case | sample component |
| Q17.ve | changes `{install}/hooks/pre.sh` by hand, then installs git; no longer a reference case | lefthook's file is gone; the changed file is one of the se component |
| UC1.f1 | exit 0, the no-harness line; serves C21.u13 | CR-13 #831 |
| UC1.f1c | the list names se and "no harness"; serves C21.u13 | CR-13 #831: SE is installed |
| UC1.f1b, UC8.f1, UC8.f1b | serve C21.e2 and C21.e3 | C21's errors renumbered |
| F3.vb | list wants git | the sample missing package |
| F3.vc, F3.vd | Git 2.43 on the machine, the source offers 2.50 | the sample older package |
| F22.vd | the second RAID risk is "Git drops a flag" | only its text named Vale |
| F32.v | no longer real_only | SE's own rules run in memory too |
| F40.vc, F40.vf | the fake fails "install git" | the OS suite installs git now |
| F3.ve | deleted | It was the real form of F3.vb: "installs a missing dependency". Git is on every machine that ran the README line, so no real install of a missing package can happen. F3.vb keeps the claim in memory. |
| F10.vf | deleted | "A check tool that is not installed gives se-001": no check tool is left. C38.e1 now names contextgit and is the case "a missing program says how to repair" of the programs contract suite. |

## Tests

- `cd se && go test ./...`: all packages pass (no vale, no lefthook on PATH).
- `go test ./tests/` (memory): 197 cases; 156 pass, 0 fail.
- `SE_MODE=real go test ./tests/`: 148 pass, 0 fail; no reference case is left. Before this item, 20 cases failed
  in real mode, for Vale missing or apt hidden from the case.
- Q17.vc, Q17.vd and Q17.ve call no apt: Git is on the machine, so each install takes it as it is. They pass in
  every real run now. F3.ve no longer exists.

## For the next worker

- C22 use 1 still names uv (APM, contextgit, git-cliff, pytest-testmon) and npm (ccusage) as sources of other
  components. They stay; only Vale and lefthook left that line.
- The word list is in Go now. The person can no longer tune it in `.vale/styles/SE/Words.yml`.
- The winget id `Git.Git` is not checked on a Windows machine.
- `ch7/tests.json` is a chapter 7 snapshot of `ch7/scaffold.py`, numbered before CR-13. For C21 it lists u1 to u5,
  e1 and e2; its e2 is the old "no harness" error (now C21.u13). It stays as it is.
- `designs.py` E6 still names the code folder `styles/` (Vale's styles). Not changed.
- The generated book (`book/ch3.md`, `book/ch5.md`) still names Vale and lefthook in the decision history. It
  may keep them.
- The prose rules treat a table cell as the end of a sentence.
- Rebased onto concept-research at de39abb (a merge keeps the commits pushed earlier); suite-fix had not landed. One conflict in `ch6/contracts.py`: C21 use 1
  of CR-13 #830 sat next to my uses 2 and 3. I kept both.
