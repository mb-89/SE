"""Split SlopCodeBench's verbosity into scb-check's rules, per checkpoint (analysis of existing snapshots only).

Run it inside scb-check's own environment, the version SlopCodeBench pins:

    uvx --from scb-check==0.1.3 python verbosity_parts.py <out.jsonl> <arm>=<run-dir> [...]

It calls scb-check's analysis (the same call as `scb-check check --report --include-all <snapshot>`) on each
checkpoint's snapshot, checks the totals against SlopCodeBench's stored values, and writes one JSON line per
checkpoint: the totals, and per rule the number of findings, the SLOC lines it flags, the lines no other rule flags,
and up to 3 examples (file, line, matched text). No model is called.
"""

from __future__ import annotations

import json
import sys
from collections import defaultdict
from pathlib import Path

from scb_check.config import load_config
from scb_check.pipeline import analyze
from scb_check.reporting.score import compute_report


def parts(snapshot: Path) -> dict:
    result = analyze(snapshot, load_config(None, Path.cwd()), include_all=True)
    flags = result.flags
    report = compute_report(flags)
    src = result.source_lines_by_file
    sloc = defaultdict(set)  # the SLOC lines each rule flags, as (file, line)
    rules: dict[str, dict] = {}

    def add(rule, message, path, start, end, text, sloc_lines):
        r = rules.setdefault(rule, {"rule": rule, "message": message, "findings": 0, "examples": []})
        r["findings"] += 1
        lines = {(path, n) for n in range(start, end + 1) if n in sloc_lines}
        sloc[rule] |= lines
        if len(r["examples"]) < 3:
            rel = path.relative_to(snapshot).as_posix()
            r["examples"].append({"file": rel, "line": start, "end_line": end,
                                  "text": text if text else "\n".join(src.get(path, ())[start - 1:end])})

    # The flagged SLOC lines per file: the union of scb-check's three sources (clones, ast-grep, trivial wrappers).
    union = defaultdict(set)
    for group in (flags.clone_sloc_lines_by_file, flags.ast_sloc_lines_by_file,
                  flags.trivial_wrapper_sloc_lines_by_file):
        for e in group:
            union[e.file] |= set(e.lines)
    # A rule's SLOC lines are its span cut to the flagged SLOC lines: every SLOC line in its own span is flagged.
    for h in flags.ast_grep_hits:
        add(h.rule_id, h.message, h.file, h.line, h.end_line, h.matched_text, union[h.file])
    for c in flags.clones:
        add("duplicate-structure", "duplicated syntax block", c.file, c.start_line, c.end_line,
            "\n".join(c.first_lines), union[c.file])
    for w in flags.trivial_wrappers:
        add(f"trivial-wrapper[{w.kind.replace('_', '-')}]", f"`{w.name}` adds no behavior", w.file, w.start_line,
            w.end_line, "", union[w.file])

    owners = defaultdict(set)
    for rule, lines in sloc.items():
        for ln in lines:
            owners[ln].add(rule)
    out = []
    for rule, r in rules.items():
        r["sloc_lines"] = len(sloc[rule])
        r["only_this_rule_sloc_lines"] = sum(1 for ln in sloc[rule] if owners[ln] == {rule})
        out.append(r)
    out.sort(key=lambda r: (-r["sloc_lines"], r["rule"]))
    return {
        "verbosity": report.verbosity, "verbosity_flagged_sloc_lines": report.verbosity_flagged_loc,
        "cloned_sloc_lines": report.clone_loc, "ast_grep_flagged_sloc_lines": report.ast_grep_flagged_loc,
        "trivial_wrapper_sloc_lines": report.trivial_wrapper_loc, "total_loc": report.total_loc,
        "flagged_lines_check": sum(len(v) for v in union.values()), "rules": out,
    }


def main() -> None:
    out = Path(sys.argv[1])
    lines = []
    for spec in sys.argv[2:]:
        arm, run = spec.split("=", 1)
        run = Path(run)
        for row in map(json.loads, (run / "checkpoint_results.jsonl").read_text().splitlines()):
            snap = (run / row["problem"] / row["checkpoint"] / "snapshot").resolve()
            p = parts(snap)
            stored = {"verbosity": row.get("verbosity"), "verbosity_flagged_sloc_lines": row.get("verbosity_flagged_sloc_lines"),
                      "cloned_sloc_lines": row.get("cloned_sloc_lines")}
            p["matches_stored"] = (abs((p["verbosity"] or 0) - (stored["verbosity"] or 0)) < 1e-12
                                   and p["verbosity_flagged_sloc_lines"] == stored["verbosity_flagged_sloc_lines"]
                                   and p["cloned_sloc_lines"] == stored["cloned_sloc_lines"])
            p["scb_sloc"] = row.get("sloc")
            lines.append({"task": row["problem"], "step": row["checkpoint"], "arm": arm, **p})
    out.write_text("".join(json.dumps(x) + "\n" for x in lines))
    print(f"{len(lines)} lines -> {out}; all match stored: {all(x['matches_stored'] for x in lines)}")


if __name__ == "__main__":
    main()
