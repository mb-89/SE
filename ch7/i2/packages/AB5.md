---
id: AB5
title: Status bar
group: AB5
serves: [IF4.a]
in: [SP6, WQ1.1]
where: [se/internal/agent/statusbar/]
estimate_min: 150
---
# AB5 Status bar

Outcome: In every session you see where the work stands and what waits for you, in one row, without asking an agent
and without model tokens.

Bottom line: The row works in the terminal, with hover and click, tested here. Hover text exists in the mod API, but
not on a link: it is a hidden part of a band row that the pointer shows. Try it on your other surfaces first.

For the person:

- **Answer to your question about hovers.** Yes, with a limit. A band row above the prompt can show more rows while
  the pointer is on it. A link itself has no tooltip text on any surface, and OSC 8 has no title.
- **Try it (about two minutes per surface).** Desktop app, Code tab: open a local clone on branch
  `claude/happy-tesla-va0d5i-night-ab5`, ask Claude to run `sh ch5/i2/spikes/status-bar/try-real.sh`, type `/reload-plugins`.
- VS Code: same clone and branch, run `sh ch5/i2/spikes/status-bar/try-real.sh` in its terminal, start a Claude Code
  chat, type `/reload-plugins`.
- Claude app, cloud session: start a cloud session on `mb-89/SE` with that branch, ask it to run the script, type
  `/reload-plugins`, then look on the phone and on the web.
- On each surface, tell me: do you see the band row and the row under the prompt, does the pointer show the extra
  rows, does `[+]` open them, does "open" open the branch page. On the desktop app, does the green "SE i" badge show a tooltip?
  `sh ch5/i2/spikes/status-bar/try-real.sh cases` shows all seven word cases; `... off` removes everything.
- **Choice to bless.** The band row (words, hover, `[+]`, one https link) is the main drawing. The row under the
  prompt stays as a short copy. Rejected: links to `/se:` commands, which no surface can open.
- **Risk.** The terminal shows "⚠ se:" before the row under the prompt; SE cannot remove it there. Tell me if it
  bothers you: then the terminal uses its own status line site, which has no prefix (tested here).

## Hovers and tooltips: the evidence

