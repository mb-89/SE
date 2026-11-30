# Agent guide (se)

- Setup, once per clone: `scripts/setup.sh` (`scripts/setup.ps1` on Windows), which installs the
  hooks that run the public check on every commit and push; a clean machine starts at
  [Getting it running](docs/install.md#getting-it-running).
- The guidance command comes first: before any work, run
  `uv run python scripts/se_guidance.py collect --tags project` and read what it prints. SE's own
  guidance lives in [guidance/project/](guidance/project/), the rules in
  [guidance/rules/](guidance/rules/) ([docs/guidance.md](docs/guidance.md)).
