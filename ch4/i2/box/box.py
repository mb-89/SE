# Step 4.4: the morphological box over the row searches (rows/row-N.md). Sub-rows are sub-problems; cells are alternatives.
import json
B = [
("2 Person and pages", [
 ("2a Page", ["O1 Go template, one self-contained file", "O12 Local page served by SE (htmx)", "O14 Page inside the harness (MCP Apps)", "O17 PDF form", "O16 Word round trip"]),
 ("2b Answers back", ["O2 Save as download", "O3 Save in place (File System Access)", "O4 Feedback server named in the page", "O34 File only", "O28 Mail link", "O21 Phone lane"]),
 ("2c Form built by", ["O26 Own widget per field type, from the template", "O10 JSON Schema form library", "O13 MCP elicitation"]),
 ("2d Comments", ["O8 Annotation island in the file", "O9 Anchoring library inlined", "O22 Git notes", "O16 Word comments"]),
 ("2e Overview", ["O29 Ticket rail", "O7 Decision deck", "O5 Local review server", "O15 Agent platform page store"]),
]),
("3 Agent binding", [
 ("3a Package", ["R3.4 One manifest, packager per harness (APM)", "R3.2 Harness plugin", "R3.5 Generator from one folder", "R3.22 Generated from SE's registry", "R3.25 Install script registers"]),
 ("3b Hook to SE", ["R3.11 Thin hub client", "R3.10 HTTP hook to SE", "R3.1 Shell scripts (old SE)"]),
 ("3c Who drives", ["Agent calls SE (MCP, hooks)", "R3.13 SE drives the agent (ACP)", "R3.14 SE drives the SDK", "R3.15 SE launches the harness"]),
 ("3d Tool reach", ["MCP beside native tools", "R3.9 Cage: SE tools only", "R3.16 MCP gateway"]),
 ("3e Observe", ["R3.18 Transcript reader", "R3.19 OpenTelemetry receiver", "R3.17 Model API proxy"]),
]),
("4 Record and state", [
 ("4a State from", ["R4.3 Warm index, derived on read", "R4.24 Input hashes in checkpoint trailers", "R4.9 Lock file of hashes", "R4.40 Published on change"]),
 ("4b Checkpoint", ["R4.1 Commit on the work branch", "R4.25 Side ref, gates on the line", "R4.15 Event log in refs", "R4.17 Event file, union merge"]),
 ("4c Handover", ["R4.31 The checkpoint commit", "R4.2 Local file", "R4.37 Git note"]),
 ("4d Undo", ["R4.26 Forward commit (revert)", "R4.21 Shadow repository", "R4.18 Operation log (jj)"]),
 ("4e SE version", ["R4.32 Installation lockfile", "R4.22 Answers file", "R4.23 Version line, auto switch"]),
]),
("6 Process engine", [
 ("6a Process data", ["R6.5 Nested steps with evidence (v5)", "R6.4 SIPOC activities (v4)", "R6.30 Linear step list", "R6.18 CUE"]),
 ("6b Reuse", ["R6.17 Typed parameters, set at each use", "R6.33 Pinned resolution per use", "R6.18 CUE unification"]),
 ("6c Out of date", ["R6.19 Input hashes at checkpoints", "R6.7 Task checksums", "R6.8 Lock file (DVC)", "R6.10 Red-green, early cutoff"]),
 ("6d Next", ["R6.22 From position, never stored", "R6.16 Worklist per role", "R6.35 Toward a goal"]),
 ("6e Guidance", ["R6.32 Tagged guidance on steps", "R6.26 Skill names only", "R6.1 Tags (old SE)"]),
 ("6f Explain", ["R6.31 Source on every value", "R6.25 Link resolver", "R6.34 Fixed read-only queries"]),
]),
("7 Settings and guards", [
 ("7a Settings store", ["A3 Scoped YAML files", "A5 Files true, hub KV a projection", "A4 Hub KV only", "A8 Settings as items", "A7 Event-sourced"]),
 ("7b Chat holds", ["B1 File keyed by session", "B2 Re-stated at compaction", "B3 Rebuilt from the transcript"]),
 ("7c Proof of a person", ["C1 Typed command caught before the model", "C3 Terminal command", "C4 Act on an SE page", "C7 Harness ask", "C5 OS user", "C6 Signed act"]),
 ("7d Guard stands", ["D1 Pre-tool hook to the hub", "D3 MCP cage", "D2 OS sandbox"]),
 ("7e Push guard", ["E1 Tracked pre-push hook", "E2 Local gate remote", "E3 Hook by RUNME"]),
 ("7f Override", ["F3 One action", "F2 Time-boxed", "F4 Lowered level", "F1 Tag"]),
]),
("8 Checks, trace and tests", [
 ("8a Templates", ["8.3 JSON Schema in Go", "8.4 CUE", "8.5 Typed records (TRLC)"]),
 ("8b Editor", ["8.6 YAML language server", "8.7 Own language server"]),
 ("8c Prose", ["8.8 Vale with SE style", "8.10 STE linter", "8.11 Review agent per rule"]),
 ("8d Monitors", ["8.13 Post-tool hooks", "8.14 Daemon with watcher"]),
 ("8e Trace", ["8.26 Derived from what exists", "8.28 Git trailers", "8.20 Suspect fields (quack)", "8.21 Doorstop", "8.22 OpenFastTrace"]),
 ("8f Test selection", ["8.40 Go test cache", "8.41 Affected packages", "8.43 File deps per test", "8.42 Old test door"]),
 ("8g Contracts", ["8.45 Contract layer on the cache", "Whole suite on change"]),
]),
("9 Landing and flow", [
 ("9a Landing", ["L2 Serial on the merged result", "L3 Merge train", "L4 Batch with bisection", "L12 Land then test, auto undo", "L1 Integrator verdict (old SE)"]),
 ("9b Bless bound to", ["L9 Output content hash", "L11 Exact tree, fast-forward"]),
 ("9c Claim", ["T1 Branch push", "T3 Hub key-value", "T4 Hub work queue", "T5 Ready list (beads)", "T7 Local ref"]),
 ("9d Dispatch", ["T10 Integrator dispatches", "Separate dispatcher", "T8 Issues as a projection"]),
 ("9e Buffer", ["S1 WIP cap", "S2 Person as the drum", "S7 One stream until needed"]),
 ("9f Release", ["R2 Kind from trailers", "R9 Process content", "R5 Change files", "R4 GoReleaser locally", "R6 git-cliff"]),
]),
("10 Learning", [
 ("10a Notes", ["N3 One file per note, outside the repo", "N4 Session artifact", "N5 Hub note", "N7 Marker in the transcript"]),
 ("10b Close", ["R2 Session-end hook", "N8 Digest at checkpoints", "R8 Empty session, no report"]),
 ("10c Private check", ["R5 Pattern scrub", "R7 Pattern scrub plus the person reads", "R6 gitleaks"]),
 ("10d Measure", ["M1 Transcript adapters", "M5 Hub log", "M3 OpenTelemetry", "M4 ccusage"]),
 ("10e Retro finds", ["A6 Exceedance per step", "A3 Repeated sequences", "A4 Model induction", "A8 Micro-retro at close"]),
 ("10f Accepted tool", ["B2 Ordinary work item", "B3 Made once by a strong model", "B4 Skill evaluated with and without"]),
 ("10g Benchmark", ["X3 Every task with and without", "X6 Replay for overhead", "X2 Harbor dataset", "X1 Rewind (old SE)"]),
]),
]
# Candidate lines: the index of the chosen cell per sub-row (0-based), in the order above.
L = {
 "A Baseline: old SE on the hub": {"2a":1,"2b":3,"2c":0,"2d":0,"2e":2,"3a":1,"3b":2,"3c":0,"3d":0,"3e":0,"4a":1,"4b":0,"4c":1,"4d":0,"4e":0,"6a":0,"6b":0,"6c":0,"6d":0,"6e":2,"6f":2,"7a":0,"7b":0,"7c":1,"7d":0,"7e":2,"7f":2,"8a":0,"8b":0,"8c":0,"8d":0,"8e":2,"8f":3,"8g":1,"9a":4,"9b":1,"9c":0,"9d":0,"9e":2,"9f":0,"10a":0,"10b":0,"10c":0,"10d":0,"10e":3,"10f":0,"10g":3},
 "B Files first": {"2a":0,"2b":2,"2c":0,"2d":0,"2e":0,"3a":0,"3b":0,"3c":0,"3d":0,"3e":0,"4a":0,"4b":0,"4c":0,"4d":0,"4e":0,"6a":0,"6b":0,"6c":0,"6d":0,"6e":0,"6f":0,"7a":0,"7b":0,"7c":0,"7d":0,"7e":0,"7f":0,"8a":0,"8b":0,"8c":0,"8d":0,"8e":0,"8f":0,"8g":0,"9a":0,"9b":0,"9c":0,"9d":0,"9e":0,"9f":0,"10a":0,"10b":0,"10c":1,"10d":0,"10e":0,"10f":0,"10g":0},
 "C Hub-centred, live": {"2a":0,"2b":2,"2c":0,"2d":0,"2e":0,"3a":0,"3b":0,"3c":0,"3d":0,"3e":1,"4a":3,"4b":1,"4c":0,"4d":0,"4e":0,"6a":0,"6b":1,"6c":0,"6d":1,"6e":0,"6f":0,"7a":1,"7b":1,"7c":2,"7d":0,"7e":1,"7f":1,"8a":0,"8b":1,"8c":2,"8d":1,"8e":0,"8f":2,"8g":0,"9a":1,"9b":0,"9c":1,"9d":1,"9e":1,"9f":0,"10a":2,"10b":1,"10c":1,"10d":1,"10e":1,"10f":2,"10g":1},
 "D SE drives the agent": {"2a":2,"2b":2,"2c":2,"2d":0,"2e":0,"3a":0,"3b":0,"3c":1,"3d":1,"3e":2,"4a":0,"4b":1,"4c":0,"4d":1,"4e":0,"6a":0,"6b":0,"6c":0,"6d":2,"6e":1,"6f":0,"7a":0,"7b":0,"7c":3,"7d":1,"7e":1,"7f":0,"8a":0,"8b":0,"8c":0,"8d":0,"8e":0,"8f":0,"8g":0,"9a":3,"9b":0,"9c":2,"9d":0,"9e":0,"9f":0,"10a":3,"10b":0,"10c":1,"10d":2,"10e":0,"10f":0,"10g":2},
 "E Borrowed tools": {"2a":0,"2b":0,"2c":1,"2d":1,"2e":1,"3a":2,"3b":0,"3c":0,"3d":0,"3e":0,"4a":2,"4b":2,"4c":2,"4d":2,"4e":1,"6a":3,"6b":2,"6c":1,"6d":0,"6e":0,"6f":0,"7a":0,"7b":0,"7c":0,"7d":0,"7e":0,"7f":0,"8a":1,"8b":0,"8c":1,"8d":0,"8e":3,"8f":1,"8g":0,"9a":2,"9b":0,"9c":3,"9d":0,"9e":0,"9f":4,"10a":0,"10b":0,"10c":2,"10d":3,"10e":0,"10f":0,"10g":2},
}
# Rows are the modules of 4.1 (clustering after the bus is taken out: v2/clustering-study.md); the sub-rows are their
# facets, unchanged from the row searches, which ran per subject group (rows/row-N.md keeps those numbers).
MODULES = [
 ("Agent runtime (D2, C3, C4, C7, C13)", ["3a","3b","3c","3d","3e","6a","6b","6e","7a","7b","7c","7d","7e","7f","10a","10b","10c","10d","10e","10f"]),
 ("Cockpit (D1, D5, C14, C1, C2)", ["2a","2b","2c","2d","2e","4a","6c","6d"]),
 ("Quality gate (C6, C8, C9, C12)", ["8a","8b","8c","8d","8e","8f","8g","9f"]),
 ("Merge queue (D3, C10, C11)", ["4b","4c","4d","9a","9b","9c","9d","9e"]),
 ("Small tools on the bus (D4, D6, C5)", ["4e","10g","6f"]),
]
_by = {s.split()[0]: (s, c) for _, ss in B for s, c in ss}
assert sorted(k for _, ks in MODULES for k in ks) == sorted(_by), "every sub-row in exactly one module"
B = [(m, [_by[k] for k in ks]) for m, ks in MODULES]
X = [  # excluded pairs of cells: (cell a, cell b, reason)
 ("3d R3.9 Cage", "7d D1 Pre-tool hook as the only guard", "with a cage the guard sits in the MCP tools; D1 then guards nothing"),
]
K = [  # conditions on one cell: (cell, what it needs, reason, what a line that picks it must also hold)
 ("3b R3.10 HTTP hook to SE", "SE listens on a local port", "HTTP hooks post to a URL; met: the hub listens on this machine (its card)", None),
 ("7a A4 Hub KV only", "a hand edit of a settings file is seen", "the KV store does not see a hand edit (probe, F11.e)", ("7a", None)),
 ("8f 8.40 Go test cache", "the contract layer 8.45", "the cache alone reruns on any real effect and breaks F29.c (probe)", ("8g", 0)),
 ("4b R4.17 Event file, union merge", "events with ids", "union merge folds two identical lines into one (probe)", None),
 ("2b O3 Save in place", "colleagues on Chromium", "File System Access exists only in Chromium; O2 stays the common path", None),
 ("7e E1 Tracked pre-push hook", "A20: a skipped hook is found afterwards and logged", "a client hook can be skipped with --no-verify (probe)", None),
]
subs = [(r, s, cells) for r, ss in B for s, cells in ss]
keys = [s.split()[0] for _, s, _ in subs]
for name, line in L.items():
    assert set(line) == set(keys), (name, set(keys) - set(line))
    for (r, s, cells) in subs:
        assert line[s.split()[0]] < len(cells), (name, s)