Source: the mod API of Claude Code 2.1.346 (the plugin-authoring skill's type file, about 32,000 lines), and a run of
the terminal in a pseudo-terminal here.

| Way | Hover text? | Terminal | Desktop app | VS Code | Claude app (phone, web) |
|---|---|---|---|---|---|
| `$.ui.status(text)`, the row under the prompt | No. Plain text only, no link. | Row with "⚠ se-try:" before it | Documented, not seen | Documented, not seen | Arrives as `ui_status` on the stream (SP6) |
| `Link` (`href`, `label`) | No. It has no title field. | OSC 8 link, any scheme | `https:` only | `https:` only | `https:` only |
| OSC 8 | No. Its parameters are `key=value`; only `id` is defined. Claude Code sends `id` only (SP6 C6). | Some terminals show the address on hover, not a text | - | - | - |
| Band row: a keyed `Box` with `hover: { display: 'flex' }` on hidden rows | Yes: the pointer shows hidden rows. No hook runs. | Held here: mouse modes 1000, 1002, 1003 and 1006 are on; the rows showed on hover | API says yes; not seen | API says yes; not seen | No pointer on a phone: no hover |
| `Button` in the band, for example `[+]` | No, but a click or a tap opens the rows | Held here: click opens and closes | Expected | Expected | A tap; expected |
| `Svg` with `isInteractive` and `<title>` | Yes: a native tooltip | No `Svg` on the terminal | Yes, in a sandboxed frame | No: VS Code draws it as an image | Web view on the phone: not stated |
| Terminal status line site (`StatusLine`, terminal only) | No hover found in its doc | Held here: row with no prefix and an OSC 8 link | - | - | - |

So the best way is the band row: hover on desktop, VS Code and terminal; `[+]` for the phone and for keeping the rows
open. A native tooltip exists only on the desktop app, through an `Svg` badge. That is too narrow for the main path,
but the try kit shows it, so you can judge it.

## Links: which kind works where

| Kind | Terminal | Desktop app, VS Code, Claude app | What AB5 does |
|---|---|---|---|
| `https://…` | Opens | Opens | One link, "open", to the cockpit's https address when one exists. In the try kit it opens the branch page. |
| `http://localhost:…` (the local cockpit today) | Opens (OSC 8) | Plain text | Not used. A remote surface draws it as plain text. |
| `/se:<command>` | Never a link | Never a link | Not a link. The counts are plain text. `se status` stays the shell's way to see details. |
| A `Button` that runs code in the mod | Click | Click or tap | Used for `[+]` only. A Button that runs an SE command is AB6's work. |

## Try kit

Files, all in `ch5/i2/spikes/status-bar/` (throw-away, no code in `se/`):

- `try-real.sh`: copies the try mod into `.claude/skills/se-try/`, builds `words/main.go` inside an export of the
  VC2.2 code, and starts it. It adds `/.se/` and the mod to `.git/info/exclude`, so nothing shows in Git.
- `words/main.go`: calls `vc.Resume` on the checkout every 15 s and writes `.se/status.json`. With `cases`, it gives the
  seven sample cases through the real `Report.Short()` and `Report.Lines()`, one each 5 s.
- `plugin/se-try/`: the try mod. It draws the words four ways: A `$.ui.status`; B the band row with hover, `[+]` and
  the "open" link; C an `Svg` badge with a tooltip (not on the terminal); D the terminal status line site.
- `tui-try.py`: the terminal test below. It needs `pyte` (`pip install pyte`).

What the script needs: git, Go 1.24, and network once to fetch branch `claude/happy-tesla-va0d5i-night-vc2-2`. When
VC2.2 is merged, the script takes the code from the checkout itself.

What I saw in the terminal (Claude Code 2.1.346, pseudo-terminal of 160 by 40 cells):

- `try-real.sh` wrote real words: `SE · no checkpoint yet; 9 files changed · Q ? N ? S ? · W ? E ? C ?`. The branch has
  no checkpoint commit yet, and the nine files are the try kit itself.
- `cases` gave the seven words of VC2.2's table, in order, from "3.2 done, next 3.3" to "3.2 done, next 3.3; remote
  not checked".
- The band row showed above the prompt: `SE no checkpoint yet; 9 files changed · real · #5 [+] open https://…`. The
  terminal prints the address after the label.
- Pointer on the band row: the hidden rows showed (`(hover)`, `no checkpoint yet`, the changed files). Pointer away:
  they went.
- Click on `[+]`: the rows stayed open with the pointer away, and the button read `[-]`. A second click closed them.
- Under the prompt: `⚠ se-try: SE · …  #5` (A) and, one row lower, the same row with no prefix (D).
- Five OSC 8 links with `https:` were in the terminal output.

## What the package does

It shows SE's status row in every session. The row has the version, the step words, the queue, open notes,
specification issues and the finding counts (DEC-U4, DEC-U17). The band row shows the same and more on hover or
`[+]`. Where the row cannot show, the session start gives a short start report instead.

The Go part renders the row from `work/state` and writes it to one file that the mod reads. The mod is TypeScript
data that SE ships; it only draws the file. VC2.2's words come through the `step` field of `work/state`.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| S1 | The main drawing is a band row above the prompt (`AbovePrompt`). It holds the row, hidden detail rows for the pointer, a `[+]` button and one `https:` link. | It is the only way with hover text on desktop, VS Code and terminal, and a tap on the phone. Held in the terminal. | Hover on links: no surface has it. The `Svg` tooltip: desktop app only. |
| S2 | The row under the prompt stays, as `$.ui.status`, with the same words. The mod is named `se`, so the terminal prefix reads "⚠ se:" and the text starts with the version, not "SE". | DEC-U4 asks for a row under the prompt. It reaches the stream channel of the apps (SP6 C7). | Only the band: the row under the prompt is what DEC-U4 names. The terminal status line site (D) as the row: terminal only, and it takes the person's own status line. It is the fallback if the prefix is not accepted. |
| S3 | One renderer: `statusbar.Render(state, version, link) Bar`, pure. `Bar` has `Row`, `Lines` (the detail rows), `Link`. Row: `SE <version> · <step> · Q 3 · N 2 · S 4 · I 2 W 1 E 0 C 0`; a count not provided is `?`. | DEC-U17: the bar only renders `work/state`. One function, tested in memory. | A second format for the band: two texts drift apart. |
| S4 | The step words are `work/state`'s `step` field, shown as they are. AB5 does not call `vc.Resume`. The work element fills `step` with `Report.Short()` (VC2.2 R7). | DEC-U17: one producer of the summary. VC2.2 put the words there. | AB5 calls `vc.Resume` itself: a second producer of the step, and a fetch from the agent binding. |
| S5 | The detail rows give the step words and the meaning of each count ("Q 3: items wait for you"). They also list the out-of-date steps and the foreign project. | The hover needs content that the row has no room for. All of it is in `work/state` today. | VC2.2's long form (`Report.Lines()`) in the hover: `work/state` has no field for it; a contract change (see Open). |
| S6 | The feed is one file, `.se/status.json` (`row`, `lines`, `link`, `v`). AB5 writes it on every change of `work/state` (`Watch`). The mod reads it each second, as SP6's probe did. | A mod has no hub client. A file costs no tokens and no process (SP6 C3). `.se/` is SE's own folder; SE ignores it in Git. | The mod runs `se status` each second: one process per second. The mod reads the hub: no NATS client in a mod. |
| S7 | The link is the cockpit's address only when it starts with `https://`; else no link. | A remote surface draws any other address as plain text (SP6). | `localhost` links: they work in the terminal only. |
| S8 | The mod source lives in `se/internal/agent/statusbar/mod/` and is embedded with `go:embed`. `statusbar.Mod()` gives its files. Whoever sets up a project (RG1 / `se init`) writes them to `.claude/skills/se/`. | SP6 finding 2: a cloud session gets the mod only with the clone. Go only in `se/`: the TypeScript is data. | AB5 writes the mod at session start: too late, it needs `/reload-plugins` (SP6 finding 5). |
| S9 | Start report: at session start, AB1.2's hook client asks AB5. The mod can be missing from the project, or the harness older than 2.1.287. Then the answer is a `systemMessage` with the row and the detail rows. | The card's "else a start report". `systemMessage` goes to the person, not to the model. | A heartbeat file from the mod: it races with the session start. A report at every start: DEC-U4 says the bar replaces it. |
| S10 | `disableAllHooks` and `allowManagedHooksOnly` stop the mod and the hook client (SP6 C11). Then nothing shows; `se status` in the shell stays. AB5 adds no workaround. | Managed settings are the organization's choice. | A third route around them. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Status in | AB5's writer (agent instance) | Hub port `status: in state`, name `work/state`, `Read` and `Watch` | - | `#State{kind: "status", values: {Q, N, S, I, W, E, C: int or "?", project?, iteration?, step?, foreign?, out_of_date?}}`, with `Provided` and `Unknown` |
| Version in | AB5's writer | Hub port `release: in state`, name `install/record` | - | the install record; AB5 reads its version text |
| Feed out | AB5's writer | File `.se/status.json` in the project (the harness's input) | - | JSON `{v: 1, row: string, lines: [string], link: string}` |
| Drawing | Claude Code, the mod `se` | `$.fs.read('.se/status.json')` each second; `$.ui.status(row)`; `ui.render` `AbovePrompt` | the file | the row under the prompt; the band row with hover rows, `[+]` and the link |
| Start report | AB1.2's hook client at SessionStart | Go: `statusbar.StartReport(bar Bar, modPresent bool, harnessVersion string) (string, bool)` | the bar, whether `.claude/skills/se/` exists, the harness version | the text for `systemMessage`, and whether to show it |
| Mod files | RG1 / `se init` | Go: `statusbar.Mod() fs.FS` | - | the mod's files: `.claude-plugin/plugin.json`, `hooks/hooks.json`, `hooks/register.tsx`, `types/index.d.ts` |
| Render | any module | Go: `statusbar.Render(v sio.Value, version, link string) Bar` | the `work/state` value | `Bar{Row string, Lines []string, Link string}` |

