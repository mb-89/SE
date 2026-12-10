#!/bin/bash
# Stage 2 of ICAE-Bench: the tasks of bench/results/stage2-split-icae.json, arms bare and se, runs 1 to 3.
# usage: stage2.sh <result folder> <SE checkout at the commit under test> [lanes=6] [task list file]
# Each job is one `icae run` (own append_id, HOME, /tmp, workspace, Docker filter). Jobs go repeat by repeat; within
# a repeat the task order is a seeded shuffle and the arm order alternates, so time effects spread over both arms.
set -u
out=$1; se_src=$2; lanes=${3:-6}; list=${4:-}
split=/home/user/SE/bench/results/stage2-split-icae.json
jobs=$(mktemp)
python3 - "$split" "$list" > "$jobs" <<'PY'
import json, random, sys
s = json.load(open(sys.argv[1]))
tasks = [t['task'] for t in s['dev'] + s['held_out']]
if sys.argv[2]:
    tasks = [l.strip() for l in open(sys.argv[2]) if l.strip()]
rng = random.Random(20261211)
for rep in (1, 2, 3):
    order = tasks[:]; rng.shuffle(order)
    for i, t in enumerate(order):
        arms = ('bare', 'se') if (i + rep) % 2 == 0 else ('se', 'bare')
        for a in arms:
            print(t, a, rep)
PY
echo "$(wc -l < "$jobs") jobs, $lanes lanes" >&2
mkdir -p "$out/lanes"
run1() {
  t=$1; a=$2; r=$3
  until docker info >/dev/null 2>&1; do echo "docker down, waiting" >&2; sleep 30; done
  /home/user/bench/icae-bin run -task "$t" -arm "$a" -repeat "$r" -out "$out" -se-src "$se_src" -budget 60 -timeout 100m \
    > "$out/lanes/${t/@/_}-$a-r$r.out" 2>&1
  echo "$t $a $r exit=$?"
}
export -f run1; export out se_src
xargs -P "$lanes" -L 1 bash -c 'run1 "$@"' _ < "$jobs"
echo STAGE2_DONE
