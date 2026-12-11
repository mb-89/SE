"""Stage 2 driver for SlopCodeBench: arms bare and se, several runs, isolated lanes (ch8/benchmark-proposal.md part 1).

    python3 stage2.py --out <dir> --se-dir <SE copy with bin/> [--problems a,b] [--arms bare,se] [--runs 1,2,3]
                      [--lanes 4] [--dry-run]

One job is one arm, one run and one problem: one SlopCodeBench run (all checkpoints of the problem), saved under
<out>/<arm>/run<k>/<problem>/. Jobs run in up to --lanes lanes at once. Isolation per job:
- its own HOME (kept, under <out>/lanes/<lane>/homes/), workspace (the harness's TMPDIR, under the lane) and /tmp
  (claude runs in a private mount namespace with <out>/lanes/<lane>/tmp/<job> bound over /tmp: lane-claude.sh);
- no harness virtual environment on the agent's PATH (clean_path);
- two lanes never run the same problem at the same time, so the agents' habit ports of one problem cannot meet;
  ports are not separated otherwise (a network namespace would cut the agent off from the proxy and the API).
  check_lanes.py lists the ports that jobs running at the same time used.
Each job's start, end, lane and exit go to <out>/jobs.jsonl. Before each job the driver checks Docker and starts
dockerd when it is down. Order: run 1 of every (arm, problem) first, then run 2, then run 3.
"""

from __future__ import annotations

import argparse
import json
import os
import subprocess
import sys
import threading
import time
from datetime import datetime, timezone
from pathlib import Path

HERE = Path(__file__).resolve().parent
SCB = Path("/home/user/bench/slop-code-bench")
PROBLEMS = Path("/home/user/bench/scb-problems")


def now() -> str:
    return datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


DOCKER_LOCK = threading.Lock()


def docker_up(log) -> None:
    """Start dockerd when it is down; one lane at a time (four daemons at once corrupt each other's start)."""
    with DOCKER_LOCK:
        _docker_up(log)


def _docker_up(log) -> None:
    if subprocess.run(["docker", "info"], capture_output=True).returncode == 0:
        return
    log(f"{now()} docker down: starting dockerd")
    subprocess.Popen(["dockerd"], stdout=open("/tmp/dockerd-stage2.log", "a"), stderr=subprocess.STDOUT,
                     stdin=subprocess.DEVNULL, start_new_session=True)
    for _ in range(60):
        time.sleep(2)
        if subprocess.run(["docker", "info"], capture_output=True).returncode == 0:
            return
    raise RuntimeError("dockerd did not start")


