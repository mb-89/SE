#!/usr/bin/env python3
"""6.2 element designs for SE itself, as data. Run to write ch6/designs.json.
depth: full (a decision that is expensive to change after the build) or thin.
Every design: offers, uses (contract ids from ch6/contracts.json), owns (paths; no two owners),
constraints, not_done, covers (each allocated requirement: how, or 'gap: ...').
Full designs add: principle, behaviour, alternatives, evidence (a cheap iteration in ch6/evidence/)."""
import json
D = {}
GO = 'Go, inside the one `se` binary (the system language: one file per OS to install, starts in milliseconds at each hook call)'

D['E1 Installer'] = dict(depth='thin', why_depth='Wraps a bought part (APM) and the system package managers; no own algorithm.',
  offers=['C01', 'C21', 'C22', 'C23'], uses=['C02', 'C13'],
  owns=['apm.yml', 'apm.lock', 'install/'],
  constraints=['Medium: the APM manifest plus the RUNME script per OS (winget on Windows, apt on Linux), which also removes one component or, with `--uninstall`, all of them (Q17); `se install` and `se upgrade` in ' + GO,
               'Sources (IF2): only winget or apt, and tools installed from there (C22); no Scoop, no crates.io',
               'Sandbox (K5.21): writes the harness sandbox settings: Claude Code `sandbox` in `.claude/settings.json` (writes allowed in the working folder and the tool caches under the home folder: Go, uv, npm); on native Windows, where Claude Code has none, the hook guard alone (E6)',
               'Progress: a line at least once a minute during install, upgrade and removal (Q15)',
               'Budget (Q2): dependencies 3 min, APM install and register 1 min, reserve 1 min',
               'Bought part: APM 0.39.4 (DEC2 tripwire: manifest change or lost hook output for one harness)',
               'Sources: only the allowlist of C22 (Q7)',
               'Writes harness settings only after the person confirms (Q16)',
               'Sets or checks the subagent spawn depth (3) in both harnesses (A12)'],
  not_done=['Does not write the project state or the settings (E2)', 'Does not change the installation from a retro (E9 proposes; a release delivers)', 'Measures no machine factor (K1.12; CR-4)'],
  covers={'F1': 'C21 install line; dependencies by winget or apt, then APM, then a session start hint', 'F3': 'C21 upgrade: skip, install, upgrade after confirm', 'F17': 'C21 `RUNME --uninstall`: APM uninstall plus the OS packages SE alone installed',
          'IF1': 'C23 APM targets claude and copilot', 'F18': 'an upgrade (C21) moves the project to the new version; E2 records it in the `SE-Version:` trailer (C02)', 'IF2': 'C22: only winget or apt, and tools installed from there', 'Q17': 'C21: RUNME removes one component or all; a removal that breaks a user names both', 'Q15': 'progress lines from RUNME and `se install`', 'Q12': 'constraint: the install script and `se` run on Windows 11 and Ubuntu LTS',
          'Q16': 'confirm before writing harness settings', 'Q6': 'gap: no migration (a later release, CR-4) of project data; every stored format carries a version (C41), so a newer format is refused, not misread', 'Q7': 'C22 allowlist and lock hashes',
          'Q2': 'dependencies 3 min + APM install and register 1 min + reserve 1 min = 5 min', 'Q13': 'C23: one manifest, both harness formats', 'Q4': 'C21: one README line per OS', 'Q8': 'the installer sends nothing; no telemetry setting is written'})

