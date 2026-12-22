# Shell quoting: why agents keep breaking commands, and what SE does about it

The person sees the same failure in almost every session on Windows. An agent writes a command, the shell changes
its quotes, and the command fails or does something else. Earlier field reports name it too ("a one-liner was
mangled by native-command quoting"). This note collects what others found and what SE does.

## What others report

The problem is common. Agent projects on Windows report the same failures:

- **Bash habits in PowerShell.** Models write bash quoting. In PowerShell a backslash is literal, `$` expands inside
  double quotes, and the backtick is the escape character. Markdown with code spans in a double-quoted argument is
  silently changed ([octo-agent #2564](https://github.com/open-octo/octo-agent/pull/2564),
  [gemini-pc-agent, issue 6](https://github.com/AmajinXLab/gemini-pc-agent/issues/6)).
- **Nested shells.** A script wrapped in `powershell -Command "..."` loses its `$` variables to the outer shell, and
  Windows PowerShell 5.1 changes embedded quotes ([sidekick #60](https://github.com/eponce00/sidekick/pull/60),
  [CraftBot, issue 475](https://github.com/CraftOS-dev/CraftBot/issues/475)).
- **Wrong shell for the syntax.** The agent writes PowerShell syntax, and the tool runs `cmd.exe`, or the reverse
  ([codex, issue 9581](https://github.com/openai/codex/issues/9581),
  [obsidian-copilot, issue 3867](https://github.com/logancyang/obsidian-copilot/issues/3867)).
- **Argument passing to programs.** Before PowerShell 7.3, PowerShell built one command line string for a native
  program, so embedded quotes and empty arguments broke. From 7.3, `$PSNativeCommandArgumentPassing` passes a real
  argument list, but `cmd.exe`, batch files and a few others still get the old style
  ([about_Parsing](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_parsing),
  [PowerShell, issue 15239](https://www.github.com/PowerShell/PowerShell/issues/15239)).
- **The harness's shell.** Claude Code on Windows uses Git Bash when it finds it and PowerShell when it does not
  ([claude-code, issue 53068](https://github.com/anthropics/claude-code/issues/53068)). So the same agent meets different
  quoting rules on different machines.

The fixes others use are these. Tell the agent which shell it is in and that shell's rules. Never wrap a command in
a second shell. Put any script into a file and run the file. Use single-quoted here-strings. Or refuse risky commands
before they run ([open-garden-planner #1033](https://github.com/cofade/open-garden-planner/issues/1033)). Reminders alone
do not hold: the same mistake comes back in the next session. A check that refuses the command does hold.

## What SE does (DEC-U28)

1. **No code through a quoted argument.** A command that is more than one program with plain arguments goes into a
   file in the session's scratch folder and runs by its path (`python -I x.py`, `pwsh -NoProfile -File x.ps1`,
   `bash x.sh`). Long text for a command (an issue body, a commit message, Markdown) goes in a file or on standard
   input, never in a quoted argument.
2. **One shell, never nested.** No `powershell -Command "..."`, `pwsh -c "..."`, `bash -c "..."` or `cmd /c "..."`
   inside another shell.
3. **PowerShell 7.3 or later only.** Windows PowerShell 5.1 passes arguments to programs the old way. The setup
   installs PowerShell 7 (Story 1 already assumes it).
4. **SE's own tools never use a shell.** SE is Go: it starts programs with an argument list (`exec.Command`), never
   a joined string. Every `se` command that takes long text takes a file or standard input.
5. **A guard refuses the risky forms before they run** (the shell-safe enabler, SH1). It answers `guard/check` for a
   shell call. The risky forms are a nested shell with an inline script, and `python -c` or `node -e` with quotes.
   So are a backtick or `$` inside double quotes in PowerShell, and an expanding here-string. Its remedy names
   the file route. Its test cases are the failures above and those in the field reports.
6. **The brief names the shell.** The brief says which shell the worker runs in, and points to rules 1 and 2.
