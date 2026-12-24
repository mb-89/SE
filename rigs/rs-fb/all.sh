P="se/internal/state se/internal/learn se/internal/items se/internal/settings se/internal/sedoc se/internal/app se/tools se/internal/agent se/tests/modules se/internal/resolve se/cmd/se se/internal/checks se/internal/process se/internal/work"
rm -rf .se/results
se test $P > ../rs-fb/all.out 2>&1 & PID=$!
for i in $(seq 280); do sleep 2; kill -0 $PID 2>/dev/null || break; ls .se/results/*.json >/dev/null 2>&1 && sleep 4 && break; done
kill $PID 2>/dev/null; head -60 .se/results/*.failed.txt; tail -5 ../rs-fb/all.out; head -c 300 .se/results/*.json
