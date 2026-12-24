# ft.sh <out> <env> <tests...>: runs se test, stops it once the results are written
cd /tmp/claude-0/s/696064399085/scratchpad/r-yes; o=$1; shift; r=$1; shift
rm -f .se/results/*; 
SE_REAL=$r setsid /root/.se/bin/se test "$@" > $o 2>&1 & p=$!
for i in $(seq 270); do sleep 1; ls .se/results/*.json >/dev/null 2>&1 && { sleep 1; break; }; kill -0 $p 2>/dev/null || break; done
echo "== after ${i}s"; python3 - <<'P'
import json,glob
for f in glob.glob('.se/results/*.json'):
    s=open(f).read(); print(len(s)); print(s[:300])
P
cat .se/results/*.failed.txt 2>/dev/null | grep -a "^\s*--- FAIL\|FAIL" | head -20
pkill -s $p 2>/dev/null
