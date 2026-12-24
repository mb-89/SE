# t.sh <file> <dir> <Test> : puts the file in, runs, ends the run by its id once the results are there, takes the file out
W=/tmp/claude-0/s/696064399085/scratchpad/r-fb; cd $W; cp ../rs-fb/$1 $2/$1; rm -rf .se/results
se test $2/$1::$3 > ../rs-fb/t.out 2>&1 & P=$!
for i in $(seq 280); do sleep 2; kill -0 $P 2>/dev/null || break; ls .se/results/*.json >/dev/null 2>&1 && sleep 3 && break; done
kill $P 2>/dev/null; rm $2/$1; cat .se/results/*.failed.txt || cat ../rs-fb/t.out; git status --short
