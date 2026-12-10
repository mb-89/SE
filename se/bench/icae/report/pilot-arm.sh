#!/bin/bash
# usage: pilot-arm.sh <arm> <out>: one lane per task, in parallel, each with its own Oracle append_id
# (ICAE's eval removes all containers of its append_id, so lanes must not share one)
arm=$1; out=$2
for t in 005 042 064 093 281 284; do
  id=$(/home/user/bench/ICAE-EVAL/.venv/bin/python -c "
import requests;print(requests.post('http://127.0.0.1:50001/',json={'key':'zVtwLTkCKwoCWq4Jq9D2','model':'Haiku-5.5','max_interactions':16,'difficulty':'normal'}).json()['append_id'])")
  echo "$arm realcode@$t $id" >> /home/user/bench/run/pilot-ids.txt
  /home/user/bench/icae-bin run -task realcode@$t -arm $arm -append-id $id -out $out -budget 60 -timeout 100m > lane-$arm-$t.out 2>&1 &
done
wait
echo "PILOT_${arm}_DONE"
