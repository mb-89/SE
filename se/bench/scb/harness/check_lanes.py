"""Isolation check of a stage 2 run (stage2.py): what jobs running at the same time shared.

    python3 check_lanes.py <out-dir>   (prints JSON; goes into run.json as "lane_check")

Per pair of jobs whose times overlap: same problem (must not happen), same HOME, /tmp or workspace folder (must not
happen), and the ports both agents named in their shell commands (port 1024 to 65535 after --port, port=, :, or
localhost:). Per job: the agent's `command -v se` and `command -v python` (event adapter_path_check) and whether the
harness's virtual environment was on the agent's PATH.
"""

from __future__ import annotations

import itertools
import json
import re
import sys
from pathlib import Path

def jl(text: str):
    """The JSON objects of a JSON-lines text; a line cut off by a stopped process is skipped."""
    for line in text.splitlines():
        try:
            yield json.loads(line)
        except json.JSONDecodeError:
            continue

PORT = re.compile(r"(?:--port[ =]|port\s*=\s*|PORT=|localhost:|127\.0\.0\.1:|0\.0\.0\.0:)(\d{4,5})\b")


def job_facts(save: Path) -> dict:
    ports, path_check = set(), []
    for f in save.glob("opus-5.5/*/*/checkpoint_*/agent/stdout.jsonl"):
        for e in jl(f.read_text()):
            if e.get("type") == "adapter_path_check":
                path_check.append(e.get("output", ""))
            if e.get("type") == "assistant":
                for c in e["message"].get("content") or []:
                    if c.get("type") == "tool_use":
                        ports |= {int(p) for p in PORT.findall(json.dumps(c.get("input")))
                                  if 1024 <= int(p) <= 65535}
    pc = path_check[0] if path_check else ""
    return {"ports": sorted(ports), "se": re.search(r"^se=(.*)$", pc, re.M).group(1) if "se=" in pc else None,
            "python": re.search(r"^python=(.*)$", pc, re.M).group(1) if "python=" in pc else None,
            "harness_venv_on_path": "slop-code-bench/.venv" in pc, "path_checks": len(path_check)}


def main() -> None:
    out = Path(sys.argv[1])
    jobs = [json.loads(l) for l in (out / "jobs.jsonl").read_text().splitlines()]
    facts = {j["save"]: job_facts(Path(j["save"])) for j in jobs}
    pairs = []
    for x, y in itertools.combinations(jobs, 2):
        if x["start"] < y["end"] and y["start"] < x["end"]:
            shared = sorted(set(facts[x["save"]]["ports"]) & set(facts[y["save"]]["ports"]))
            pairs.append({"a": f"{x['arm']}-r{x['run']}-{x['problem']}", "b": f"{y['arm']}-r{y['run']}-{y['problem']}",
                          "same_problem": x["problem"] == y["problem"],
                          "same_folder": any(x[k] == y[k] for k in ("home_root", "lane_tmp", "workspace_root")),
                          "shared_ports": shared})
    report = {
        "jobs": len(jobs), "overlapping_pairs": len(pairs),
        "pairs_same_problem": sum(p["same_problem"] for p in pairs),
        "pairs_same_folder": sum(p["same_folder"] for p in pairs),
        "pairs_with_shared_ports": [p for p in pairs if p["shared_ports"]],
        "jobs_with_harness_venv_on_path": [s for s, f in facts.items() if f["harness_venv_on_path"]],
        "se_on_path_by_job": {Path(s).relative_to(out).as_posix(): f["se"] for s, f in facts.items()},
        "python_by_job": {Path(s).relative_to(out).as_posix(): f["python"] for s, f in facts.items()},
        "tmp": "each job's claude ran in a private mount namespace with its own folder as /tmp (lane-claude.sh)",
    }
    print(json.dumps(report, indent=1))


if __name__ == "__main__":
    main()
