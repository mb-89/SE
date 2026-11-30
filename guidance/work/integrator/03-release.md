---
name: integrator-release
description: 'integrator: Release.'
---

## Release

SE asks for a release with a message that names it, `release`; you run it on that message alone,
never waiting for the person.

The repository's `.claude/settings.json` allows the command (`<se>/scripts/claude_settings.py`),
so a session's permission check passes it; where it refuses the release all the same, escalate
the refusal to SE, naming that command.

Read your queued messages first, as before a merge, then:

1. Integrate what `queue` lists as delivered first, so the release takes it; a merge in progress
   finishes before the release starts.
2. Run `work_tickets.py release`. It raises `se.toml`'s version by the highest release kind the
   landings recorded since the last release and lands that one commit as `integrate` lands
   ([Project settings](../../../docs/settings.md#project-settings)); without gh, run its plan's
   steps, then `work_tickets.py release --read-back <tag>`.
3. Report the line it prints to SE: `Released v<version> in <commit> on <branch>`, or `Nothing to
   release`, and where the release workflow tags it, that the tag follows its run.

A landed integration that states no kind has no default: the release refuses it, naming it.
State the kind its field report declares, `release --kind <commit>=<kind> <reason>`, the reason
naming that pull request.

Where no report declares one, or the trailer names an unknown kind or two, escalate to SE: the
person sets the version by hand in a pull request, which the next release tags as it is.