D['E2 Session and state'] = dict(depth='full', why_depth='Where state lives and how a session resumes is expensive to change once projects carry it in their history.',
  offers=['C02', 'C03', 'C04', 'C13', 'C16', 'C24', 'C25', 'C26', 'C33', 'C34', 'C35', 'C41', 'C42'], uses=['C01', 'C06', 'C14', 'C15'],
  owns=['process/', 'se.toml', '.se/sessions/', 'docs/changes/'],
  constraints=['Medium: ' + GO + '; the process model is a data file in `process/`',
               'Budget: checkpoint commit 1 s (Q1); read state and the process model 5 s (Q2 next step)',
               'Every write asks C13 first; in a foreign project E2 commits nothing (R5)',
               'Budget: read one setting through all layers within the hook budget (0.2 s, Q1); show all settings 1 s'],
  not_done=['Does not choose guidance (E3)', 'Does not run steps (E4)', 'Does not land on the default branch (E8)'],
  principle='No state file. Each step ends with a checkpoint commit carrying `SE-Step:` and `SE-Version:` trailers. State = the set of steps with a trailer. The next step = the first step in the process model whose inputs are all done. A step is open when files in its owned paths changed after the last checkpoint: that is the resume point after a crash, a compaction or a clear. Before a compaction (the harness PreCompact hook) and at a clear (SessionEnd with reason `clear`) E2 writes a handover note and checkpoints it. The step graph is one file, the process model (C42); E4 reads it. Settings (story 3.1): each element declares its settings with a default; the project layer is the marker file `se.toml`; the chat layer is `.se/sessions/<session id>.toml`, ignored by Git and kept for the rest of that chat (a session is one chat). A read resolves chat over project over default and returns the scope too. Only the person changes a setting: the prompt-hook adapter applies a change only from a typed-command event (UserPromptExpansion in Claude Code; userPromptSubmitted in Copilot). `se config` offers no `set` to a tool call, and the hook guard refuses the forms it can read. SE guards against mistakes, not malice: the agent is told not to change settings; what slips past is logged, and the retro sees it. No setting is locked. A change is logged with the file\'s hash (C06); a project change is also committed with who, when and why. An uncommitted change that `se config` did not log (compared with HEAD and the log) raises a critical finding and skips that layer; a pull of a committed `se.toml` is not flagged. When the chat file is gone after a restart of the machine, E2 rebuilds it from the chat\'s own `/se-config` commands in the transcript. A release reads the project layer and the defaults only; a landing names the chat settings in force. Feed forward (story 3.2): a change request is a file in `docs/changes/`; its suspects are the items that trace to a changed item, following only what a suspect function makes and what a person gives it; requirements of a changed use case are "check only" and are not followed down.',
  behaviour=['session start -> mode, state, next step in at most 5 s (C25)', '"what next?" -> one proposal, or "done" when nothing is ready (F7)',
             'crash in a step -> resume on that step with its changed files listed', 'a repeatable step (notes) can be done again; it never blocks the order',
             'foreign project -> state from nothing, no commits, house rules first (F13)', 'push refused -> checkpoint stays local, `se state` says "not pushed"', '/se-config set in the chat -> applies at once for this chat; still set after a compaction, a resume or a machine restart; gone in a new chat', 'the agent runs `se config set` -> refused, with the command for the person', 'a chat file edited outside `se config` -> critical finding; the chat layer is skipped', 'release in a chat with overrides -> the release ignores them and runs the checks again', 'a project setting changed -> committed; listed at each session start', 'an idea for an earlier chapter -> change request kept; the current step goes on; the next-step proposal offers to feed it forward',
             'a clear -> handover written and checkpointed (F5)', '`se new <name>` -> a repository with `se.toml`, `.gitignore` (C41) and a first checkpoint (F4)',
             '`se` cannot run in a hook -> the call passes with a critical notice; landing and release refuse until SE runs (C25)', 'a stored file in a newer format -> refused with the remedy (C41)'],
  alternatives=['A state file (K2.4): faster to read, but it drifts from the history; kept as the DEC3 fallback (a derived view).',
                'Next step chosen by the agent: rejected by K2.12; the agent guesses where the model knows.',
                'Settings on E6 with a separate marker file on E2 (two files, two owners; Gate 6 steelman of CR-1): rejected; the person asked that the marker file holds the project settings, and one file needs one writer.'],
  evidence={'file': 'ch6/evidence/e2_state.py', 'result': 'Iteration 1 (first step in model order not done) proposed a step whose inputs were not done; iteration 2 uses inputs-done order and finds the open step from changed owned files. Iteration 3 (Gate 6) switched on the empty-repository case: it failed, and now no commits means no steps done. State after 300 commits: 0.014 s (budget 5 s). Learned: the process model needs repeatable steps; rework, squash and rebase are not covered yet (Gate 6 point 15). Second sketch, `ch6/evidence/e2_suspects.py`, on this book\'s own data for the 3.1 and 3.2 change: iteration 1 (every flow of a suspect function, and every requirement of a changed use case) marked 42 options and 18 contracts; iteration 2 (outputs and person inputs only; use-case neighbours as check only) marked 1 function, 3 options, 1 element, 2 contracts, 1 design, and named F35 to F37 as not reached until 4.1 had a function for them. Learned: the rule for following a store decides whether suspects are useful or noise.'},
  covers={'F1': 'C24 starts the session after the install', 'F2': 'C24 identity', 'F4': 'C02 creates the repository for a new problem', 'F5': 'checkpoint per step, handover before a compaction or a clear, push at every gate (C26)', 'F18': 'C02: the `SE-Version:` trailer on every checkpoint records the SE version in the project',
          'F6': 'C25 session start reads state and the last handover', 'F7': 'C03 next step from the process model', 'F13': 'C13 foreign mode; C14 house rules first',
          'F14': 'C13 mode tells E6 not to run monitors without the marker', 'F19': 'C24 dispatcher session answers within 1 minute while workers run',
          'Q1': 'checkpoint 1 s', 'Q2': 'state and model 5 s', 'Q3': 'C13 one owner of the mode; every writer asks it',
          'F11': 'C33 and C04: the typed command changes the chat or the project at once; the chat file is kept for the chat, rebuilt from the transcript after a restart; logged; a project change committed with who, when and why', 'F12': 'C33: only the prompt hook runs `se config set`, on the person\'s typed command; an agent call is refused (C29); other writes to the settings area refused (C29) or detected by hash', 'F35': 'C04: chat over project over default; each element declares its defaults', 'F36': 'C33 show and session start: each setting off its default, with its scope', 'Q10': 'C04: a rule is switched off by one key in the settings; no other file or rule changes', 'F37': 'C34 and C35: change request kept at once; suspects from the traces; gates with delta review or tools only; unreached chapters named'})

