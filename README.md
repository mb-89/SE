# SE

SE teaches a coding agent systematic engineering. You say what you want; the agent asks what it needs, designs it with you, tests it and builds it.

## Install

You need Claude Code or the GitHub Copilot CLI, installed and signed in. The released version:

```sh
git clone --branch release https://github.com/mb-89/SE.git se
se/RUNME setup install
```

Without Git: download the [ZIP of the released version](https://github.com/mb-89/SE/archive/refs/heads/release.zip), unpack it to `SE-release`, and run `sh SE-release/RUNME setup install`. On Windows: `powershell -ExecutionPolicy Bypass -File SE-release\RUNME.ps1 setup install`.

For the development version, clone with `--branch dev`. RUNME installs everything that is missing, then starts your agent with SE.

## Run the showcase

```sh
se/RUNME showcase
```

It makes a scratch project and starts your agent with SE on a small goal: a tool that renames photos by the date they were taken.

## Documentation

The full documentation: [released version](https://mb-89.github.io/SE/) or [development version](https://mb-89.github.io/SE/dev/).

## Who it is for

People who build software with Claude Code or GitHub Copilot, and who want the agent to work to a method: requirements, design and tests before code.
