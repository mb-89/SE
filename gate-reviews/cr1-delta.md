**CR-1 delta review, gates 2 to 6: first pass by an outside reviewer** (8 Dec 2026)

Scope: the delta of commit 0588de72 (change record `changes/CR-1.md`), rounds 1 to 6 of the Methods page. Inputs: the files named in the request only. Findings are numbered as in the table at the end (#n).

## Tool reruns (on a copy, /tmp/review-cr1)

| Tool | Result | Matches the committed files? |
|---|---|---|
| `tools/trace.py ... --map ch4/option_functions.json` | 0 gaps; 64 requirements, 37 functions, 139 options | Matches the claim in CR-1.md. The committed `ch4/trace.out.txt` is stale: it still says 61, 36, 131 (#16). |
| `ch4/step43.py`, `ch4/step44.py` | 139 options; unused include K5.22, K5.25, K2.18, K2.19 | Yes, `step43.out.json` and `step44.out.json` regenerate byte for byte. |
| `ch5/arch.py measure ch5/elements.json` (C4/C5 constants edited to the copy) | 9 elements; F reached 37/37; shared 0 | Yes, `measure.json` unchanged. |
| `ch6/contracts.py`, `designs.py`, `iface.py check`, `check62.py` | 35 contracts, 67/67, 0 errors; 9 designs, 0 errors, 2 named gaps | Yes, `contracts.json` and `designs.json` unchanged. |
| `ch6/evidence/e2_suspects.py F11 F12 F35 F36 F37 UC5 UC11` | as in `changes/CR-1-suspects-after.txt` | Yes. The "before" output reproduces on the parent commit once F35 to F37 are in `ch3.json` (only the chapter 3 lines differ), so it was run after the chapter 3 entry, as intended. |
| Same tool, with Q9 added as a changed item | adds f30, E8, C32 and five K7 options | Not run by the author (#6). |

## Process questions

**Does CR-1 follow story 3.2 and F37?** Partly.
- Recorded, entered at chapter 2, and fed down to chapter 6: yes.
- "Rework only the suspects": no. Reworked but not suspect: f11 (reads change requests), C13 (marker file named), Q9 (a check-only neighbour that changed), E8 (its Q9 cover), the candidate lines L0 and L1. Suspect but with no record of a check: K5.1, K5.9, K5.13, C02, E9. The change record has no per-suspect state, although C35 asks for one (#7).
- Stale items that the rule did not reach: E1 `not_done` ("configuration (E2, E6)"), E6 F28 cover ("per se.toml"), E7 constraint and F30 cover ("where se.toml allows"), C32 ("a tag with the switched-off rules"), chapter 5 5.6 rows Q9 and Q10 ("E6 K5.9"), DEC3 and DEC6 (#6, #9).

**Is the suspect rule (iteration 2) sound?** It is a good noise filter, but it misses real impacts:
- It follows a suspect function's outputs to contracts, but not to the functions and elements that consume them. `config` changed its type (one file became three layers), so its readers f12, f20, f21, f26, f30, f32, f35 and the C04 users E3, E6, E7, E8, E9 are impacted. The stale text above is in exactly these readers.
- A check-only neighbour that changes (Q9) must become a changed item, and the tool must run again until nothing new appears.
- It cannot see untraced items: decision records (5.4), Pugh marks, the 5.6 quality walk, RAID entries, the element placement of options (K5.9 stays on E6 while f27 moved to E2, #10).
- Shared stores still add noise: C02 and E9 are marked only through `repo` and `op-log`.
- It was tuned on the same case that it is judged on. F37's verification ("exactly the items that trace") is then circular (#8). A seeded set with a known answer (this CR's real rework list plus the misses above) gives a recall number.

**Was the review class right?** Yes: delta for all five gates. No gate decision was overturned, so no full review. Two notes: DEC3's tripwire is touched and must be recorded (#9). C34's sample output says "tools only: gate 4" for this same change, and the class rule names "requirement, interface, budget or decision" but not functions, options or allocation (#15).

**Is moving f27 and the settings store from E6 to E2 sound?** Yes, on "one file, one writer": the person asked that the marker file holds the project overrides, and E2 owns the mode. Open: the alternative (keep the old separate marker `.se/project` on E2, and the settings on E6) is not in E2's alternatives. E2 now hides four things (state, mode, settings, change requests) and offers 11 contracts. K5.9 stays on E6. E2's "read one setting within the hook budget (0.2 s)" is not a split of E6's 0.2 s hook budget (#10, #14).

## Round 3 prior-art scan (live, read 8 Dec 2026)

What exists, and what CR-1 misses:
- **Claude Code settings** [1]: a session override (`--settings`) writes no file and "lasts one session". Managed keys cannot be overridden. For some security keys the stricter value wins from any scope (a ratchet). Lists merge across scopes. `/status` names the sources. A `ConfigChange` hook fires on a direct edit of a settings file. CR-1 misses: a class of settings that a scope cannot loosen; merge or override for list-valued settings; detection of a direct edit of the session file (#3, #4).
- **Hooks in both harnesses** [2, 3]: Claude Code's PreToolUse can return `permissionDecision: "ask"`, which asks the user, not the model. Copilot's preToolUse supports "ask", but the cloud agent and autopilot treat "ask" as "deny". Both harnesses have a SessionEnd event and give a session id to hooks. CR-1 misses: a confirm channel the agent cannot answer, its behaviour where no person can answer, and the session-end trigger (#2, #5).
- **git config** [4]: the scopes with `--show-origin --show-scope` are already in K5.23. Nothing missed.
- **Change impact and suspect links**: the FAA practice for DO-178C change impact analysis looks beyond the changed data to requirements, design, architecture, code and interface characteristics, and names the baseline [5]. Practitioners say the risk sits in implicit dependencies, such as plans and horizontal references, not in explicit links. ProReFiCIA [6] finds 85.7 % recall of impacted requirements (95.8 % with retrieval) at 3 to 3.4 % review cost, with an LLM. CR-1 misses: an "always check" list for untraced items, and a recall measure for the rule (#6, #8).
- **Delta reviews**: Cassano et al. [7] argue that incremental assurance is not sound when a property is global, because a local review misses effects outside the changed slice. Delta HAZOP [8] reviews only the change, but "does not negate the need for a thorough management of change". CR-1 misses: a global check in each delta review. The 5.6 quality walk and the Guardrails measure ("none at release") were not rerun, and finding #1 is such a global effect.

## Gate 2: stories 3.1 and 3.2, UC5, UC11

**1 Form.** CR-1 calls story 3 "the epic 'work on a project'". The board calls it "Story 3: continue a project". Story 3.2 uses chapter, gate, delta review and traces, but a user story does not define them. "Guess: row 2 is mine" is marked (#16, #17).
**2 Verify.** Outputs are present. Each use case names its story. Use, not design: mostly met ("from the traces" is how). Assumptions: stories 3.1 and 3.2 have no Assumes line. A chat command in both harnesses and a session id are not in RAID (#17).
**3 Validate.** The stories answer the person's words, with one exception. "Forgets it when the session ends" (3.1, row 1) reaches no use case or requirement (#5). UC11 has no variation for an idea the person drops or defers.
**4 Traces.** Guardrails ("switch any of it off, visibly and only on your request"): story 3.1, rows 1 to 4. Speed: story 3.2, row 4 (review only what changed). UC5 is from 3.1, UC11 is from 3.2: they resolve.
**5 Red team.** Story 3.1, row 4 protects only "lower a level, or switch off a rule". The VP says "any of it ... only on your request" (#4).
**6 Steelman.** Story 3.2 is a process rule for the book, not a user want. A note ticket and the existing gate reviews would do (quack v3 tickets). It holds as a story only if users of SE run chapters and gates too.

## Gate 3: F11, F12, F35, F36, F37, Q9, matrix

**1 Form.** F11 holds a term definition ("A setting is: ...") and a vague "at once". F36 repeats F11 item 3 (listing the settings that are not at their default). "Detail before adding" was not tried for F35 and F36 (#16).
**2 Verify.** The template and the record fields are met. Matrix: UC5 at 5a and 5b, UC11 at 5a, each with a requirement. UC paths: the session end has no requirement, and F11's verification has no expiry test (#5).
**3 Validate, consistency.**
- F10: is "critical" (SE itself failed) a level that a person can lower? Not stated (#4).
- F12 covers only "rule off" and "lower level". F11 also lets a person switch off guidance, a tool, "every guardrail at once" and values. The agent's own changes are not specified, but C33 lists the agent as a user (#4).
- F16 and Q9: a release can run under a session override that Q9 does not list (#1).
- F26: a landing under a session override leaves no trace in the history (#1).
- Q10: consistent if "remove" means "switch off". A removed rule leaves an unknown key in `se.toml` (#13).
**4 Froms.** F35, F36 and F37 come from UC5 and UC11; they resolve. Q9 is from UC5 and UC7.
**5 Red team.** A person lowers a level for the session and then releases in the same session. The tag goes out with no listed deviation (#1). F37's text says "each later item that traces", but the design follows only outputs and person inputs. Its verification says "exactly", which nothing can meet (#8). Kill criterion for F37: drop the suspect mark if its recall on a seeded set is lower than a plain agent's check.
**6 Steelman.** Keep F11 and F12 as before, and add only "session or project" and "level" to F11. F35 and F36 are details of F11, not new requirements.

## Gate 4: f27, f37, flows, options K5.22 to K5.25 and K2.18 to K2.21, lines

**1 Form.** The option rows in `options-gap-search.md` carry no ids, so K5.22 and the others map only by their order. The absent reason "added by the feed forward ... after Gate 5" is history (#16).
**2 Verify.** Each new function serves a requirement. Each F requirement has a function (trace: 0 gaps). The new flows are typed, with a producer and a consumer. Each option has a link and a read date. Trimming (do not build f37, or no session layer) is not recorded. f37 is absent by decision in L2 and L4, with a reason.
**3 Validate.** f27's flows are incomplete: there is no confirm flow (the flow `confirm` exists for f01), no session-start trigger for F11 item 3, and no session end. f22, f23 and f24 do not read `config`, so a level change has no path to their findings (#12). f37 covers F37 items 4 and 6 (the reviews) by name only: no output carries a review (#8).
**5 Red team.** f37 does not read the `trace` flow. contextgit (K5.17, already chosen) already marks stale links. So E2 must build trace following again, beside E6 (#11).
**6 Steelman.** For f37, the line needs no new option: contextgit stale links plus a one-line note (K2.21) give the suspect mark and the record.

## Gate 5: allocation of f27 and f37, lines, records

**1 Form.** The `move` fields carry dates and history ("feed forward of story 3.1 (8 Dec)") (#16).
**2 Verify.** Each function is on an element: 37/37, none shared. Each flow between elements has a contract. The move has a driver. Not met: decision records. DEC3 and DEC6 do not list the chosen K2.20, K2.21, K5.23, K5.24 or the rejected K5.22, K5.25, K2.18, K2.19, and their requirements lists lack F35 to F37. L0 and L1 gained options after the Pugh marks, with no note that the marks still hold (#9).
**3 Validate.** C35 keeps committed files with an open or done state, and f11 now reads them to propose the next step. This touches DEC3 ("no state file"; tripwire: "resume needs more than the git log"). It falls under DEC3's fallback (a view in the repository), but the record must say so (#9). The 5.6 rows Q9 and Q10 still name "E6 K5.9" (#10).
**5 Red team.** The 5.6 walk of Q9 ("addressed") rests on a test that switches off a rule. It does not see session overrides at release (#1).
**6 Steelman.** Keep f27 on E6, next to the rules and their levels. E2 then reads only the presence of a separate marker. Two files, two owners, and E2 keeps one hidden decision (#14).

## Gate 6: C04, C06, C13, C30, C33 to C35, designs E2, E6, E8

**1 Form.** The iteration result of `e2_suspects.py` is written four times (CR-1.md, chapter6.md, designs.py evidence, the tool's docstring) (#16).
**2 Verify.** Each flow and store has one contract and one owner (67/67). Each element has a design. The new requirements are covered in E2. `check62.py`: 0 errors. Not met: the covers in E1, E6, E7 and C32 are stale (#6).
**3 Validate.** The design answers F35 and F36 well (the read returns the value and its scope). Missing: what "session" is, its end, and the session layer in a foreign project (#5). Also missing: settings across SE versions, and two branches that change `se.toml` (#13).
**5 Red team.**
- C04 and C33 say "asks the person to confirm" but do not say through what. In the chat the agent can answer "yes" itself, and C33 lists the agent as a user. On Copilot's cloud agent "ask" becomes "deny" (#2).
- The session layer `.se/sessions/<id>.toml` is inside the repository and ignored by Git. The guard names only `se.toml`. The agent can lower a level with a plain Write call: no confirm, no log, no commit (#3).
- E8 resolves session over project, but C32 lists only project settings, and then only "switched-off rules" (#1).
- Kill criterion: settings go back to project scope only if the session layer cannot be guarded in both harnesses.
**6 Steelman.** No session file at all. A session override lives in the harness session (an env value or `--settings`, as Claude Code does) and dies with it, so there is nothing in the repository to edit. Only the project layer is a file, guarded and committed.

## Findings

| # | Finding (where) | Impact | Difficulty | Blocking |
|---|---|---|---|---|
| 1 | A session override applies at landing and release but leaves no record there. Q9 lists only project settings. E8 resolves the session layer (C04). C32 still lists only "switched-off rules". A tag can go out with a level lowered for the session and nothing listed, against story 5 ("full strictness") and the Guardrails measure ("none at release"). Fix: the release ignores the session layer, or Q9 and C32 list it. A landing commit names the active session overrides. | H | L | yes |
| 2 | The F12 confirmation has no channel the agent cannot answer (C04 errors, C33, E2 principle). C33 lets the agent call the command, and a "yes" in the chat can come from the agent. Fix: confirm through the harness permission prompt (PreToolUse "ask"). Where no person can answer (Copilot cloud agent, autopilot), refuse. | H | M | yes |
| 3 | The session layer `.se/sessions/<id>.toml` is not guarded: the C04 error and the E6 guard name only `se.toml`. A direct edit skips the confirm, the log and the commit. Fix: guard the whole settings area, and detect direct edits (as Claude Code's ConfigChange hook does), or keep the session layer out of the repository (Gate 6 steelman). | H | L | yes |
| 4 | Who may change what is incomplete (F11, F12, C33). F12 protects only "rule off" and "lower level". A tool, guidance, "every guardrail at once" and values (budgets, background tests) can be loosened with no confirm. The agent's own changes are not specified. No setting is locked: the critical level (F10), the guard of the settings files, the Q16 path guard. List-valued settings: merge or override is not decided. | M | L | no |
| 5 | The session scope is not defined (story 3.1 row 1, UC5, F11, F35, C04, E2). No requirement says that a session setting ends with the session, and F11 has no expiry test. Undefined: resume, compaction and clear; workers and subagents (C3, C4, DEC5 fallback); a cloud restart; session files in a foreign project (Q3); clean-up of old files. Both harnesses have a SessionEnd hook. | M | L | no |
| 6 | The suspect rule misses real impacts (`e2_suspects.py` v2). It does not follow consumers of a changed flow (`config` readers, C04 users). It does not feed a changed neighbour (Q9) back as a changed item. It does not see untraced items (5.4 records, 5.6 walk, Pugh, RAID). Evidence: stale E1 `not_done`, E6 F28 cover, E7 F30 constraint and cover, C32, chapter 5 5.6 rows Q9 and Q10, DEC3 and DEC6. | M | M | no |
| 7 | CR-1.md has no state per suspect (C35 shape: rework or check, open or done). Suspects with no record of a check: K5.1, K5.9, K5.13, C02, E9. Reworked items that were not suspect: f11, C13, Q9, E8, lines L0 and L1. | M | L | no |
| 8 | F37 does not match its design and its evidence. The text says "each later item that traces"; the v2 rule follows only outputs and person inputs, and leaves neighbours as check only. The verification ("exactly") is circular. The rule was tuned on the case it is judged on. f37 has no output for the reviews of items 4 and 6. | M | L | no |
| 9 | The decision records were not updated (`ch5/5.4-records.md`, RAID DEC3 and DEC6). New chosen and rejected options have no record. F35 to F37 are missing from the requirements lists. L0 and L1 changed after Pugh with no note. C35 state files and f11 reading them touch DEC3 ("no state file") and its tripwire. | M | L | no |
| 10 | Allocation is not consistent. K5.9, the chosen option for f27, stays on E6 while f27 is on E2. The 5.6 rows still say "E6 K5.9". | L | L | no |
| 11 | f37 builds trace following again inside E2. It does not read the `trace` flow, no element-facing trace contract exists, and contextgit stale links (K5.17) already give the suspect mark. One point of truth, existing solutions first. | M | M | no |
| 12 | The f27 flow model is incomplete (`ch4/functions.json`). There is no confirm flow, no session-start trigger (F11 item 3), and no session end. f22, f23 and f24 do not read `config`, but a level change must reach their findings (the E6 design says it does through C04). | M | L | no |
| 13 | Settings over time are not designed (C04, E2). After an SE update or a removed rule (Q10), an unknown key in `se.toml` becomes an error, and `se.toml` has no schema version (Gate 6 point 4). Two branches that change `se.toml` meet in E8's merge. A project change is hidden by an active session override with no warning. | M | M | no |
| 14 | The f27 move is sound, but the record is thin. E2's alternatives lack "separate marker, settings on E6". E2's driver now covers four concerns. E2's settings read "within the hook budget 0.2 s" is not a split of E6's 0.2 s. | L | L | no |
| 15 | The review class rule is ambiguous. C34's sample says "tools only: gate 4" for this change, but CR-1 gave gate 4 a delta review (right). The rule ("requirement, interface, budget or decision") does not name functions, options or allocation. | L | L | no |
| 16 | Form. History in data (`move` fields, the absent reason in step44, contract notes). One fact in four places (iteration result). Option rows without ids. Stale `ch4/trace.out.txt`. "Epic work on a project" against "Story 3: continue a project". A definition inside F11, "at once" vague, F36 repeats F11 item 3. | L | L | no |
| 17 | Stories 3.1 and 3.2: process words (chapter, gate, delta review, traces) are not defined for a user. UC11 has no variation for a dropped or deferred idea. No Assumes lines and no RAID entries (chat commands in both harnesses, a session id at hooks). | L | L | no |

## Proposed verdict

| Gate | Verdict |
|---|---|
| 2 | Pass. Open points: #5, #17. |
| 3 | Pass once #1 is closed (Q9, or a requirement that a release ignores the session layer), with no second review. Open points: #4, #5, #8, #16. |
| 4 | Pass. Open points: #11, #12. |
| 5 | Pass. Open points: #9, #10, #14. #9 is a small edit and should be done before chapter 7. |
| 6 | Pass once #1, #2 and #3 are closed, with no second review. Open points: #5, #6, #7, #13. |

The process (story 3.2) worked as a first run. Its own output shows the gap: fix #6 and #7 before the next change request, so that F37's verification has a seeded set with a known answer.

## Sources (all read 8 Dec 2026)

1. Claude Code, Settings files and precedence: https://code.claude.com/docs/en/settings
2. Claude Code, Hooks reference (PreToolUse `permissionDecision` "ask"; SessionEnd; `session_id`): https://code.claude.com/docs/en/hooks
3. GitHub Copilot CLI hooks reference (preToolUse allow, deny, ask; "ask" is "deny" under the cloud agent and in autopilot; sessionEnd; sessionId): https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference
4. git-config (scopes, `--show-origin`, `--show-scope`), as cited in K5.23: https://git-scm.com/docs/git-config
5. FAA AC 00-69, change impact analysis (the page refused the fetch, HTTP 403; content from a search summary only): https://www.faa.gov/documentLibrary/media/Advisory_Circular/AC_00-69.pdf
6. Etezadi, Abualhaija, Arora, Briand, "LLM-Driven Cost-Effective Requirements Change Impact Analysis" (ProReFiCIA), arXiv 2511.00262 v6, Sep 2026: https://arxiv.org/abs/2511.00262
7. Cassano et al., "Is Current Incremental Safety Assurance Sound?", McMaster Centre for Software Certification: https://www.cas.mcmaster.ca/~lawford/papers/IsIncrementalSafetySound.pdf
8. IChemE, "Delta Force" (Delta HAZOP) (the page refused the fetch, HTTP 403; quote from a search summary only): https://www.thechemicalengineer.com/features/delta-force/
