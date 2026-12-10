"""Write the numbers part of report.md from a pilot ledger (ch8/bench-brief.md, Output).

    python3 report.py <ledger.jsonl>   (prints Markdown)

Per arm: totals and medians. Per checkpoint: one row per arm. No interpretation.
"""

from __future__ import annotations

import json
import statistics
import sys
from collections import defaultdict


def med(xs):
    xs = [x for x in xs if x is not None]
    return statistics.median(xs) if xs else None


def f(x, nd=2):
    if x is None:
        return "-"
    if isinstance(x, bool):
        return "yes" if x else "no"
    if isinstance(x, float):
        return f"{x:.{nd}f}"
    return str(x)


def main() -> None:
    rows = [json.loads(l) for l in open(sys.argv[1]) if l.strip()]
    key = lambda r: (r.get("variant", ""), r["arm"])
    arms = defaultdict(list)
    for r in rows:
        arms[key(r)].append(r)
    out = ["## Per arm", "",
           "| Arm | Checkpoints | Strict solved | Isolated solved | Core solved | Tests passed | Regression failures |"
           " USD total | USD median | Minutes total | Minutes median | Tokens in / cache write / cache read / out |"
           " Erosion median | Verbosity median | Stub answers | SE refusals | Ended by |",
           "|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|"]
    for (variant, arm), rs in sorted(arms.items()):
        ended = defaultdict(int)
        for r in rs:
            ended[r["ended_by"]] += 1
        name = f"{arm}" + (f" ({variant})" if variant else "")
        out.append("| " + " | ".join([
            name, str(len(rs)),
            str(sum(r["strict_solved"] for r in rs)), str(sum(r["iso_solved"] for r in rs)),
            str(sum(r["core_solved"] for r in rs)),
            f"{sum(r['hidden_pass'] for r in rs)} / {sum(r['hidden_total'] for r in rs)}",
            f"{sum(r['regress_fail'] for r in rs)} / {sum(r['regress_total'] for r in rs)}",
            f(sum(r["usd"] for r in rs)), f(med([r["usd"] for r in rs])),
            f(sum(r["minutes"] for r in rs), 1), f(med([r["minutes"] for r in rs]), 1),
            " / ".join(f"{sum(r[k] for r in rs):,}" for k in
                       ("tokens_in", "tokens_cache_write", "tokens_cache_read", "tokens_out")),
            f(med([r["erosion"] for r in rs]), 3), f(med([r["verbosity"] for r in rs]), 3),
            str(sum(r["questions"] for r in rs)), str(sum(r["se_refusals"] for r in rs)),
            ", ".join(f"{k} {v}" for k, v in sorted(ended.items(), key=lambda kv: str(kv[0]))),
        ]) + " |")
    out += ["", "## Per checkpoint", "",
            "| Task | Step | Arm | Tests passed | Strict | Isolated | Core | Regression failures | Erosion |"
            " Verbosity | LOC | USD | Minutes | Turns | Ended by | SE refusals |",
            "|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|"]
    order = lambda r: (r["task"], int(r["step"].split("_")[-1]), r.get("variant", ""), r["arm"])
    for r in sorted(rows, key=order):
        arm = r["arm"] + (f" ({r['variant']})" if r.get("variant") else "")
        out.append("| " + " | ".join([
            r["task"], r["step"], arm, f"{r['hidden_pass']} / {r['hidden_total']}", f(r["strict_solved"]),
            f(r["iso_solved"]), f(r["core_solved"]), f"{r['regress_fail']} / {r['regress_total']}",
            f(r["erosion"], 3), f(r["verbosity"], 3), f(r["loc"]), f(r["usd"]), f(r["minutes"], 1),
            f(r["turns"]), f(r["ended_by"]), f(r["se_refusals"]),
        ]) + " |")
    print("\n".join(out))


if __name__ == "__main__":
    main()