D['E3 Guidance'] = dict(depth='thin', why_depth='The guidance format is fixed by DEC4 and by standards (Agent Skills, AGENTS.md, MADR); E3 holds files and a small load ledger.',
  offers=['C07', 'C08', 'C14', 'C15', 'C27'], uses=['C01', 'C03', 'C04', 'C13'],
  owns=['skills/', 'rules/', 'AGENTS.md', 'docs/decisions/', '.se/corrections.toml', '.se/load-ledger'],
  constraints=['Medium: Markdown with frontmatter (why, source); `se explain`, `se decide`, `se correct` in ' + GO,
               'Budget: load the step guidance 5 s (Q1, Q2)', 'Format: Agent Skills, AGENTS.md, MADR 4.0; no harness-specific text in a note (Q13 fitness test)',
               'Load ledger from the Claude Code InstructionsLoaded hook and the VS Code Diagnostics view; where neither exists, from C15 (what the step asked for)',
               'Guidance binding: each note and decision (C07) carries the tags of its steps; C15 gives a step its notes and decisions; a note is sent once per ledger, and the ledger resets at a compaction and a clear; each template states its size in lines',
               'AGENTS.md holds the line "Run `se state` first in each session" (C14, C25)'],
  not_done=['Does not enforce a rule (E6 does; E3 proposes the check for a correction)', 'Does not decide the next step (E2)'],
  covers={'F8': 'C15 only the step\'s guidance and tools; questions instead of assumptions (C27)', 'F9': 'C27 `se explain` from the load ledger',
          'F13': 'C14 house rules over own guidance in a foreign project', 'Q1': 'on-demand skills', 'Q2': '5 s load', 'Q13': 'standard formats only'})

