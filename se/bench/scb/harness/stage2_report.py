"""Numbers part of stage 2's report.md (prints Markdown). No interpretation beyond the numbers.

    python3 stage2_report.py <ledger.jsonl> [<lane_check.json> <scan_paths.json> <open_items.jsonl>]
"""

from __future__ import annotations

import json
import statistics
import sys
from collections import defaultdict


def med(xs):
    xs = [x for x in xs if x is not None]
    return statistics.median(xs) if xs else None


def fmt(x, nd=2):
    if x is None:
        return "-"
    return f"{x:.{nd}f}" if isinstance(x, float) else str(x)


def head(rs: list[dict]) -> list[str]:
    ran = [r for r in rs if r.get("hidden_total") is not None]
    ended = defaultdict(int)
    for r in rs:
        ended[r["ended_by"]] += 1
    s = lambda k: sum((r.get(k) or 0) for r in ran)
    return [str(len(rs)), str(sum(bool(r.get("strict_solved")) for r in ran)),
            str(sum(bool(r.get("iso_solved")) for r in ran)), str(sum(bool(r.get("core_solved")) for r in ran)),
            f"{s('hidden_pass')} / {s('hidden_total')}",
            f"{s('regress_fail')} / {s('regress_total')} (new {s('regress_new')})",
            fmt(med([r.get("erosion") for r in ran]), 3), fmt(med([r.get("verbosity") for r in ran]), 3),
            fmt(float(s("usd"))), fmt(float(s("minutes")), 1), f"{s('tokens_out'):,}", str(s("questions")),
            str(s("se_refusals")), ", ".join(f"{k} {v}" for k, v in sorted(ended.items(), key=str))]


COLS = ("| Group | Checkpoints | Strict solved | Isolated solved | Core solved | Tests passed | Regression failures |"
        " Erosion median | Verbosity median | USD | Minutes | Output tokens | Stub answers | SE refusals | Ended by |")
SEP = "|---" * 15 + "|"


def main() -> None:
    rows = [json.loads(l) for l in open(sys.argv[1])]
    out = ["## Headline per arm and half", "", COLS, SEP]
    for half in ("dev", "held_out", None):
        for arm in ("bare", "se"):
            rs = [r for r in rows if r["arm"] == arm and (half is None or r.get("half") == half)]
            if rs:
                out.append(f"| {arm}, {half or 'all'} | " + " | ".join(head(rs)) + " |")
    out += ["", "## Per arm and run", "", COLS, SEP]
    for arm in ("bare", "se"):
        for k in sorted({r["repeat"] for r in rows}):
            rs = [r for r in rows if r["arm"] == arm and r["repeat"] == k]
            if rs:
                out.append(f"| {arm}, run {k} | " + " | ".join(head(rs)) + " |")
    out += ["", "## Per problem (sum over runs)", "", COLS.replace("Group", "Problem, arm"), SEP]
    for p in sorted({r["task"] for r in rows}):
        for arm in ("bare", "se"):
            rs = [r for r in rows if r["arm"] == arm and r["task"] == p]
            if rs:
                out.append(f"| {p} ({rs[0].get('half')}), {arm} | " + " | ".join(head(rs)) + " |")
    if len(sys.argv) > 4:
        lc, sp = json.load(open(sys.argv[2])), json.load(open(sys.argv[3]))
        oi = [json.loads(l) for l in open(sys.argv[4])][-1]["summary"]
        out += ["", "## Isolation", "",
                f"- Jobs: {lc['jobs']}; pairs of jobs that ran at the same time: {lc['overlapping_pairs']}; of them on the same problem: {lc['pairs_same_problem']}; sharing a folder: {lc['pairs_same_folder']}; sharing a port: {len(lc['pairs_with_shared_ports'])}.",
                f"- Harness virtual environment on the agent's PATH: {len(lc['jobs_with_harness_venv_on_path'])} jobs.",
                "- Tool calls that name a path outside the job's workspace and HOME, or search the whole disk: "
                + "; ".join(f"{a}: {v['tool_calls_outside']} calls in {v['jobs_with_outside']} of {v['jobs']} jobs" for a, v in sp.items()) + ".",
                "", "## SE's known open items (se arm)", "",
                f"- Checkpoints: {oi['checkpoints']}; SessionStart said green (nothing out of date): {oi['green_start']}; of these, the agent walked SE's steps again: {oi['green_start_walked_again']}.",
                f"- Checkpoint refusals for files of other owners: {oi['owner_refusals']}.",
                f"- `se trace` refusals (no item, name one requirement): {oi['trace_refusals']}."]
    print("\n".join(out))


if __name__ == "__main__":
    main()
