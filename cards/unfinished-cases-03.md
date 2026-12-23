# Unfinished cases of stories 3.1 and 5

Nine cases stay red until something is built or the owner decides.
Two of them, and the installer half of a third, already have an open issue.

## A project setting says who and why, but not when (S3.1.u2.e1, S3.1.u4.e3)

**Issue:** What you set in a chat or a project shows in the bar and in the log (#3012)

- **What:** Story 3.1 expects who, when and why in `se.yaml`. SE writes the value, the reason and `by: person`.
  The time is missing. For a setting that is no guard, SE also writes no line into the log.
- **For whom:** a person who later asks when a rule was switched off, and the retro, which reads the log (F11.c).
- **How big:** small. The log line is one condition in `se/internal/settings/cfg.go`. A time in `se.yaml` needs a new field
  in each reader of the file.
- **Proposal:** Log every change of a project setting, with its reason. Leave the time out of `se.yaml`: Git says when a line came in.
  The owner changes the words of the two lines in the story.

## The refusal in the chat names only the shell (S3.1.u2.e3)

**Issue:** What you set in a chat or a project shows in the bar and in the log (#3012)

- **What:** Story 3.1 expects "in the shell or on the cockpit's settings view". SE says "in the shell".
  The settings view was closed as not planned (#2570), so SE is right and the story is old.
- **For whom:** a person who types `--project` in the chat.
- **How big:** no code. One line of the story, one line of its table, and F11.a.
- **Proposal:** The owner takes the settings view out of the story. The refusal can then be tested at once: the recorded walk
  of the story has it already.

## The status bar follows a level that you set for the chat (S3.1.u1.e2)

**Issue:** What you set in a chat or a project shows in the bar and in the log (#3012)

- **What:** You set `rule.chk-001.level` to warning for the chat. The story expects the finding to move from E to W in the status bar.
  A trial on the installed program showed E 2 and W 0 before and after. SE keeps the findings at the levels of the project.
- **For whom:** a person who lowers a level so that a half-finished part does not block them. The bar still shows an error.
- **How big:** medium. The bar reads one count for the whole project, and it needs a count for each chat.
  The story also says "was error", but the default of this rule is warning now.
- **Proposal:** Build it: the bar counts the open findings at the levels of its own chat. The story then uses a rule that is an error by default.

## Install a component by its name (S3.1.u5.e1, S3.1.u5.e2)

**Issue:** MOD1.11 Installer outside the system (#2759)

- **What:** `RUNME setup install cad` is refused: "unknown component: cad". Only `git` is known. So `RUNME setup list` cannot show cad.
- **For whom:** a person whose project needs a tool of its own.
- **How big:** large.
- **Proposal:** No new issue. #2759 (Installer outside the system) moves the installer, and #2899 says that a component from another
  repository belongs to #2759. The two lines of the story go into its checks.

## Switch a component off for the next session (S3.1.u5.e3)

**Issue:** MOD1.11 Installer outside the system (#2759)

- **What:** SE takes `component.release-notes off` and keeps it, but nothing acts on it at the next session.
  Only the setup reads it, and only for a component from a folder of yours (#2500).
  A module that `se.yaml` names stays on. No component has the name release-notes.
- **For whom:** a person who does not want a part of SE in this project.
- **How big:** small to medium. The hub and the list of the commands ask the setting when they read the modules of a project.
- **Proposal:** Add it to #2759, which starts every module from the list of components. Until then the help of the setting promises too much.

## Confirm a release on a page (S5.u3.e2)

**Issue:** PG14 Release confirmation page (#2574)

- **What:** A page with the button "Release 1.2.0", also from a cloud session. Nothing of it is built.
- **For whom:** the person who releases and has no shell.
- **How big:** see the issue.
- **Proposal:** No new issue: #2574 (Release confirmation page) has it, with its open point about the cloud session.

## The status bar leads to the documentation (S5.u4.e1)

**Issue:** The status bar leads to the documentation of your project (#3013)

- **What:** The `[?]` of the status bar puts `/se:help` into the prompt. It links no documentation.
  `se release` can publish the pages of the release and of the development version (#2541). SE does not know their address.
- **For whom:** a user of the project who wants to read how it works.
- **How big:** small. One setting with the address of the pages, and one link in the bar.
- **Proposal:** A new issue after #2541: a setting `release.docs`. The answer of `/se:help` shows the two links when the setting has a value.
  The owner decides whether the `[?]` stays the way to the help.
