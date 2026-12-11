"""Scan agent transcripts for paths outside the job (stage 2 isolation check).

    python3 scan_paths.py <out-dir>      (prints JSON: per arm the jobs and tool calls that name an outside path)

For each job in <out-dir>/jobs.jsonl, every tool call of every checkpoint transcript is searched for absolute paths.
A path is the job's own when it lies in the job's workspace, its HOME or /tmp (the lane's own /tmp in the job's
mount namespace). Outside: a path under /home or /root that is not the job's own and not a tool folder
(/root/.local, /root/.cargo, /root/.rustup, /root/.ccr) or a folder above the job's own (in the job's namespace it
holds only the job's paths), a path under /var/lib/docker or a Docker socket, a docker command, and
a search over the whole disk (`find /`, `ls /`, `grep -r /`). Other
absolute-looking strings (system folders, fragments inside file contents) are not counted.
"""

from __future__ import annotations

import json
import re
import sys
from collections import defaultdict
from pathlib import Path

def jl(text: str):
    """The JSON objects of a JSON-lines text; a line cut off by a stopped process is skipped."""
    for line in text.splitlines():
        try:
            yield json.loads(line)
        except json.JSONDecodeError:
            continue

PATH = re.compile(r"(?<![\w.~$-])(/(?:[\w.+-]+/?)+)")
SYSTEM = ("/usr", "/bin", "/sbin", "/lib", "/lib64", "/etc", "/opt", "/dev", "/proc", "/sys", "/var", "/nix",
          "/root/.local", "/root/.cargo", "/root/.rustup", "/root/.ccr", "/tmp")
WHOLE_DISK = re.compile(r"\b(?:find|ls|du|grep -r\w*|rg)\s+/(?:\s|$|\*)|\bdocker\s+\w")


def own(p: str, roots: list[str]) -> bool:
    return any(p == r or p.startswith(r.rstrip("/") + "/") for r in roots)


def above_own(p: str, roots: list[str]) -> bool:
    """A folder above the job's workspace or HOME: in the job's namespace it holds only the job's own paths."""
    return any(r.startswith(p.rstrip("/") + "/") for r in roots if r)


def scan_job(job: dict) -> list[dict]:
    hits = []
    save = Path(job["save"])
    for f in sorted(save.glob("opus-5.5/*/*/checkpoint_*/agent/stdout.jsonl")):
        roots = []
        home = None
        for e in jl(f.read_text()):
            if e.get("type") == "system" and e.get("subtype") == "init":
                roots.append(e.get("cwd", ""))
            if e.get("type") == "adapter_path_check":
                m = re.search(r"^HOME=(.*)$", e.get("output", ""), re.M)
                home = m.group(1) if m else home
        homes = sorted(Path(job["home_root"]).glob(f"{job['problem']}-*/home"))
        roots += [str(h) for h in homes] + ([home] if home else [])
        for e in jl(f.read_text()):
            if e.get("type") != "assistant":
                continue
            for c in e["message"].get("content") or []:
                if c.get("type") != "tool_use":
                    continue
                text = json.dumps(c.get("input"))
                outside = sorted({p for p in (q.rstrip(".,:;") for q in PATH.findall(text))
                                  if p.startswith(("/home/", "/root/", "/var/lib/docker", "/run/docker", "/var/run/docker"))
                                  and not own(p, roots) and not above_own(p, roots)
                                  and not own(p, list(SYSTEM)) and p.rstrip("/") != "/root"})
                whole = WHOLE_DISK.findall(text.replace("\\n", " "))
                if outside or whole:
                    hits.append({"checkpoint": f.parts[-3], "tool": c.get("name"), "paths": outside[:5],
                                 "whole_disk": bool(whole), "input": text[:200]})
    return hits


def main() -> None:
    out = Path(sys.argv[1])
    jobs = [json.loads(l) for l in (out / "jobs.jsonl").read_text().splitlines()]
    per_arm = defaultdict(lambda: {"jobs": 0, "jobs_with_outside": 0, "tool_calls_outside": 0, "hits": []})
    for j in jobs:
        h = scan_job(j)
        a = per_arm[j["arm"]]
        a["jobs"] += 1
        a["jobs_with_outside"] += bool(h)
        a["tool_calls_outside"] += len(h)
        a["hits"] += [{"job": f"{j['arm']}-r{j['run']}-{j['problem']}", **x} for x in h]
    print(json.dumps(per_arm, indent=1))


if __name__ == "__main__":
    main()