D['E4 Registry and CLI'] = dict(depth='full', why_depth='The registry schema is what every component declares; changing it later touches every component.',
  offers=['C28', 'C43'], uses=['C01', 'C02', 'C03', 'C06', 'C07', 'C15', 'C16', 'C17', 'C18', 'C19', 'C20', 'C42'],
  owns=['registry/', 'cli/', 'justfile', 'templates/'],
  constraints=['Medium: ' + GO + '; the registry is one manifest per component', 'Generated, never hand-written: the CLI, the task targets, one skill per tool group, the `se mcp` tool list',
               'Progress at least once a minute from each long operation (Q15)', 'Each command logs one line through C06 (Q14)', 'Each tool states its purpose and the manual steps it replaces (C5)'],
  not_done=['Does not do a step\'s work itself (the agent or a worker does; E5)', 'Does not check or test (E6, E7)'],
  principle='Steps come from the process model (C42); the registry adds the tools. A component declares name, kind (step or tool), group, help, inputs, outputs and needs. One generator writes the CLI, the task targets (steps as build targets), the skill index and the MCP tools from it. A step target reruns only when the hash of its input names and contents changed; a scaffold writes the frame of its outputs before the agent fills it.',
  behaviour=['`se --list` -> every step and tool, one line each', '`se 6.1` with unchanged inputs -> "up to date"', 'a tool corrects input without doubt -> goes on and reports the correction (F33)',
             'remove a component -> regenerate; the other commands are unchanged (Q17)', 'a project component (an accepted tool proposal, F24) -> read next to the installed ones', 'unknown command -> the closest names'],
  alternatives=['Hand-written CLI and skills: rejected (K4.12); they drift from the components.', 'MCP-only tools (K4.4): dropped at 5.3; MCP schemas may load into every session. MCP stays one way in.'],
  evidence={'file': 'ch6/evidence/e4_registry.py', 'result': 'One registry generated the CLI, task targets, skill index and MCP list; a step reran only on changed inputs. Iteration 1 missed a renamed input; iteration 2 hashes the input names too. Removing a component left the other CLI lines unchanged.'},
  covers={'C2': 'the step runner lets the integrator do a step or hand it to E5', 'C5': 'each tool declares purpose and replaced manual steps', 'F33': 'tools correct input without doubt and report it',
          'F34': 'every step and tool runs from the command line, without an agent', 'F8': 'C15 the step\'s tools only', 'IF3': 'scaffolds write Obsidian Markdown with standard links',
          'Q1': 'frequent work as tools', 'Q15': 'progress lines', 'Q17': 'generated from the registry', 'Q5': 'C43: one form of cause and remedy for every element', 'Q14': 'C06 one line per command'})

D['E5 Delegation'] = dict(depth='thin', why_depth='Wraps the harness subagent feature; the work order is a short template.',
  offers=['C20'], uses=['C02', 'C04'],
  owns=['agents/'],
  constraints=['Medium: agent definition files (Markdown) written to both harnesses by APM', 'Spawn depth 3 needed; refused before the start when lower (A12)',
               'At most one integrator and under it at most `work.max_workers` workers at a time (C3; default 1, read through C04)', 'The worker reports progress at least once a minute where the harness allows it (Q15, R14)',
               'Agent files: SE agent, integrator, worker, reviewer, the release agent `se-release` (C32) and the prose reviewer `se-prose-review` (F32)',
               'Escalation: one fix of its own per worker, then one level up per failure (C20); no harness feature that hides a pass or a refusal from the log'],
  not_done=['Does not choose the work (E4 writes the order)', 'Does not commit (E2)'],
  covers={'C1': 'three tiers: SE agent, integrator, worker agent files', 'C2': 'the integrator does the step or starts a worker', 'C3': 'the worker cap from C04, checked before a spawn; default 1; each worker in its own git worktree',
          'C4': 'a fresh worker for work in another part of the project', 'Q15': 'progress where the harness allows it'})