def agent_yaml(arm: str, se_dir: str, home_root: Path, lane_tmp: Path, dest: Path, adapter_dir: str) -> Path:
    base = (HERE / "configs" / f"agent-{arm}.yaml").read_text()
    lines = [l for l in base.splitlines() if not l.startswith(("se_dir:", "adapter_dir:"))]
    lines += [f"adapter_dir: {adapter_dir}"]
    lines += [f"se_dir: {se_dir}", "clean_path: true", "git_identity: installer", f"home_root: {home_root}",
              f"lane_tmp: {lane_tmp}"]
    dest.write_text("\n".join(lines) + "\n")
    return dest


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", required=True)
    ap.add_argument("--se-dir", required=True)
    ap.add_argument("--problems", default=None)
    ap.add_argument("--split", default="/home/user/SE/bench/results/stage2-split-scb.json")
    ap.add_argument("--arms", default="bare,se")
    ap.add_argument("--runs", default="1,2,3")
    ap.add_argument("--lanes", type=int, default=4)
    ap.add_argument("--adapter-dir", default="/home/user/bench/bin",
                    help="folder of the adapter program scb (adapter 1: /home/user/bench/bin)")
    ap.add_argument("--adapter2-dir", default="/home/user/bench/bin-v2", help="folder of adapter 2")
    ap.add_argument("--adapter2-problems", default="",
                    help="problems that run on adapter 2 (one adapter version per problem), comma separated")
    ap.add_argument("--skip", default="", help="job names (arm-rK-problem) to leave out, e.g. a job still running")
    ap.add_argument("--allow-same-problem", action="store_true",
                    help="let two lanes run the same problem; only for problems that use no network ports")
    ap.add_argument("--lane-offset", type=int, default=0, help="number lanes from offset+1, so lane folders stay new")
    ap.add_argument("--dry-run", action="store_true")
    a = ap.parse_args()
    out = Path(a.out).resolve()
    out.mkdir(parents=True, exist_ok=True)
    if a.problems:
        problems = a.problems.split(",")
    else:
        split = json.loads(Path(a.split).read_text())["stage2"]
        problems = split["dev"] + split["held_out"]
    jobs = [(arm, int(k), p) for k in a.runs.split(",") for p in problems for arm in a.arms.split(",")]
    jobs_log = out / "jobs.jsonl"
    lock = threading.Lock()
    running: set[str] = set()
    skip = set(filter(None, a.skip.split(",")))
    pending = [j for j in jobs if not (out / j[0] / f"run{j[1]}" / j[2] / "DONE").exists()
               and f"{j[0]}-r{j[1]}-{j[2]}" not in skip]
    log_f = open(out / "driver.log", "a")

    def log(msg: str) -> None:
        with lock:
            log_f.write(msg + "\n")
            log_f.flush()

    def take():
        with lock:
            for j in pending:
                if a.allow_same_problem or j[2] not in running:
                    pending.remove(j)
                    running.add(j[2])
                    return j
            return None if not pending else "wait"

    def lane(n: int) -> None:
        while True:
            j = take()
            if j is None:
                return
            if j == "wait":
                time.sleep(5)
                continue
            arm, k, p = j
            name = f"{arm}-r{k}-{p}"
            ldir = out / "lanes" / f"lane{n}"
            tmp, harness_tmp, homes = ldir / "tmp" / name, ldir / "harness-tmp" / name, ldir / "homes" / f"{arm}-r{k}"
            for d in (tmp, harness_tmp, homes):
                d.mkdir(parents=True, exist_ok=True)
            save = out / arm / f"run{k}" / p
            adapter_dir = a.adapter2_dir if p in a.adapter2_problems.split(",") else a.adapter_dir
            cfg = agent_yaml(arm, a.se_dir, homes, tmp, ldir / f"agent-{name}.yaml", adapter_dir)
            cmd = ["uv", "run", "python", str(HERE / "run_scb.py"), "run", "--agent", str(cfg),
                   "--environment", str(HERE / "configs" / "env-host.yaml"),
                   "--prompt", str(HERE / "configs" / "just-solve-done.jinja"),
                   "--model", "anthropic/opus-5.5", "-key", "SCB_DUMMY", "--problem", p, "-n", "1",
                   "--no-live-progress", f"save_dir={save}"]
            env = dict(os.environ, TMPDIR=str(harness_tmp), SCBENCH_PROBLEMS_PATH=str(PROBLEMS), SCB_DUMMY="unused",
                       SCB_BUILD_LOG=str(out / "build.log"))
            start = now()
            log(f"{start} lane{n} start {name}")
            if a.dry_run:
                code = 0
            else:
                try:
                    docker_up(log)
                    save.mkdir(parents=True, exist_ok=True)
                    with open(save / "harness.log", "a") as hl:
                        # its own session and process group: stopping one job never touches another
                        code = subprocess.run(cmd, cwd=SCB, env=env, stdout=hl, stderr=subprocess.STDOUT,
                                              start_new_session=True).returncode
                except Exception as exc:  # a lane survives a failed job; the job is logged and stays undone
                    log(f"{now()} lane{n} error {name}: {exc}")
                    code = -1
                if code == 0:
                    (save / "DONE").write_text(now() + "\n")
            end = now()
            with lock:
                running.discard(p)
                with open(jobs_log, "a") as f:
                    f.write(json.dumps({"arm": arm, "run": k, "problem": p, "lane": n, "start": start, "end": end,
                                        "exit": code, "save": str(save), "home_root": str(homes),
                                        "adapter_dir": adapter_dir,
                                        "lane_tmp": str(tmp), "workspace_root": str(harness_tmp)}) + "\n")
            log(f"{end} lane{n} end {name} exit={code}")

    threads = [threading.Thread(target=lane, args=(n,)) for n in range(a.lane_offset + 1, a.lane_offset + a.lanes + 1)]
    for t in threads:
        t.start()
    for t in threads:
        t.join()
    print(f"{len(jobs)} jobs; log {jobs_log}")


if __name__ == "__main__":
    main()