No NATS subject of its own, no MCP tool, no HTTP route, no command.

## Ports and message types

Hub ports of the `agent` instance: `status: in state` (`work/state`) and `release: in state` (`install/record`). No
other port is called. The contract rows of `work/state` for the agent reader (3 tests) are AB5's. The ports `events`,
`settings`, `manifests`, `step`, `findings` are not called by AB5: skipped.

## Tests

`se/internal/agent/statusbar/statusbar_test.go`, in memory, fake hub and fake files:

- T1 `TestRowFromExample`: the contract example "se status" gives `SE · 3.2 · Q 3 · N 2 · S 4 · I 2 W 1 E 0 C 0`.
- T2 `TestDefaultNotProvided` (contract): no writer; the row has `?` for every count and does not fail.
- T3 `TestNewerMajorRefused` (contract): the example with `v: 2`; a refusal with Q5; the row says SE is older than
  the status.
- T4 `TestStepWordsVerbatim`: `step` "3.2 done, next 3.3; after it: 2 files" is in the row and in the first detail row,
  unchanged.
- T5 `TestForeignProject`: `foreign` set; the row reads `SE <version> · foreign: <name>` and has no counts.
- T6 `TestOutOfDateSteps`: two out-of-date steps; the row adds "2 out of date"; a detail row lists them.
- T7 `TestDetailRows`: each count has its meaning in the detail rows.
- T8 `TestLinkHTTPSOnly`: `https://…` is kept; `http://localhost:7300` and `/se:status` give no link.
- T9 `TestWriterFollowsState`: two writes of `work/state` give two writes of `.se/status.json`, in order. No clock.
- T10 `TestStartReportWhenModMissing`: no mod in the project gives the report; with the mod, none.
- T11 `TestStartReportOldHarness`: harness 2.1.200 gives the report; 2.1.346 does not.
- T12 `TestModEmbedded`: `Mod()` has the four files; `plugin.json` names `se`; `hooks.json` names `./register.tsx`.