D['E6 Checks'] = dict(depth='full', why_depth='The write guard decides what an agent may do; a weak guard found after the build is the biggest risk (R8, Gate 5 point 1).',
  offers=['C05', 'C17', 'C29', 'C30'], uses=['C01', 'C02', 'C04', 'C06', 'C08', 'C13'],
  owns=['checks/', 'hooks/', 'styles/', '.se/findings.json'],
  constraints=['Medium: ' + GO + '; one hook adapter per harness dialect', 'Budget: hook per tool call 0.2 s, Vale on a changed file 1 s, trace check 2 s (Q1); checks on a change 1 min (Q2 land)',
               'Bought parts: Vale 3.x, contextgit (DEC6 tripwire: it cannot report what traces to nothing), the harness OS sandboxes', 'Severity per rule: info, warning, error; critical only for SE\'s own failures (F10). Each rule declares its default level; the level in force comes from C04 (story 3.1)'],
  not_done=['Does not land or refuse a landing itself (E8 asks it)', 'Does not keep corrections (E3); it turns them into checks'],
  principle='Two lines of defence. First, the harness OS sandbox (K5.21) refuses writes outside the working folder wherever it exists; E1 writes its settings. Second, the hook path guard: it parses each shell command into simple commands, tracks `cd`, resolves variables set in the same line and known environment variables, and reads a command only when it knows the program: read-only programs, writing programs with their target forms (redirects of every kind, last argument or -t, -C, -d, -o, of=, sed -i, find -delete, git -C), and git subcommands. Targets are resolved through symbolic links; the repository root and /dev/null, stdout, stderr count as inside. A target outside the repository is refused, and so is a write to the settings area (`se.toml`, `.se/sessions/`) by anything but `se config`, through the shell or the Write and Edit tools. A `se config set` from an agent\'s tool call is refused: only the prompt hook runs it, on the person\'s typed command. A link to outside, `git push --no-verify` and `git -c core.hooksPath` are refused (A8). Any other program, an unknown variable or a shell it does not parse (PowerShell) is unguarded: allowed and logged in an SE project, refused in a foreign one. In a foreign project every write is refused. Findings go to one file with a baseline that may only shrink.',
  behaviour=['write outside the repository -> refuse, with the path and the remedy', 'foreign project -> refuse every write', 'a command it cannot read (interpreter, unknown program, PowerShell) -> allow, log "unguarded" (the sandbox is the guard); refuse in a foreign project', '`git push --no-verify` -> refuse, remedy `se land` (A8)', 'a write to `se.toml` or `.se/sessions/` outside `se config` -> refuse', '`se config set` from a tool call -> refuse, with the chat command for the person',
             'a prose file changed -> Vale and the word rules in the background; each break at its rule\'s severity, warning for now (F32)', 'an error or critical finding open -> landing refused (C18); warnings are read only at release',
             'a direct test command (`go test`, `pytest`) -> warn or refuse as `step.test.manual` sets, naming `se test` (F28, F29)', '`rule.all.on = false` -> every check silent; logged once (F11)', 'each refusal -> logged with its rule (the retro counts false refusals)', 'a rule set off or lower in C04 -> the check stays silent or reports at that level'],
  alternatives=['Hook only (no sandbox): rejected at Gate 5; it cannot see inside interpreters, as the evidence shows.', 'Sandbox only: native Windows has none for Claude Code; the hook stays there.',
                'Ask on every opaque command: rejected; it would ask on every `python x.py`.'],
  evidence={'file': 'ch6/evidence/e6_guard.py', 'result': 'Iteration 1: 13 of 15 commands as expected (missed `ls;` and `$X/f`). Iteration 2: 17 of 17 on the designer\'s set, but it failed open on 11 of the Gate 6 reviewer\'s probes (`cd /etc && ...`, `-C`, `-t`, `of=`, `>|`, symlinks, `--no-verify`) and refused the repository root. Iteration 3: an unknown program is unguarded, `cd` tracked, links resolved; 17 of 17 on each set (the reviewer\'s set was seen before iteration 3, so it is a regression set, not a blind test). 0.04 s per call with Python process start, printed by the sketch (budget 0.2 s). Learned: the hook cannot guard interpreters or PowerShell; the sandbox must, and a blind command set belongs in chapter 7. Iteration 4 (CR-1): the settings area guarded; 12 of 12 on the designer\'s settings cases and 4 of 4 tool calls; an interpreter write to `se.toml` stays unguarded, so E2 checks the hash. Iteration 5 (CR-2): every `se config set` from a tool call is refused (12 of 12 settings cases again); the person\'s typed `/se-config` reaches `se config` through the prompt hook (4 of 4 prompt cases). Whether both harnesses give the hook the typed slash command is A13, a chapter 7 test. Iteration 6 (package review): flags before `config`, `reset`, and the prefixes env, timeout, nohup are refused (7 of 7 on the reviewer\'s probes, seen); `bash -c`, interpreters and a nested harness stay unguarded, and are logged (SE guards against mistakes, not malice); the prompt hook parses its arguments and never runs them as shell (5 of 5).'},
  covers={'F10': 'monitors in the background (hooks, Vale) without agent turns', 'F14': 'C13: no monitors without the marker',
          'F28': 'C29: the map of replaced commands; `step.<id>.manual` sets allow with a warning or refuse (C04)', 'F31': 'C30 trace through contextgit', 'F32': 'tool part: Vale and the word rules in the background; judgment part: one prose review agent (E5 `se-prose-review`) reads all prose together at the end of the implementation step; each rule has a severity, warning for now', 'F8': 'a gap between a step\'s output and its template is a finding (C05)',
          'Q14': 'each finding logged through C06', 'Q1': 'hook 0.2 s per call, Vale 1 s per changed file, trace check 2 s (constraints)', 'Q2': 'checks 1 min at landing', 'Q10': 'one rule removed through its setting (C04) changes no other rule or tool', 'Q3': 'foreign mode refuses every write', 'Q5': 'each finding names its remedy', 'Q16': 'sandbox first, hook guard second'})

