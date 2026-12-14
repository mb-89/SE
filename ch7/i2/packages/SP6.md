---
id: SP6
title: Status bar spike
kind: spike
group: SP6
element: Agent binding
serves: [IF4.a]
in: []
where: [ch5/i2/spikes/status-bar/]
---
# SP6 Status bar spike

For the person:

- The spike finds out where SE can show one status row under the prompt. The row holds the version, the queue,
  open notes, findings, the work in progress and help. It changes nothing on your machines.
- I test the terminal and the stream channel of the apps myself. The desktop app, VS Code and the Claude app stay
  "not seen" until you look at a test row there. SE then shows the row only where it was seen.
- Choice: the row is refreshed from a file SE writes, so it costs no model tokens. Rejected: a row that the agent
  prints, which costs a turn and is gone after the next message.
- Risk taken: where the row is not seen, the start report and `se check` stay (DEC-U4). This is the agreed fallback.
- Your part, if you want the bar in the apps: open one test session of mine in each app you use. Per app, say if
  the row shows and what a click on a count does. If you skip this, those apps keep the start report.

## What the package does

It tests the claim of A25 (`prelim/design-input/SP6.md`). A plugin that SE ships shows one status row under the
prompt. The row is refreshed from a file that SE writes, with no model turn. It shows in the terminal and in a
cloud session that the person follows in the Claude app. The note `ch5/i2/spikes/status-bar/note.md` marks each of
the six predictions held, failed, not seen, or from documentation, per surface and with versions. AB5 (the status
bar) builds on the note. If the row holds nowhere outside the terminal, DEC-U4's refutation applies: the start
report and `se check` stay for those surfaces.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| S1 | Take the claim, the six predictions and the two refutations of the preliminary input as they are. | They are clear and each can fail. | New predictions: nothing in the code or the records asks for more. |
| S2 | The probe is a plugin `se-statusbar-probe` with two routes. Route A: Claude Code's `statusLine` command, which runs a small script that prints the file's text. Route B: a mod made with the plugin-authoring skill (status row or band), refreshed by a timer from the same file. | Route A is documented and runs in every terminal. Route B is the claim's route for the apps. Both read one file, so one writer serves both. | A hook that prints the row (`SessionStart`, `UserPromptSubmit`): it runs on events, not on a timer, and its text enters the model's context. |
| S3 | The writer is a throw-away shell loop that writes the row file every 2 s with a counter. The row is a fixed sample: `SE 0.2 · Q 2 · N 1 · S 0 · I 3 W 1 E 0 C 0 · WP-12 · ?`. | A counter shows the refresh. The sample has every part the status summary holds (`work/state`, DEC-U17). | SE's real `work/state`: WQ1.1 does not exist yet, and the spike tests the surface, not the data. |
| S4 | "No model tokens" means the session's token count does not change over ten refreshes. I read it from the transcript before and after. | The claim is about cost. The transcript gives the count on every surface I can run. | A time measure: no clock is needed (DEC-U38). |
| S5 | I run the terminal UI through a pseudo-terminal, with a copy of the config folder, and read the screen text. I run print mode and the stream-json channel the same way as SP7. | SP7 did this and it worked. The copy keeps this session's own config unchanged. | Leave the terminal to the person. |
| S6 | Surfaces I cannot see (desktop app, VS Code, the Claude app for a cloud session) stay "not seen". The note gives the person one short check list for them. I do not mark them from the plugin's own report. | Only a person sees those screens. A self-report would mark a surface held without evidence. | Mark them from documentation: the documentation does not say what a mod shows in each app. |
| S7 | Links (prediction 3): the row's counts carry `/se:` commands and page addresses. Where the terminal shows links, I record what the terminal does with them. For the apps, the check list asks what a click does. | The second refutation needs it: no link anywhere means the counts are plain text, and `se check` stays. | Skip links: AB5 would have to guess. |
| S8 | Managed machines (prediction 5) and the Copilot equivalent: answered from the documentation, with links, marked "from documentation, not run". | No managed machine and no Copilot session is available. Harness-neutral is a standing rule; Story 13 is backlogged, not excluded. | Leave them out: AB5 must know whether `allowManagedHooksOnly` or `disableAllHooks` blocks the row. |
| S9 | Turn on (prediction 4): I test whether the project's settings alone turn the row on in a fresh session. That is the cloud case, where the repository carries the settings. | A cloud session reads the project's settings; the person installs nothing there. | Test only a user-level install: it does not reach a cloud box. |
| S10 | The code is throw-away and stays beside the note. Nothing goes into `se/`. | A spike's code may be thrown away (brief). | |

## Ports and message types

None in SE. The spike informs AB5 and DEC-U4. AB5 will read `work/state`, `install/record` and `notes/open`
(`ports.yaml`, Agent binding); the sample row stands in for them.

## Tests

A spike writes no contract tests. Each case is one run of `run.sh` with its log in `results/`, and each can fail:

- C1 `terminal-statusline`: route A shows the row in the terminal UI; the screen text has the counter.
- C2 `terminal-refresh`: after the writer changes the file, the next screen read shows the new counter.
- C3 `no-tokens`: ten refreshes add zero tokens and zero model turns to the transcript.
- C4 `mod-loads`: route B loads in the terminal UI with no error, and the row text appears.
- C5 `project-turns-on`: a fresh session with only the project's settings shows the row.
- C6 `links-terminal`: the row's link parts reach the terminal as links (OSC 8), or the case fails.
- C7 `stream-json`: the stream channel of the apps carries the row or a status event; else failed.
- C8 to C10 (from the person's check list, else "not seen"): desktop app, VS Code, Claude app with a cloud session.
- C11 `managed`: from documentation, with the settings named.

The suite of `se/` stays green and unchanged.
