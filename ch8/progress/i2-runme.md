# i2-runme: RUNME setup

- Built: `RUNME setup install|upgrade|list|repair|remove` in `se/internal/install` (E1): packages git, vale and
  lefthook through the OS door, SE releases from the new release source `internal/io/releases` (C22, fake only),
  the installed files (embedded `install/release/`) and `apm.lock` (JSON: release, harnesses, packages, SHA-256 per
  file), the harness files in the home folder (C23). The session start (E2) says "SE <installed version>, ..."
  first, after the critical se-008 lines of `install.Verify` (lockfile, shell door registered). Every other RUNME
  command goes to `se`. `se install` and `se upgrade` are gone from the registry.
- I/O changes: `sio.IO` has OS, Releases, Home and Install; the OS door has Remove and Packages and its fake does
  the package operations (taught `apt`/`winget`, fail, takes fake time); the clock has After; the files module has
  Remove and a home area that only E1 writes. The runner's memory world builds these fakes; a harness stand-in
  answers `--version` without a record (UC1.f1b and the retro case count the records).
- Next worker: the real release source, the OS door's real package operations, `--from <build>`, C21.e1 (source
  allowlist), C22.e1 (hash), C23.e1 (harness version) and Q16 (confirm before writing harness settings) are not
  built. `se install --repair` is still the remedy text in programs, checks, testsel and land. S1.r3's want holds
  when SE does nothing (SE_WRONG).