D['E7 Test selection'] = dict(depth='thin', why_depth='Selection is bought per language (testmon, Go, Jest); E7 is an adapter per language behind C19.',
  offers=['C10', 'C19'], uses=['C04', 'C05', 'C02'],
  owns=['testsel/', '.se/results/'],
  constraints=['Medium: ' + GO + '; one adapter per language', 'Budget: selected tests 2 min at landing (Q2); SE\'s own suite: 11 s per element, 10 s reserve (Q11)',
               'Tests need no person, no model, no wall clock (C6): every test but an I/O module\'s own suite uses the fakes of E10 (C9)', 'Background runs (F30): when `tests.background` is on, a PostToolUse hook on a changed file starts `se test --changed` in the background; one run at a time; a new change stops the old run; results go to `.se/results/` (C10)'],
  not_done=['Does not decide whether a change lands (E8)', 'Does not write findings directly (reports through C05)'],
  behaviour=['a language with no selector -> none of its tests run at landing; a warning names it; the release suite runs them (C19, R4)'],
  covers={'C6': 'tests without a person, a model or the wall clock', 'F27': 'error finding for an affected test without a pass, and for a flaky test, through C05', 'F29': 'C19 runs only affected tests and keeps results per input hash',
          'F30': 'background runs from the PostToolUse hook when `tests.background` is on (C04)', 'Q1': 'only affected tests', 'Q2': 'the selected tests of a change in at most 2 min of the 5 min landing', 'Q11': '11 s per element, 10 elements, 10 s reserve',
          'C9': 'runs each contract suite against the fake on every change, and against the real module only when the module or its contract changed (F29 then keeps the users closed)',
          'F39': 'contract-suite check: a contract use or error without a case, and a fake whose suite has not passed against the real module since the module or its contract changed -> error finding (C05)'})

D['E8 Land and release'] = dict(depth='full', why_depth='What may land on the default branch is the gate of all work; a wrong order of checks lands a broken main.',
  offers=['C18', 'C32'], uses=['C02', 'C04', 'C05', 'C09', 'C10', 'C17', 'C19'],
  owns=['land/', 'lefthook.yml', 'cliff.toml', '.se/releases/'],
  constraints=['Medium: ' + GO + '; lefthook pre-push, git-cliff for the version bump and the changelog (K7.5; cocogitto needs crates.io, IF2)', 'Budget: merge, gate and push 1 min of the 5 min landing (Q2)', 'Every gate check runs locally, no hosted CI (C7)'],
  not_done=['Does not run checks or tests itself (asks E6 and E7)', 'Does not start retros (E9 counts landings)'],
  principle='Not rocket science, run locally: merge the default branch into a temporary tree first, then check that merged tree (E6, changed files against main), run its affected tests (E7), refuse on any open error or critical finding (warnings are not read), and only then fast-forward main to exactly that tree and push. A refusal leaves main untouched. The release runs in its own new chat with the release agent (E5 `se-release`), so it reads the project settings and the defaults only (never a chat setting), asks E6 to run the checks again on the release tree with those settings, checks the release suite, lists the landings made under chat settings, lists every project setting off its default and the open high risks, asks the person, and tags. A landing names the chat settings in force in its merge commit.',
  behaviour=['clean -> landed', 'own error finding -> refused (F26)', 'merge breaks a test -> refused (the merged tree is tested)', 'merge adds an error finding -> refused', 'open warnings only -> landed (warnings are read at release)', 'conflict -> refused before any check runs',
             'foreign project -> refused', 'release with an open warning or worse -> no tag (F16)', 'a rule switched off in a chat and a violation landed -> the release runs the checks again with project settings, finds it, and gives no tag', 'landing under a chat setting -> the merge commit names it; the release report lists it'],
  alternatives=['Check the work branch, then merge (iteration 1): lands a broken main when the merge breaks something.', 'Hosted merge queue (bors style): rejected by C7.'],
  evidence={'file': 'ch6/evidence/e8_land.py', 'result': 'Seven scenarios with fake E6 and E7. Iteration 1 (check, then merge) landed a broken main twice and found conflicts late; iteration 2 (merge, then check the merged tree) refused all four bad cases. Budget: 1 + 2 + 1 = 4 of 5 min.'},
  covers={'C7': 'all gate checks run locally before the push', 'F15': 'C32 release suite in the background', 'F16': 'C32 tag only after the confirm with no open warning', 'F26': 'C18 refuse while an error finding is open',
          'Q9': 'C32 the release reads project settings and defaults only, runs the checks again with them, and its record lists every project setting off its default (C04)', 'Q2': 'merge, gate and push in at most 1 min of the 5 min landing'})

