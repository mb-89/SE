---
name: status
description: Show SE's status counts, or what is behind one count. Usage /se:status [filter], for example /se:status S, /se:status kind: W or E
argument-hint: "[filter, for example S or kind: S]"
allowed-tools: Bash(se status:*), Bash(se status), Bash(.se/bin/se status:*), Bash(.se/bin/se status)
---
Run SE's status command and show its output to the person exactly as it is, in a code block, with no comment.

- The filter is: `$ARGUMENTS`. An empty filter gives all seven counts.
- Run `se status` with the filter as one word in single quotes, for example `se status 'kind: S'`. With no filter, run `se status` alone.
- If `se` is not on the PATH, run `.se/bin/se status` from the project folder instead.
- If the command fails, show its error line as it is. Do not run another command in its place.