cell = {(s.split()[0], c.split()[0]): i for _, s, cells in subs for i, c in enumerate(cells)}
def picks(line, label):
    k, ident = label.split()[0], label.split()[1]
    return line[k] == cell[(k, ident)]
for name, line in L.items():  # the fit check: no line holds both cells of an excluded pair, and each condition is met
    for x, y, _ in X:
        assert not (picks(line, x) and picks(line, y)), (name, x, y)
    for c, _, _, need in K:
        if picks(line, c) and need and need[1] is not None:
            assert line[need[0]] == need[1], (name, c)
        if picks(line, c) and need and need[1] is None:
            raise AssertionError((name, c, "a condition no line may leave open"))
print("fit check: ok for", len(L), "lines,", len(X), "excluded pair,", len(K), "conditions")
json.dump({"rows": B, "lines": L, "excluded": X, "conditions": K}, open("box.json", "w"), indent=1)
used = {(s.split()[0], i) for line in L.values() for s, i in line.items()}
unused = [f"{s.split()[0]}: {c}" for _, s, cells in subs for i, c in enumerate(cells) if (s.split()[0], i) not in used]
print(len(subs), "sub-rows,", sum(len(c) for _, _, c in subs), "cells,", len(unused), "cells no line uses")
open("unused.txt", "w").write("\n".join(unused))