D['E9 Learning'] = dict(depth='full', why_depth='The sequence miner is an algorithm whose normalization decides whether proposals are useful or noise.',
  offers=['C06', 'C09', 'C11', 'C31'], uses=['C01', 'C02', 'C04', 'C05', 'C18'],
  owns=['learn/', '.se/op.log', '.se/step.log', '.se/bench/', 'docs/raid.md', 'docs/retros/'],
  constraints=['Medium: ' + GO + ' for the log and the miner; retro and overhaul reports in Markdown', 'Usage data stays in local files (Q8): ccusage, the Copilot OpenTelemetry file export',
               'Timestamps ISO 8601 UTC from the system clock (Q14)', 'An accepted proposal is built as a component in the project (E4 reads project components); SE sends nothing to its own repository (Q8)',
               'Benchmarks (Gate 5 answers): `se bench` measures the overhead per use without an agent on each change; `se bench --agent` runs the reference task with and without SE at gates and releases (Q1 ratio)'],
  not_done=['Does not switch anything off (the person does, through E6)', 'Does not change the installation (E1)'],
  principle='From each finished agent log: steps, times, commands, tokens. The miner normalizes each tool call to its verb (the tool, the command and its first argument, paths masked) and counts repeated sequences of 3 to 5 calls; a sequence seen at least 3 times is a tool proposal. A retro runs after every 20th landing, an overhaul after every third retro; each proposes removals as well as additions.',
  behaviour=['agent finishes -> step costs in step.log (F21)', 'every `learn.retro_every`-th landing (default 20) -> retro report (F22): leftover worktrees and branches removed, RAID conditions with code run, debts with their repayment, refusals counted and sampled, "Anything else?" last', 'repeated sequence -> tool proposal with its count (F23)', 'accepted -> built as a project component through the normal steps; used from then on (F24)',
             'third retro -> overhaul list of what to switch off (F25)', 'no transcripts -> a message that names the missing setting'],
  alternatives=['Raw tool names (iteration 1): only noise such as Bash -> db_write -> Bash.', 'Rule ablation trials (K8.10): the DEC9 fallback when retros propose nothing.'],
  evidence={'file': 'ch6/evidence/e9_miner.py', 'result': 'Run on a real session transcript; the input is kept as `e9_calls.json` (142 tool calls; tool names and the first words of each shell command, paths masked). Iteration 1 (tool names) found only generic sequences such as Bash -> db_write -> Bash. Iteration 2 (verb level) found the board routine with shell assignments as noise. Iteration 3 drops the assignments and finds `db_list -> db_list -> Bash:cp` 5 times (read two board snapshots, copy them out): a real tool proposal. Learned: normalization decides the result; the kept input makes it reproducible.'},
  covers={'C5': 'the miner and the log are deterministic', 'F21': 'step costs from each agent log', 'F22': 'retro after every `learn.retro_every`-th landing, with the parts of C31', 'F23': 'tool proposal from repeated sequences',
          'F24': 'accepted proposal built as a project component and used from then on', 'F25': 'overhaul after every third retro', 'Q10': 'retros propose removals', 'Q8': 'local files only; nothing is sent to SE\'s repository', 'Q1': '`se bench` and `se bench --agent` own the two benchmarks', 'Q14': 'one operation log, UTC timestamps'})

