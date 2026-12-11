"""Build the stage 2 results folder (ch8/bench-brief.md, Output) from the run's data folders.

    python3 stage2_results.py <dest-folder>

Reads /home/user/bench/stage2 (the counted runs), stage2-fault (adapter-1 runs of the two problems the
background-task fault hit) and stage2-lost (jobs cut by the operator). Writes ledger.jsonl,
ledger-harness-fault.jsonl, lane_check.json, scan_paths.json, open_items.jsonl, costs.json and the numbers part
of report.md (report-numbers.md); run.json, findings.md and the text of report.md are written by hand around them.
"""

from __future__ import annotations

import json
import subprocess
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
BENCH = Path("/home/user/bench")
STAGE2, FAULT, LOST = BENCH / "stage2", BENCH / "stage2-fault", BENCH / "stage2-lost"


def py(script: str, *args: str, out: Path | None = None) -> str:
    r = subprocess.run([sys.executable, str(HERE / script), *args], capture_output=True, text=True, check=True)
    if out:
        out.write_text(r.stdout)
    return r.stdout


def adapter_costs(run_dir: Path) -> tuple[float, int]:
    """Reported cost of every claude -p call in one SlopCodeBench run folder (each turn's last result), and the
    number of checkpoints that have a transcript."""
    import measure

    usd, n = 0.0, 0
    for f in run_dir.glob("*/checkpoint_*/agent/stdout.jsonl"):
        usd += measure.adapter_stats(f)["usd"]
        n += 1
    return usd, n


def partial_runs() -> list[dict]:
    """Runs that do not count: older run folders inside a job (the container restart cut them) and the jobs in
    stage2-lost (cut by the operator)."""
    out = []
    for job in sorted(STAGE2.glob("*/run*/*")) + sorted(FAULT.glob("*/run*/*")) + sorted(LOST.glob("*/run*/*")):
        runs = sorted(job.glob("opus-5.5/*/"))
        older = runs if job.is_relative_to(LOST) else runs[:-1]
        if runs and not job.is_relative_to(LOST) and not (runs[-1] / "checkpoint_results.jsonl").exists():
            older = runs  # the newest run did not finish either: no ledger row carries its cost
        for r in older:
            usd, n = adapter_costs(r)
            if job.is_relative_to(LOST):
                reason = "cut by the operator (shared process group)"
            elif job.is_relative_to(FAULT) and r == runs[-1]:
                reason = "adapter-1 run of a faulted problem, stopped by the operator; replaced by an adapter-2 run"
            else:
                reason = "cut by the container restart; the job ran again from its first checkpoint"
            out.append({"job": f"{job.parts[-3]}-{job.parts[-2]}-{job.parts[-1]}", "folder": str(r),
                        "checkpoints_with_transcript": n, "usd_reported": round(usd, 4), "reason": reason,
                        "note": "a turn cut mid-way reports no cost: the lost cost is at least this"})
    return out


def main() -> None:
    dest = Path(sys.argv[1])
    dest.mkdir(parents=True, exist_ok=True)
    py("stage2_ledger.py", str(STAGE2), str(dest / "ledger.jsonl"))
    py("stage2_ledger.py", str(FAULT), str(dest / "ledger-harness-fault.jsonl"))
    rows = [json.loads(l) for l in (dest / "ledger-harness-fault.jsonl").read_text().splitlines()]
    for r in rows:
        r["fault"] = ("adapter 1 stopped claude's process group 10 s after each result, which also stopped the "
                      "agent's background tasks; agents that ended a turn to wait for them got stub answers. "
                      "These runs are replaced by adapter-2 runs; their cost counts as faulted.")
    (dest / "ledger-harness-fault.jsonl").write_text("".join(json.dumps(r) + "\n" for r in rows))
    py("check_lanes.py", str(STAGE2), out=dest / "lane_check.json")
    py("scan_paths.py", str(STAGE2), out=dest / "scan_paths.json")
    py("open_items.py", str(STAGE2), out=dest / "open_items.jsonl")
    counted = [json.loads(l) for l in (dest / "ledger.jsonl").read_text().splitlines()]
    costs = {
        "counted_usd": round(sum(r.get("usd") or 0 for r in counted), 2),
        "counted_unreported_estimate_usd": round(sum(r.get("usd_unreported_estimate") or 0 for r in counted), 2),
        "faulted_usd": round(sum(r.get("usd") or 0 for r in rows), 2),
        "faulted_unreported_estimate_usd": round(sum(r.get("usd_unreported_estimate") or 0 for r in rows), 2),
        "lost_runs": partial_runs(),
    }
    costs["lost_usd_at_least"] = round(sum(x["usd_reported"] for x in costs["lost_runs"]), 2)
    (dest / "costs.json").write_text(json.dumps(costs, indent=1))
    py("stage2_report.py", str(dest / "ledger.jsonl"), str(dest / "lane_check.json"), str(dest / "scan_paths.json"),
       str(dest / "open_items.jsonl"), out=dest / "report-numbers.md")
    print(json.dumps({k: v for k, v in costs.items() if k != "lost_runs"}))


if __name__ == "__main__":
    main()
