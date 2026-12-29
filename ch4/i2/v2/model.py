# traces: F54.e
# Step 4.1, iteration 2, second pass: every function talks only to the hub (CR-15, H1, H2).
# A function's flows are message types on the hub. Only doors touch the outside.
import json
M = {  # message types: what crosses the hub
 "request":  "a person's or agent's request: command, question, bless, yes or no, override, note",
 "answer":   "the answer to a request, with whether the person is needed",
 "session":  "session event: start, resume, compaction, end",
 "action":   "an action the agent is about to take",
 "verdict":  "allow, or refuse with cause, expectation, remedy",
 "finding":  "a finding: severity, cause, expectation, remedy, link (Q5)",
 "item":     "an item read or written: data fields and body, with its template version",
 "state":    "the derived project state: steps green, unknown, out of date; open work",
 "settings": "effective settings, each with its source",
 "step":     "a resolved step: guidance, tools, parameters, template versions",
 "trace":    "trace marks: links, orphans, suspects, clipped branches",
 "result":   "test results for their inputs",
 "package":  "a work package: taken, returned as a branch, merged",
 "page":     "an HTML view or form, and a returned file",
 "log":      "an operation, finding or override, with its timestamp",
}
FN = []
def fn(i, name, kind, reqs, pub, sub, outside=""):
    FN.append(dict(id=i, name=name, kind=kind, reqs=reqs, pub=pub, sub=sub, outside=outside))
H = "hub"
fn("h0","Carry messages",H,["Q14","Q17","F51.d"],["log"],["*"])
fn("d1","Talk to the person","door",["IF4","Q20","F8.h","Q5","F8.c","Q4","Q15"],["request"],["answer","finding","page","state"],"person: chat, command line, pages")
fn("d2","Bind the agent","door",["IF1","F1.b","F10.a","Q8","Q13","Q15"],["session","action","request","package"],["verdict","finding","step","package","answer"],"agent harness: hooks, MCP, child sessions")
fn("d3","Keep the repository","door",["IF6","IF3","F4.a","F4.b","F4.e","Q19.b","F37.a","F37.g","F8.d","Q2","Q8","C10"],["item"],["item","package"],"Git and its host")
fn("d4","Manage the installation","door",["F1.a","F1.c","F1.d","F1.e","F17","F62","IF2","IF10","C14","Q6","Q7","Q12","Q2","Q4"],["finding","answer"],["request"],"package managers, OS, releases")
fn("d5","Exchange with colleagues","door",["F59","IF5","Q8"],["item","finding"],["page"],"colleagues: HTML files, branches")
fn("d6","Run the benchmark","door",["F55","IF7","Q1"],["answer","log"],["request","log"],"benchmark suite")
fn("c1","Derive state","core",["F4.c","F4.d","F4.e","F4.f","F7.b","Q19","Q21","Q2","Q18","C11"],["state","finding"],["item","session","trace"])
fn("c2","Propose next","core",["F7","F56.a","F57.g","F37.b","Q2","Q18"],["answer"],["request","state","settings"])
fn("c3","Resolve step","core",["F8.a","F8.b","F13.a","F13.c","F43","F44.b","F61","IF9","F8.c","F13.d","F37.e","Q13","C10"],["step"],["state","item","settings"])
fn("c4","Keep settings","core",["F11","F13.b","F8.e","C10"],["settings","item"],["request","verdict","session"])
fn("c5","Explain","core",["F8.g","Q4"],["answer"],["request","item","settings"])
fn("c6","Check work","core",["F8.f","F10.b","F10.c","F31.e","F32","F44.a","F44.c","F44.d","F44.e","F63","F33","F37.e","C11"],["finding"],["item","settings","trace"])
fn("c7","Guard actions","core",["F26.a","F26.d","F26.e","F51","F64","Q3","Q2","Q9.b","Q10","C13"],["verdict","log"],["action","request","finding","settings"])
fn("c8","Trace","core",["F31","F37.c","F37.d","F37.f","F53"],["trace","finding"],["item","request"])
fn("c9","Select and run tests","core",["F26.b","F26.c","F29","Q2","Q18","C13"],["result","finding"],["item","trace","settings","request"])
fn("c10","Bless and merge","core",["F56.b","F56.c","F56.d","F56.e","F56.f","F56.g","F57.e","F57.f","F57.b","Q2","Q9.b","C13"],["item","package","answer"],["request","package","result","verdict"])
fn("c11","Dispatch packages","core",["F57.c","F57.d","F58","C1","F57.a","F57.h","F57.i","Q18"],["package"],["state","settings","package"])
fn("c12","Release","core",["F15","Q9.a"],["finding","answer"],["request","result","finding","item"])
fn("c13","Learn","core",["F22","F54","Q8"],["item","answer"],["request","session","log"])
fn("c14","Render","core",["IF4.c","IF5.b","F44.c","F63.b"],["page"],["item","settings"])
SIDE = [("s1","Route call audio",["F60","IF8"],"call audio devices; standalone side tool, not on the hub")]
# Requirements that bind every function are carried by a design rule of this level, not by one function (5.6).
RULES = {
 "C5":  "registry rule: every tool is registered with its purpose and the manual steps it replaces, and is deterministic",
 "C6":  "test rule: every test runs in memory against stand-ins; the clock and models sit behind ports; suite-only tests are marked",
 "C12": "one-process rule: SE's repository is an ordinary project; a function knows only whether a project is an SE project or foreign (F13)",
 "Q11": "ports and adapters with contract tests: every function is tested alone against its contract and stand-ins",
}
import os as _os, sys as _sys
_sys.path.insert(0, _os.path.join("..", "..", "..", "tools"))
import requirements as _requirements  # noqa: E402
_reqs = _requirements.load(_os.path.join("..", "..", ".."))   # before the first write: with none it ends here
json.dump({"messages": M, "functions": FN, "side": SIDE, "rules": RULES}, open("model.json", "w"), indent=1)
# checks
fr = ["F1","F4","F7","F8","F10","F11","F13","F15","F17","F22","F26","F29","F31","F32","F33","F37","F43","F44","F51","F53","F54","F55","F56","F57","F58","F59","F60","F61","F62","F63","F64"]
allr = [r for f in FN for r in f["reqs"]] + [r for s in SIDE for r in s[2]]
miss = [r for r in fr if not any(q == r or q.startswith(r + ".") for q in allr)]
pubs = {m for f in FN for m in f["pub"]}; subs = {m for f in FN for m in f["sub"] if m != "*"}
print("functions", len(FN), "+ side", len(SIDE), "| message types", len(M))
print("F without function:", miss)
_ids = sorted(r["id"] for r in _reqs if not r["id"].startswith("F"))
print("IF, C and Q without function or design rule:", [r for r in _ids if r not in RULES and not any(q == r or q.startswith(r + ".") for q in allr)])
print("published, never read:", sorted(pubs - subs), "| read, never published:", sorted(subs - pubs))
print("hub links (one per function):", len(FN) - 1, "| doors to outside:", sum(1 for f in FN if f["outside"]))
print("function-message links (DMM marks):", sum(len(f["pub"]) + len([s for s in f["sub"] if s != "*"]) for f in FN if f["kind"] != "hub"))