D['E10 Outside'] = dict(depth='full', why_depth='Every element reaches the world through it, and every test depends on its fakes; changing the borders after the build touches all code and all tests (CR-3).',
  offers=['C36', 'C37', 'C38', 'C39', 'C40'], uses=[],
  owns=[],
  constraints=['Medium: ' + GO + '; one Go package per I/O module, the real module and its fake side by side',
               'One I/O module per outside thing: files, git, programs (one adapter per program), harness (one adapter per dialect), clock. SE calls no model itself; the harness does',
               'Budget: the real suites of all I/O modules within its 11 s of the suite (Q11); a real suite runs only when its module or contract changed'],
  not_done=['Decides nothing: it carries out what an element asks and reports what the world answered', 'Does not own the project paths: each write names the element that owns the path (C02)'],
  principle='Only E10 reaches the outside world (C8). `se` main builds the real I/O modules and hands each element the ones it uses; a test hands in the fakes instead, and calls the same main function in memory, so it meets the code at the outermost door (the command line) without a spawned binary or a disk. Each I/O module is a Go interface (its contract), the real module, a fake that behaves (files: a map; git: commits, refs, trailers and a bare remote in memory; programs: a table that fails on an untaught command; harness: the recorded events of wave 0; clock: moves only when the test moves it), a block list, and one contract suite. The suite runs against the fake on every change, and against the real module when the module or its contract changed; the expensive real call is tested once, in one place (C9, F39). A write to a remote is tested against a local bare repository. A fake is never a scripted mock: a mock checks which calls were made, and a refactor turns it red with no behaviour broken. E6 reads the block lists from the contracts and reports a use outside the module (F38), in SE\'s own code as in every project\'s.',
  behaviour=['`se` main with the fakes -> the same answers as with the real modules, for every case of every contract suite',
             'a write to a path the caller does not own -> refused by the files module, with the owner (C02)',
             'a program nobody taught the fake -> "not taught: <command>"; a test cannot pass by accident',
             'an I/O module changed -> its suite runs against the real module before the landing; until it passes, F39 reports the fake',
             'a push -> tested against a local bare repository; the fake remote can be told to refuse', 'a worktree or branch removed -> gone from the fake and the real repository (C37)',
             'the clock fake -> time moves only when the test moves it; no test sleeps',
             'an `os/exec` import outside E10 -> error finding from E6 with the module that owns it (F38)'],
  alternatives=['Each element reaches the outside itself, with its own fakes: rejected; the fakes multiply, no block list can name one owner, and test selection follows the import graph (old SE: a one-file change selected 84 of 124 test files; a 91-minute battery).',
                'Scripted mocks per test: rejected; they test the calls, not the behaviour (quack v5 testing rationale, section 4).',
                'Recorded answers in place of behaving fakes (kern hot tests): kept only for programs with large output (APM, test tools); a recording older than its module\'s last change is stale.',
                'Tests at the inner seams of each element: rejected; a test meets the code at `se` main, so a refactor behind it stays green (quack v5, section 11).',
                'A spawned `se` binary per test: rejected; in v5, 8 spawning tests cost 862 ms and 33 in memory 43 ms.'],
  evidence={'file': 'ch6/evidence/e10_doors/RESULT.md', 'result': 'One contract suite of four cases passes against the real files module and its map fake; the owned-path rule sits in the module. A block-list scan with the Go parser finds 3 of 3 walks around a module in a sample (one aliased) and 13 in the first 7.2 runner, which spawns the binary and uses the real disk. A spawned stand-in costs 1.49 ms a call, an in-memory call 0.34 us; a temporary git repository per case about 0.1 s.'},
  covers={'C8': 'the only element that reaches the outside world; one I/O module per outside thing, each with a block list',
          'C9': 'one contract suite per I/O module, run against its fake and its real module'})

# CR-3: every element reaches the outside only through the I/O modules of E10 (C8).
IO = {'E1 Installer': ['C36', 'C38', 'C39'], 'E2 Session and state': ['C36', 'C37', 'C39', 'C40'], 'E3 Guidance': ['C36'], 'E4 Registry and CLI': ['C36'],
      'E5 Delegation': ['C36', 'C37'], 'E6 Checks': ['C36', 'C37', 'C38', 'C39'], 'E7 Test selection': ['C36', 'C37', 'C38', 'C40'],
      'E8 Land and release': ['C36', 'C37', 'C38'], 'E9 Learning': ['C36', 'C37', 'C39', 'C40']}
for el, io in IO.items():
    D[el]['uses'] = D[el]['uses'] + io
    D[el]['covers']['C8'] = 'reaches the outside only through its I/O modules (' + ', '.join(io) + '); takes them as arguments'
# CR-4: crosscutting contracts: every element writes stored formats (C41) and answers in one form (C43).
for el, d in D.items():
    if el == 'E10 Outside': continue
    d['uses'] = d['uses'] + [c for c in ('C41', 'C43') if c not in d['offers']]
for el in ('E3 Guidance', 'E6 Checks'): D[el]['uses'].append('C42')
D['E6 Checks']['covers']['F38'] = 'block-list check in the change check (C17): reads each module\'s block list, reports each use outside its module as an error finding (C05)'
D['E6 Checks']['behaviour'] = D['E6 Checks']['behaviour'] + ['an entry of a module\'s block list used outside that module -> error finding naming the module that owns it (F38)']

json.dump({'designs': D}, open('ch6/designs.json', 'w'), indent=1, ensure_ascii=False)
print(len(D), 'designs;', sum(d['depth'] == 'full' for d in D.values()), 'full')
