# drop-tools: Vale and lefthook go (CR-13 #828, #829)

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
- SE's pre-push hook: the se component ships `hooks/pre-push`, mode 755, in the lockfile. It runs
  `<install>/bin/se hook pre-push "$@"`. It replaces `components/lefthook/lefthook.yml` in the install chain, and
  `RUNME setup remove --all` removes it with SE.
- Packages: Git only (`packages()`, the real door's probes, the release source, the OS suite's package). The
  programs list has no vale and no lefthook. `RUNME setup list/remove` know only se and git.
- `RUNME setup install <component>` now takes a package that is on the machine at the version SE requires as it is,
  with no line, as the install line does. Before, it called `apt install git=2.43`, and a real apt refuses that pin.
  The reference cases need this (see below).
- The real runner: with `SE_REFERENCE=1`, a reference case's PATH also holds the folders of apt, dpkg and ldconfig
  (winget on Windows). The runner no longer links a host vale or lefthook.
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
| Q17.vc | removes git and installs it again; list wants se, git, claude | one package: the order claim is now a removal and an install |
| Q17.vd | removes git and installs it again | sample component |
| Q17.ve | changes `{install}/hooks/pre-push` by hand, then installs git | the changed file is now one of the se component |
| F3.vb | list wants git | the sample missing package |
| F3.vc, F3.vd | Git 2.43 on the machine, the source offers 2.50 | the sample older package |
| F22.vd | the second RAID risk is "Git drops a flag" | only its text named Vale |
| F32.v | no longer real_only | SE's own rules run in memory too |
| F40.vc, F40.vf | the fake fails "install git" | the OS suite installs git now |
| F3.ve | deleted | It was the real form of F3.vb: "installs a missing dependency". Git is on every machine that ran the README line, so no real install of a missing package can happen. F3.vb keeps the claim in memory. |
| F10.vf | deleted | "A check tool that is not installed gives se-001": no check tool is left. C38.e1 now names contextgit and is the case "a missing program says how to repair" of the programs contract suite. |

## Tests

- `cd se && go test ./...`: all packages pass (no vale, no lefthook on PATH).
- `go test ./tests/` (memory): 197 cases; 156 pass, 0 fail; 32 real-mode only, 9 release suite.
- `SE_MODE=real go test ./tests/`: 145 pass, 0 fail; 3 reference only, 23 memory only, 26 release suite. Before this
  item, 20 cases failed in real mode, for Vale missing or apt hidden from the case.
- Reference: `SE_MODE=real SE_REFERENCE=1 go test ./tests/ -run 'TestCases/(F3.ve|Q17.vc|Q17.vd|Q17.ve)$'` on this
  machine (Ubuntu, root): Q17.vc, Q17.vd and Q17.ve pass; F3.ve no longer exists. They call no apt: Git is on the
  machine, so each install takes it as it is.

## For the next worker

- No code ever wired lefthook into a project, and `se hook pre-push` is not a command yet (`se hook` reads harness
  events). So `hooks/pre-push` sits in the installation and no project runs it. Wiring it in (for example `se new`
  writes `.git/hooks/pre-push`, and keeps a hook the project already has with a finding) needs `se hook pre-push`
  first. That is E8 work beyond rows 828 and 829.
- The three Q17 reference cases no longer touch the package manager. They could run on any machine; the flag stays
  until someone decides.
- Row 829 says "apt for Git only". C22 use 1 still names uv (APM, contextgit, git-cliff, pytest-testmon) and npm
  (ccusage) as later sources; only Vale and lefthook left that line.
- The word list is in Go now. The person can no longer tune it in `.vale/styles/SE/Words.yml`.
- The real door's winget line uses the id `git`; winget's id is `Git.Git`. Not checked on Windows.
- `designs.py` E6 still names the code folder `styles/` (Vale's styles). Not changed.
- The generated book (`book/ch3.md`, `book/ch5.md`) still names Vale and lefthook in the decision history. Not
  changed.
- Rebased onto concept-research at 875ec30. suite-fix had not landed; one conflict in `ch6/contracts.py` (C21 use 1
  of CR-13 #830 next to my uses 2 and 3), resolved by keeping both.