Door suite (`SE_REAL=1`), with a signed-in Claude Code:

- T13 `claude plugin validate` and `claude plugin test` pass on the embedded mod (a `register.test.tsx` checks the band
  tree: hidden rows with `hover`, `[+]` toggles, the link only with `https:`).
- T14 the terminal in a pseudo-terminal, as `tui-try.py`: the row shows, the pointer shows the detail rows, `[+]` keeps them.

## Open

- **Contract finding.** The example "se status" of `work/state` has `step: "3.2"`. With VC2.2, `step` holds words such
  as "3.2 done, next 3.3". `#Text` allows both, but the example no longer shows what readers get. For the
  chapter 6 owner.
- **Contract finding.** VC2.2's long form (`Report.Lines()`) would make good hover rows. `work/state` has no field for
  it. A `detail` list field is a contract change; it is not in AB5.
- **WQ1.1 not merged.** The card lists WQ1.1 under `in`, but `se/internal/work/` is not in the base. AB5 builds on
  the contract and its fixtures only, so it does not wait. WQ1.1 must fill `step` from `vc.Resume` (S4).
- **io finding.** `ports.yaml` gives the `agent` instance the io `harness` only. S6 writes `.se/status.json`, the
  mod's input. I count it as harness io; the chapter 6 owner may want `project-files` named.
- **Surfaces not seen.** Desktop app, VS Code and the Claude app need the person's look (the try steps above). S1 and
  S2 change if the band does not show on a surface.
