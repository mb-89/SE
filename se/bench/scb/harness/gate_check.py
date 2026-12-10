"""Gate check for SlopCodeBench stage 2 (the bench manager's four conditions). Exit 0 when all hold.

    python3 gate_check.py <gate-out-dir> <gate-ledger.jsonl>

1. No "critical" line in any SessionStart or hook output.
2. `se` runs in the agent's shell: every checkpoint has `se` calls in SE's op.log and no "se: command not found".
3. SE's steps run in every checkpoint (kickoff, 6.1, 6.2, 6.3 each started, checkpointed or marked done) and the
   last `se state` is green.
4. No tool call names a path outside the job's workspace and HOME, and none searches the whole disk (scan_paths.py).
"""

from __future__ import annotations

import json
import subprocess
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
STEPS = ("kickoff", "6.1", "6.2", "6.3")


def main() -> None:
    out, ledger = Path(sys.argv[1]), Path(sys.argv[2])
    rows = [json.loads(l) for l in ledger.read_text().splitlines()]
    result = {"checkpoints": len(rows), "c1_critical": [], "c2_se_runs": [], "c3_steps": [], "c4_outside": None}
    for f in sorted(out.glob("se/run*/*/opus-5.5/*/*/checkpoint_*/agent/stdout.jsonl")):
        cp = f.parts[-3]
        text = f.read_text()
        for line in text.splitlines():
            e = json.loads(line)
            if e.get("type") == "system" and e.get("subtype") == "hook_response" and "critical" in str(e.get("output")):
                result["c1_critical"].append(f"{cp}: {str(e.get('output'))[:200]}")
        if "se: command not found" in text:
            result["c2_se_runs"].append(f"{cp}: se: command not found")
    for r in rows:
        if not r.get("se_calls"):
            result["c2_se_runs"].append(f"{r['step']}: no se call in op.log")
        steps = r.get("se_steps") or {}
        missing = [s for s in STEPS if not any((steps.get(s) or {}).get(k) for k in
                                               ("started", "checkpoint_ok", "marked_done"))]
        green = str(r.get("se_state_last") or "").startswith("green")
        if missing or not green:
            result["c3_steps"].append(f"{r['step']}: steps not run {missing}; last se state {r.get('se_state_last')!r}")
    scan = json.loads(subprocess.run([sys.executable, str(HERE / "scan_paths.py"), str(out)],
                                     capture_output=True, text=True, check=True).stdout)
    result["c4_outside"] = {a: {"jobs_with_outside": v["jobs_with_outside"], "tool_calls_outside": v["tool_calls_outside"],
                                "hits": v["hits"][:10]} for a, v in scan.items()}
    ok = (not result["c1_critical"] and not result["c2_se_runs"] and not result["c3_steps"]
          and all(v["tool_calls_outside"] == 0 for v in scan.values()) and len(rows) > 0)
    result["pass"] = ok
    print(json.dumps(result, indent=1))
    sys.exit(0 if ok else 1)


if __name__ == "__main__":
    main()
