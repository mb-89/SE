#!/bin/bash
# one lane per task; the arms of a task run one after the other, the order alternates by task
run(){ /home/user/bench/icae-bin run -task $1 -arm $2 -append-id $3 -out /home/user/SE/bench/results/2026-12-10-icae-pilot -budget 60 -timeout 100m; }
lane(){ t=$1; first=$2
  if [ $first = bare ]; then run $t bare 1434ce674ced4c16a2a43fbcd5a64ad5; run $t se 0952d69e4e524380857994ebf37dc5fb; else run $t se 0952d69e4e524380857994ebf37dc5fb; run $t bare 1434ce674ced4c16a2a43fbcd5a64ad5; fi; }
lane realcode@005 bare > lane-005.out 2>&1 &
lane realcode@042 se   > lane-042.out 2>&1 &
lane realcode@064 bare > lane-064.out 2>&1 &
lane realcode@093 se   > lane-093.out 2>&1 &
lane realcode@281 bare > lane-281.out 2>&1 &
lane realcode@284 se   > lane-284.out 2>&1 &
wait
echo PILOT_DONE
