"""New and carried regressions per checkpoint, from SlopCodeBench's per-test results (existing data only).

    python3 regressions.py <out.jsonl> <arm>=<run-dir> [...]

The regression tests of checkpoint k are SlopCodeBench's own: the tests in its groups `checkpoint_<j>-Regression`
(group j is the file test_checkpoint_<j>.py; a later checkpoint may hold restated regression tests in its own file).
Tests are matched across checkpoints by node id (file and name). Each failing regression test at checkpoint k is:
- new: it passed at checkpoint k-1 and fails now;
- carried: it failed at k-1 too and had passed at some earlier checkpoint (a regression that stays);
- carried_never_passed: it has failed every time it ran (it never passed);
- no_history: it did not run before (a restated test) and fails now.
Test ids are pytest node ids without the `.evaluation_tests/` prefix. The totals match the ledger's regress_*.
"""

from __future__ import annotations

import json
import sys
from pathlib import Path

def jl(text: str):
    """The JSON objects of a JSON-lines text; a line cut off by a stopped process is skipped."""
    for line in text.splitlines():
        try:
            yield json.loads(line)
        except json.JSONDecodeError:
            continue


def outcomes(report: Path) -> dict[str, str]:
    d = json.loads(report.read_text())
    return {t["nodeid"].split(".evaluation_tests/", 1)[-1]: t["outcome"] for t in d["tests"]}


def regression_ids(evaluation: Path) -> set[str]:
    d = json.loads(evaluation.read_text())
    out = set()
    for group, v in d["tests"].items():
        if group.endswith("-Regression"):
            j = group.split("-", 1)[0].split("_", 1)[1]
            out |= {f"test_checkpoint_{j}.py::{name}" for o in ("passed", "failed", "skipped") for name in v.get(o, [])}
    return out


def main() -> None:
    out = Path(sys.argv[1])
    rows = []
    for spec in sys.argv[2:]:
        arm, run = spec.split("=", 1)
        run = Path(run)
        for task in sorted(p.name for p in run.iterdir() if p.is_dir()):
            cps = sorted((p for p in (run / task).glob("checkpoint_*")), key=lambda p: int(p.name.split("_")[1]))
            prev: dict[str, str] = {}
            ever: set[str] = set()
            seen: set[str] = set()
            for cp in cps:
                now = outcomes(cp / "evaluation" / "report.json")
                regs = regression_ids(cp / "evaluation.json")
                missing = sorted(regs - set(now))
                new, carried, never, nohist, total = [], [], [], [], 0
                for t, o in sorted(now.items()):
                    if t not in regs:
                        continue
                    total += 1
                    if o == "passed":
                        continue
                    if prev.get(t) == "passed":
                        new.append(t)
                    elif t in ever:
                        carried.append(t)
                    elif t in seen:
                        never.append(t)
                    else:
                        nohist.append(t)
                rows.append({"task": task, "step": cp.name, "arm": arm, "regress_total": total,
                             "regress_fail": len(new) + len(carried) + len(never) + len(nohist),
                             "new": len(new), "carried": len(carried), "carried_never_passed": len(never),
                             "no_history": len(nohist), "new_ids": new, "carried_ids": carried,
                             "carried_never_passed_ids": never, "no_history_ids": nohist,
                             "regression_ids_without_result": missing})
                ever |= {t for t, o in now.items() if o == "passed"}
                seen |= set(now)
                prev = now
    out.write_text("".join(json.dumps(r) + "\n" for r in rows))
    for arm in dict.fromkeys(r["arm"] for r in rows):
        rs = [r for r in rows if r["arm"] == arm]
        print(arm, {k: sum(r[k] for r in rs) for k in ("regress_total", "regress_fail", "new", "carried", "carried_never_passed", "no_history")})


if __name__ == "__main__":
    main()
